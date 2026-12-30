package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/adapter/format"
	"github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/platform"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SendInterval 沿用原项目同目标每条物理消息三点五秒的发送节奏。
const SendInterval = 3500 * time.Millisecond

type deliveryStep struct {
	Media        []Media
	Local        bool
	AsFile       bool `json:",omitempty"`
	Text         bool
	LinkOnly     bool   `json:",omitempty"`
	ReadingPage  bool   `json:",omitempty"` // 多图改用阅读页，默认标题直达页面。
	Continuation bool   `json:",omitempty"` // 同一段 Telegram 相册的续组。
	AlbumRef     string `json:",omitempty"` // 首组回执，随续组步骤持久化。
}

var logURL = regexp.MustCompile(`(?i)https?://[^\s'"<>]+`)

// logReason 省略平台和网络错误中的链接，避免记录订阅参数。
func logReason(err error) string {
	return strings.Join(strings.Fields(logURL.ReplaceAllString(err.Error(), "[url]")), " ")
}

var retryAfterPattern = regexp.MustCompile(`retry_after=(\d+) seconds`)

// probeMedia 仅在创建步骤时辨认未知类型，按原下标写回以保留相册顺序。
func probeMedia(ctx context.Context, settings Settings, entryID uint, items []Media) []Media {
	var wg sync.WaitGroup
	for i := range items {
		item := &items[i]
		if !item.Probe {
			continue
		}
		item.Probe = false
		wg.Go(func() {
			prefix, header, err := readMedia(ctx, item.URL, settings, true)
			if err != nil {
				var requestErr *url.Error
				if errors.As(err, &requestErr) {
					err = requestErr.Err
				}
				slog.Warn(fmt.Sprintf("RSS entry #%d media %d probe failed: %s", entryID, i, logReason(err)), "entry_id", entryID, "media_index", i, "error", logReason(err))
				return
			}
			item.Type = mediaType("", http.DetectContentType(prefix), mediaType("", header, item.Type))
		})
	}
	wg.Wait()
	// 没有标签推断且探测无结果的 enclosure 沿用原来的跳过行为。
	return slices.DeleteFunc(items, func(item Media) bool { return item.Type == "" })
}

// stepsFor 按源顺序分组，只有 Telegram 的连续纯图片会调整孤立的末张。
func stepsFor(media []Media, telegramAlbums bool) []deliveryStep {
	var steps []deliveryStep
	for start := 0; start < len(media); {
		end := start + 1
		photos := media[start].Type == mediaImage
		if photos || media[start].Type == mediaVideo {
			for end < len(media) && (media[end].Type == mediaImage || media[end].Type == mediaVideo) {
				photos = photos && media[end].Type == mediaImage
				end++
			}
		}
		for i := start; i < end; {
			next := min(i+maxAlbumMedia, end)
			if telegramAlbums && photos && end-next == 1 {
				next--
			}
			steps = append(steps, deliveryStep{
				Media:        media[i:next],
				Continuation: telegramAlbums && i > start,
				Local:        media[i].Type == mediaAnimation || !strings.HasPrefix(media[i].URL, "https://"),
			})
			i = next
		}
		start = end
	}
	return append(steps, deliveryStep{Text: true})
}

// encodeSteps 将投递步骤编码为持久化 JSON。
func encodeSteps(steps []deliveryStep) (string, error) {
	encoded, err := json.Marshal(steps)
	return string(encoded), err
}

// deliverableEntries 用当前订阅状态筛选可投递条目，已释放内容的历史仅用于去重。
func deliverableEntries(tx *gorm.DB, sub Subscription) *gorm.DB {
	current := pendingSubscriptions(tx).Where("id = ? AND paused = ?", sub.ID, false)
	return tx.Model(&Entry{}).Where("source_id = ? AND id > ? AND media_json <> ''", sub.SourceID, sub.Cursor).Where("EXISTS (?)", current)
}

// nextEntry 在同一快照中选取跳过暂停区间后的首个待发条目和本批上界。
func nextEntry(db *gorm.DB, sub Subscription) (*Entry, uint, error) {
	var next *Entry
	through := sub.BatchThrough
	err := db.Transaction(func(tx *gorm.DB) error {
		var entry Entry
		result := deliverableEntries(tx, sub).Order("id").Limit(1).Find(&entry)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		next = &entry
		if through <= sub.Cursor {
			var err error
			through, err = latestEntryID(tx, sub.SourceID)
			return err
		}
		return nil
	})
	return next, through, err
}

// Deliver 执行一项到期投递步骤；每次调度保存进度后返回。
func Deliver(ctx *sdk.TaskContext, settings Settings, now time.Time) error {
	db, err := database(ctx)
	if err != nil {
		return err
	}
	var subscriptions []Subscription
	if err = db.Find(&subscriptions).Error; err != nil {
		return err
	}
	sort.Slice(subscriptions, func(i, j int) bool {
		if subscriptions[i].NextDelivery.Equal(subscriptions[j].NextDelivery) {
			return subscriptions[i].ID < subscriptions[j].ID
		}
		return subscriptions[i].NextDelivery.Before(subscriptions[j].NextDelivery)
	})
	for _, sub := range subscriptions {
		if sub.Paused {
			continue
		}
		// 旧 SID 的平台前缀可能恰好是另一个实例名。
		instance, _, _, _, parseErr := message.ParseSID(sub.Session)
		if parseErr != nil {
			slog.Warn(fmt.Sprintf("RSS skipped subscription #%d on %s: invalid session (%s)", sub.ID, sub.Instance, logReason(parseErr)), "subscription_id", sub.ID, "instance", sub.Instance, "error", parseErr)
			continue
		}
		if instance != sub.Instance {
			slog.Warn(fmt.Sprintf("RSS skipped subscription #%d on %s: session belongs to %s", sub.ID, sub.Instance, instance), "subscription_id", sub.ID, "instance", sub.Instance, "session_instance", instance)
			continue
		}
		destination := Destination{Key: sub.Instance + "|" + sub.Session}
		err = db.Find(&destination).Error
		if err != nil {
			return err
		}
		if destination.NextSend.After(now) {
			continue
		}
		var catalog *platform.Catalog
		delivery := Delivery{SubscriptionID: sub.ID}
		deliveryLookup := db.Find(&delivery)
		err = deliveryLookup.Error
		if err == nil && deliveryLookup.RowsAffected == 0 {
			if sub.NextDelivery.After(now) {
				continue
			}
			next, through, queryErr := nextEntry(db, sub)
			if queryErr != nil {
				return queryErr
			}
			if next == nil {
				if sub.SkipThrough > sub.Cursor {
					sub.Cursor = sub.SkipThrough
					if err = db.Model(&sub).Where("paused = ? AND skip_through = ?", false, sub.SkipThrough).Update("cursor", sub.Cursor).Error; err != nil {
						return err
					}
				}
				continue
			}
			if sub.BatchThrough <= sub.Cursor {
				sub.BatchThrough = through
				if err = db.Model(&sub).Update("batch_through", sub.BatchThrough).Error; err != nil {
					return err
				}
			}
			var steps []deliveryStep
			if !settings.Preview {
				if next.Link == "" {
					slog.Warn("RSS skipped entry without an original link", "subscription_id", sub.ID, "entry_id", next.ID)
					return finishDelivery(db, sub.ID, next.ID, now)
				}
				steps = []deliveryStep{{Text: true, LinkOnly: true}}
			} else {
				var media []Media
				if err = json.Unmarshal([]byte(next.MediaJSON), &media); err != nil {
					return err
				}
				if err = prepareReadingPage(ctx, db, settings, sub, next, len(media)); err != nil {
					return err
				}
				catalog = deliveryCatalog(ctx, sub.Session)
				if len(media) > maxAlbumMedia && sub.PublishesTelegraph() && next.TelegraphURL != "" {
					steps = []deliveryStep{{Text: true, ReadingPage: true}}
				} else {
					media = probeMedia(ctx, settings, next.ID, media)
					steps = stepsFor(media, catalog != nil && catalog.AdapterID == string(telegram))
				}
			}
			delivery.EntryID = next.ID
			delivery.StepsJSON, err = encodeSteps(steps)
			if err != nil {
				return err
			}
			// 媒体探测期间可能已退订或暂停，写进度前在同一事务中复核。
			var count int64
			err = db.Transaction(func(tx *gorm.DB) error {
				if e := deliverableEntries(tx, sub).Where("id = ?", next.ID).Count(&count).Error; e != nil || count == 0 {
					return e
				}
				return tx.Create(&delivery).Error
			})
			if err != nil || count == 0 {
				return err
			}
		} else if err != nil {
			return err
		}
		if delivery.Unknown {
			continue
		}
		if deliveryLookup.RowsAffected > 0 && !delivery.CaptionSent {
			catalog = deliveryCatalog(ctx, sub.Session)
		}
		return deliverStep(ctx, db, settings, now, sub, destination, delivery, catalog)
	}
	return nil
}

// DeliverySettings 只携带订阅编号，目标由点击所在的会话确定。
var DeliverySettings = button.New[uint]("rss.delivery_settings")

var imageSizeError = regexp.MustCompile(`(?i)PHOTO_INVALID_DIMENSIONS|PHOTO_TOO_BIG|FILE_TOO_BIG|request entity too large|(?:file|photo|image) (?:is )?too (?:big|large)`)

type bodyFormat int

const (
	withButtons bodyFormat = iota
	linkedBody
	plainBody
	noCaption
)

// telegramHTML 对应 Telegram Adapter 公开的 telegram.html 格式，能承载折叠引用和富文本媒体说明。
var telegramHTML = format.Define[htmlPayload](telegram).Name("html")

type htmlPayload struct {
	Text string `json:"text"`
}

// deliveryCatalog 在分组和正文渲染之间复用本次发现的能力。
func deliveryCatalog(ctx *sdk.TaskContext, sid string) *platform.Catalog {
	client, err := ctx.AdapterFor(sid)
	if err != nil {
		slog.Warn(fmt.Sprintf("RSS adapter selection failed: %s", logReason(err)), "error", logReason(err))
		return nil
	}
	catalog, err := client.Discover()
	if err != nil {
		slog.Warn(fmt.Sprintf("RSS adapter discovery failed: %s", logReason(err)), "error", logReason(err))
		return nil
	}
	return catalog
}

// deliveryFormat 仅跳过已知不支持的组合，能力未知时由实际发送决定；html 表示目标可接收 Telegram HTML。
func deliveryFormat(catalog *platform.Catalog, step deliveryStep, media message.Chain) (level bodyFormat, html bool) {
	level = withButtons
	if len(step.Media) > 1 {
		level = linkedBody
	}
	if catalog == nil {
		return level, false
	}
	switch catalog.AdapterID {
	case "onebot11":
		if len(media) > 0 {
			if _, file := media[0].(message.FileSegment); file {
				return noCaption, false
			}
		}
		return plainBody, false
	case "qq":
		if !step.Text {
			return plainBody, false
		}
	}
	key := telegramHTML.Key()
	format, ok := catalog.Message(key.Name, key.Version)
	html = ok && format.Outbound && format.Status != message.SupportUnsupported
	key = message.StandardButtons.Key()
	if buttons, ok := catalog.Message(key.Name, key.Version); ok && buttons.Status == message.SupportUnsupported {
		level = linkedBody
	}
	return level, html
}

// deliveryBody 按实际发送的可见文本计算说明长度，独立正文始终使用完整预览；没有正文时返回 nil。
func deliveryBody(ctx *sdk.TaskContext, entry Entry, source Source, sub Subscription, settings Settings, step deliveryStep, level bodyFormat, html bool) (message.Segment, message.Segment, error) {
	if level == noCaption {
		return nil, nil, nil
	}
	if step.LinkOnly {
		return message.Text(entry.Link), nil, nil
	}
	previewLimit := previewCharacters
	for {
		body, err := render(ctx, entry, source, sub, settings, step.ReadingPage, previewLimit)
		if err != nil {
			return nil, nil, err
		}
		if slices.ContainsFunc(step.Media, func(item Media) bool { return item.Cover }) {
			note := "\n" + ctx.T("video_cover")
			body.Text.Text += note
			body.HTML += note
			body.Plain += note
		}
		native := html && level < plainBody && settings.Format == "html"
		var row []message.Button
		if !native && (!step.Text || level == plainBody) {
			body.Text = message.Text(body.Plain)
		} else if entry.Link != "" {
			label := ctx.T("original")
			if level == withButtons && strings.HasPrefix(entry.Link, "https://") {
				row = append(row, message.URLButton(label, entry.Link))
			} else {
				body.Text.Entities = append(body.Text.Entities, message.TextEntity{
					Type: message.EntityTextLink, URL: entry.Link,
					OffsetUTF16: uint32(len(utf16.Encode([]rune(body.Text.Text))) + 1),
					LengthUTF16: uint32(len(utf16.Encode([]rune(label)))),
				})
				body.Text.Text += "\n" + label
				body.HTML += "\n" + htmlLink(entry.Link) + label + "</a>"
			}
		}
		if step.Text || len(utf16.Encode([]rune(body.Text.Text))) <= maxCaptionUnits {
			if body.Text.Text == "" {
				return nil, nil, nil
			}
			var keys message.Segment
			if level == withButtons {
				keys = message.Buttons(append(row, DeliverySettings.Button(ctx.T("settings"), sub.ID)))
			}
			if native {
				return telegramHTML.Segment(htmlPayload{Text: body.HTML}), keys, nil
			}
			return body.Text, keys, nil
		}
		if !sub.PublishesTelegraph() || entry.TelegraphURL == "" || previewLimit == 0 {
			return nil, nil, nil
		}
		previewLimit = 0
	}
}

// composeDelivery 组合一次发送：标准正文写入首项媒体说明，Telegram HTML 和独立正文跟在媒体后面。
func composeDelivery(media message.Chain, body, keys message.Segment, albumRef string) message.Chain {
	chain := slices.Clone(media)
	if text, ok := body.(message.TextSegment); ok && len(chain) > 0 {
		chain[0] = withCaption(chain[0], text.Text)
	} else if body != nil {
		chain = append(chain, body)
	}
	if albumRef != "" {
		chain = append(chain, message.Quote(albumRef))
	}
	if keys != nil {
		chain = append(chain, keys)
	}
	return chain
}

// deliverStep 执行当前投递步骤并保存回执与进度；只返回存储错误和无法自动恢复的发送错误。
func deliverStep(ctx *sdk.TaskContext, db *gorm.DB, settings Settings, now time.Time, sub Subscription, destination Destination, delivery Delivery, catalog *platform.Catalog) error {
	var entry Entry
	if err := db.First(&entry, delivery.EntryID).Error; err != nil {
		return err
	}
	var source Source
	if err := db.First(&source, sub.SourceID).Error; err != nil {
		return err
	}
	var steps []deliveryStep
	if err := json.Unmarshal([]byte(delivery.StepsJSON), &steps); err != nil {
		return err
	}
	if delivery.Position >= len(steps) {
		return finishDelivery(db, sub.ID, entry.ID, now)
	}
	step := steps[delivery.Position]
	if step.Text && delivery.CaptionSent {
		return finishDelivery(db, sub.ID, entry.ID, now)
	}
	var chain message.Chain
	for index, item := range step.Media {
		source := message.MediaSource{HTTPSURL: item.URL}
		mime := ""
		if step.Local || item.Type == mediaAnimation || !strings.HasPrefix(item.URL, "https://") {
			var err error
			source, mime, err = upload(ctx, item, settings)
			if err != nil {
				return failMedia(db, delivery, steps, index, err)
			}
		}
		chain = append(chain, mediaSegment(item, source, mime, step.AsFile))
	}
	level, html := noCaption, false
	if step.LinkOnly {
		level = plainBody
	} else if !delivery.CaptionSent {
		level, html = deliveryFormat(catalog, step, chain)
	}
	body, keys, err := deliveryBody(ctx, entry, source, sub, settings, step, level, html)
	if err != nil {
		return err
	}
	// 先记录未知状态，再触发平台副作用；进程中断时保留人工检查入口。
	delivery.Unknown = true
	if err = saveDelivery(db, &delivery); err != nil {
		return err
	}
	var result *message.SendResult
	var sendErr error
	for {
		result, sendErr = send.To(ctx, sub.Session, composeDelivery(chain, body, keys, step.AlbumRef), send.Options{KeepSegmentIndexes: true})
		if errcode.Of(sendErr) != errcode.Unsupported || (result != nil && result.Status != message.SendRejected) {
			break
		}
		if body == nil || (step.Text && level == plainBody) {
			break
		}
		level++
		body, keys, err = deliveryBody(ctx, entry, source, sub, settings, step, level, html)
		if err != nil {
			return errors.Join(sendErr, err)
		}
	}
	if result == nil && rejectedBeforeSend(sendErr) {
		result = &message.SendResult{Status: message.SendRejected}
	}
	delivery.Unknown = false
	if result != nil {
		receipts, marshalErr := json.Marshal(result)
		if marshalErr != nil {
			return marshalErr
		}
		delivery.ReceiptsJSON = string(receipts)
		if err = recordAlbumRef(&delivery, steps, result); err != nil {
			return errors.Join(sendErr, err)
		}
	}
	interval := time.Duration(max(1, len(step.Media))) * SendInterval
	if sendErr == nil && result != nil && result.Status == message.SendAccepted {
		delivery.Position++
		if !step.Text && body != nil {
			delivery.CaptionSent = true
		}
	} else {
		if sendErr == nil {
			sendErr = fmt.Errorf("platform returned an incomplete send result")
		}
		delivery.LastError = sendErr.Error()
		action := "automatic retry suspended"
		log := slog.Warn
		delay, limited := retryDelay(sendErr)
		if result == nil || result.Status == message.SendUnknown {
			delivery.Unknown = true
		} else if limited && result.Status == message.SendRejected {
			interval = delay
			action = "rate limited, retry in " + delay.String()
			log = slog.Info
		} else if !step.Text {
			if limited {
				interval = max(interval, delay)
			}
			// 相册逐项回执保留已接受片段，只拆分明确拒绝和未尝试的剩余媒体。
			accepted := make(map[uint32]bool)
			unknown := false
			for _, part := range result.PartResults {
				if part.Status == message.PartUnknown {
					unknown = true
				}
				if part.Status == message.PartAccepted {
					for _, index := range part.SegmentIndexes {
						accepted[index] = true
					}
				}
			}
			if unknown {
				delivery.Unknown = true
			} else {
				if accepted[0] && body != nil {
					delivery.CaptionSent = true
				}
				var remaining []deliveryStep
				media := step.Media
				if len(media) > 1 && !step.Local && len(accepted) == 0 {
					// 平台取不到链接时先整组上传，保留相册排版。
					remaining = append(remaining, deliveryStep{Media: media, Local: true})
					media = nil
				}
				for index, item := range media {
					if accepted[uint32(index)] {
						continue
					}
					_, photo := chain[index].(message.ImageSegment)
					if !step.AsFile && len(step.Media) == 1 && photo && item.Type == mediaImage && result.Status == message.SendRejected && imageSizeError.MatchString(sendErr.Error()) {
						remaining = append(remaining, deliveryStep{Media: step.Media, Local: true, AsFile: true})
						continue
					}
					if len(step.Media) == 1 && step.Local {
						item = cover(item)
						if item.URL == "" {
							continue
						}
					}
					remaining = append(remaining, deliveryStep{Media: []Media{item}, Local: true})
				}
				switch {
				case len(remaining) == 0:
					action = "no remaining media to retry, advancing to the next step"
				case remaining[0].AsFile:
					action = "retry as a file"
					log = slog.Debug
				case len(remaining) > 1:
					action = "retry remaining media separately"
					log = slog.Debug
				default:
					action = "retry by local upload"
					log = slog.Debug
				}
				if err = replaceStep(&delivery, steps, remaining); err != nil {
					return errors.Join(sendErr, err)
				}
			}
		} else {
			// 文本明确失败保留错误，避免每次调度盲目重发。
			delivery.Unknown = true
		}
		log(fmt.Sprintf("RSS %s subscription #%d entry #%d: %s (%s)", sub.Instance, sub.ID, entry.ID, logReason(sendErr), action), "subscription_id", sub.ID, "entry_id", entry.ID, "instance_id", sub.Instance, "error", logReason(sendErr), "action", action)
		if !delivery.Unknown {
			sendErr = nil // 后续步骤会继续投递，不算任务失败。
		}
	}
	destination.NextSend = now.Add(interval)
	err = db.Transaction(func(tx *gorm.DB) error {
		if e := saveDelivery(tx, &delivery); e != nil {
			return e
		}
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&destination).Error
	})
	return errors.Join(err, sendErr)
}

// cover 仅视频有一次封面替代机会，替代图自身失败时跳过。
func cover(item Media) Media {
	if item.Type == mediaVideo {
		return Media{URL: item.Poster, Type: mediaImage, Cover: true}
	}
	return Media{}
}

// recordAlbumRef 把首条已确认的引用写入本段步骤，避免续发或重启后被下一次回执覆盖。
func recordAlbumRef(delivery *Delivery, steps []deliveryStep, result *message.SendResult) error {
	pos := delivery.Position
	ref := result.Ref()
	if ref == "" || steps[pos].Continuation || pos+1 == len(steps) || !steps[pos+1].Continuation {
		return nil
	}
	// 当前组部分成功时，拆出的重试项也要继承引用。
	steps[pos].AlbumRef = ref
	for i := pos + 1; i < len(steps) && steps[i].Continuation; i++ {
		steps[i].AlbumRef = ref
	}
	var err error
	delivery.StepsJSON, err = encodeSteps(steps)
	return err
}

// replaceStep 保留前后步骤；当前项没有剩余媒体时直接推进。
func replaceStep(delivery *Delivery, steps, remaining []deliveryStep) error {
	if len(remaining) == 0 {
		delivery.Position++
		return nil
	}
	pos := delivery.Position
	splitAlbum := pos+1 < len(steps) && steps[pos+1].Continuation
	for i := range remaining {
		remaining[i].AlbumRef = steps[pos].AlbumRef
		remaining[i].Continuation = steps[pos].Continuation || steps[pos].AlbumRef != "" || i > 0 && splitAlbum
	}
	steps = append(append(steps[:pos:pos], remaining...), steps[pos+1:]...)
	var err error
	delivery.StepsJSON, err = encodeSteps(steps)
	return err
}

// failMedia 用封面替换失败的视频，其余失败项移出相册单独重试一次。
func failMedia(db *gorm.DB, delivery Delivery, steps []deliveryStep, failed int, cause error) error {
	delivery.LastError = cause.Error()
	media := steps[delivery.Position].Media
	item := media[failed]
	var remaining []deliveryStep
	if poster := cover(item); poster.URL != "" {
		media[failed] = poster
		remaining = append(remaining, deliveryStep{Media: media, Local: true})
	} else if len(media) > 1 {
		remaining = append(remaining, deliveryStep{Media: slices.Delete(media, failed, failed+1), Local: true})
		if item.Type != mediaVideo {
			remaining = append(remaining, deliveryStep{Media: []Media{item}, Local: true})
		}
	}
	if err := replaceStep(&delivery, steps, remaining); err != nil {
		return errors.Join(cause, err)
	}
	slog.Warn(fmt.Sprintf("RSS subscription #%d entry #%d media %d unavailable: %s (%d replacement steps)", delivery.SubscriptionID, delivery.EntryID, failed, logReason(cause), len(remaining)), "subscription_id", delivery.SubscriptionID, "entry_id", delivery.EntryID, "error", logReason(cause))
	return saveDelivery(db, &delivery)
}

// finishDelivery 在事务中推进订阅游标和下次投递时间，并删除已完成进度。
func finishDelivery(db *gorm.DB, id, entryID uint, now time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var sub Subscription
		if err := tx.First(&sub, id).Error; err != nil {
			return err
		}
		sub.Cursor = entryID
		if sub.Cursor >= sub.BatchThrough {
			sub.NextDelivery = now.Add(time.Duration(sub.IntervalMinutes) * time.Minute)
		}
		if err := tx.Save(&sub).Error; err != nil {
			return err
		}
		return tx.Delete(&Delivery{}, id).Error
	})
}

// retryDelay 读取平台错误中的 retry_after 秒数，加一秒后返回重试间隔。
func retryDelay(err error) (time.Duration, bool) {
	match := retryAfterPattern.FindStringSubmatch(err.Error())
	if len(match) != 2 {
		return 0, false
	}
	seconds, parseErr := strconv.ParseInt(match[1], 10, 64)
	if parseErr != nil || seconds < 0 {
		return 0, false
	}
	return time.Duration(seconds+1) * time.Second, true
}

// DeliveryState 返回当前订阅的投递状态，供检查命令显示。
func DeliveryState(ctx context.Context, id uint) (Delivery, bool, error) {
	db, err := database(ctx)
	if err != nil {
		return Delivery{}, false, err
	}
	delivery := Delivery{SubscriptionID: id}
	result := db.Find(&delivery)
	return delivery, result.RowsAffected > 0, result.Error
}

// prepareReadingPage 仅在首次确有阅读页需求时调用外部服务，失败状态随条目保存。
func prepareReadingPage(ctx context.Context, db *gorm.DB, s Settings, sub Subscription, entry *Entry, mediaCount int) error {
	if !sub.PublishesTelegraph() || entry.TelegraphAttempted || (len([]rune(plainHTML(entry.Body))) <= previewCharacters && mediaCount <= maxAlbumMedia) {
		return nil
	}
	page, err := publish(ctx, s, *entry)
	entry.TelegraphAttempted = true
	if err != nil {
		entry.TelegraphError = err.Error()
		slog.Warn(fmt.Sprintf("RSS entry #%d Telegraph publishing failed: %s", entry.ID, logReason(err)), "entry_id", entry.ID, "error", logReason(err))
	} else {
		entry.TelegraphURL = page
	}
	return db.Model(entry).Select("TelegraphAttempted", "TelegraphError", "TelegraphURL").Updates(entry).Error
}

// rejectedBeforeSend 判断错误是否明确表示平台发送前已拒绝该请求。
func rejectedBeforeSend(err error) bool {
	var failure *errcode.Error
	if !errors.As(err, &failure) {
		return false
	}
	switch failure.Code {
	case errcode.InvalidArgument, errcode.Unsupported, errcode.PermissionDenied, errcode.FailedPrecondition, errcode.NotFound:
		return true
	default:
		return false
	}
}

// saveDelivery 更新现有进度，避免发送期间退订后重新插入已删除记录。
func saveDelivery(db *gorm.DB, delivery *Delivery) error {
	result := db.Model(&Delivery{SubscriptionID: delivery.SubscriptionID}).Select("*").Updates(delivery)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delivery was removed before progress could be saved")
	}
	return nil
}
