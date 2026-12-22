package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SendInterval 沿用原项目同目标每条物理消息三点五秒的发送节奏。
const SendInterval = 3500 * time.Millisecond

type deliveryStep struct {
	Media []Media
	Local bool
	Text  bool
}

var retryAfterPattern = regexp.MustCompile(`retry_after=(\d+) seconds`)

// stepsFor 按源顺序分组可合并媒体，并在末尾追加正文步骤。
func stepsFor(media []Media) []deliveryStep {
	steps := make([]deliveryStep, 0)
	for index := 0; index < len(media); {
		end := index + 1
		if media[index].Type == mediaImage || media[index].Type == mediaVideo {
			for end < len(media) && end-index < maxAlbumMedia && (media[end].Type == mediaImage || media[end].Type == mediaVideo) {
				end++
			}
		}
		steps = append(steps, deliveryStep{Media: media[index:end], Local: media[index].Type == mediaAnimation || !strings.HasPrefix(media[index].URL, "https://")})
		index = end
	}
	return append(steps, deliveryStep{Text: true})
}

// encodeSteps 将投递步骤编码为持久化 JSON。
func encodeSteps(steps []deliveryStep) (string, error) {
	encoded, err := json.Marshal(steps)
	return string(encoded), err
}

// Deliver 执行一项到期投递步骤；每次调度保存进度后返回。
func Deliver(ctx context.Context, settings Settings, now time.Time) error {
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
			slog.Warn("RSS skipped delivery for an invalid subscription session", "subscription_id", sub.ID, "instance", sub.Instance, "error", parseErr)
			continue
		}
		if instance != sub.Instance {
			slog.Warn("RSS skipped delivery for a subscription assigned to a different instance", "subscription_id", sub.ID, "instance", sub.Instance, "session_instance", instance)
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
		delivery := Delivery{SubscriptionID: sub.ID}
		deliveryLookup := db.Find(&delivery)
		err = deliveryLookup.Error
		if err == nil && deliveryLookup.RowsAffected == 0 {
			if sub.NextDelivery.After(now) {
				continue
			}
			var entries []Entry
			if err = db.Find(&entries, Entry{SourceID: sub.SourceID}).Error; err != nil {
				return err
			}
			sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
			var next *Entry
			for index := range entries {
				if entries[index].ID > sub.Cursor && (entries[index].ID <= sub.PauseAfter || entries[index].ID > sub.SkipThrough) {
					next = &entries[index]
					break
				}
			}
			if next == nil {
				if sub.SkipThrough > sub.Cursor {
					sub.Cursor = sub.SkipThrough
					if err = db.Save(&sub).Error; err != nil {
						return err
					}
				}
				continue
			}
			if sub.BatchThrough <= sub.Cursor {
				sub.BatchThrough = entries[len(entries)-1].ID
				if err = db.Save(&sub).Error; err != nil {
					return err
				}
			}
			var media []Media
			if err = json.Unmarshal([]byte(next.MediaJSON), &media); err != nil {
				return err
			}
			if err = prepareReadingPage(ctx, db, settings, sub, next, len(media)); err != nil {
				return err
			}
			if len(media) > maxAlbumMedia && sub.Telegraph && next.TelegraphURL != "" {
				media = nil
			}
			delivery.EntryID = next.ID
			delivery.StepsJSON, err = encodeSteps(stepsFor(media))
			if err != nil {
				return err
			}
			if err = db.Create(&delivery).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if delivery.Unknown {
			continue
		}
		return deliverStep(ctx, db, settings, now, sub, destination, delivery)
	}
	return nil
}

// deliverStep 执行当前投递步骤，保存回执与进度，并返回发送及存储错误。
func deliverStep(ctx context.Context, db *gorm.DB, settings Settings, now time.Time, sub Subscription, destination Destination, delivery Delivery) error {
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
	telegraph := entry.TelegraphURL
	rich, caption, err := render(entry, source, sub, settings, telegraph)
	if err != nil {
		return err
	}
	if !step.Text && telegraph != "" && len(utf16.Encode([]rune(caption))) > maxCaptionUnits {
		brief := settings
		brief.PreviewCharacters = 0
		_, caption, err = render(entry, source, sub, brief, telegraph)
		if err != nil {
			return err
		}
	}
	if step.Text && delivery.CaptionSent {
		return finishDelivery(db, sub.ID, entry.ID, now)
	}
	plain := caption
	if len(utf16.Encode([]rune(caption))) > maxCaptionUnits || delivery.CaptionSent {
		caption = ""
	}
	var chain message.Chain
	if step.Text {
		chain = message.Chain{rich}
	} else {
		for index, item := range step.Media {
			source := message.MediaSource{HTTPSURL: item.URL}
			mime := ""
			if step.Local || item.Type == mediaAnimation || !strings.HasPrefix(item.URL, "https://") {
				source, mime, err = upload(ctx, item, settings)
				if err != nil {
					return failMedia(db, delivery, steps, step, err)
				}
			}
			title := ""
			if index == 0 {
				title = caption
			}
			chain = append(chain, mediaSegment(item, source, mime, title))
		}
	}
	// 先记录未知状态，再触发平台副作用；进程中断时保留人工检查入口。
	delivery.Unknown = true
	if err = saveDelivery(db, &delivery); err != nil {
		return err
	}
	result, sendErr := send.Send(ctx, sub.Session, chain, send.Options{KeepSegmentIndexes: true})
	if (result == nil || result.Status == message.SendRejected) && errcode.Of(sendErr) == errcode.Unsupported && (step.Text || caption != "") {
		// OneBot 11 等平台不接受富文本和媒体说明，改发纯文本；媒体去掉说明后，正文由末尾步骤发送。
		if step.Text {
			chain = message.Chain{message.Text(plain)}
		} else {
			chain = withoutCaptions(chain)
			caption = ""
		}
		result, sendErr = send.Send(ctx, sub.Session, chain, send.Options{KeepSegmentIndexes: true})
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
	}
	if sendErr == nil && result != nil && result.Status == message.SendAccepted {
		delivery.Position++
		if !step.Text && caption != "" {
			delivery.CaptionSent = true
		}
	} else {
		if sendErr == nil {
			sendErr = fmt.Errorf("platform returned an incomplete send result")
		}
		delivery.LastError = sendErr.Error()
		if delay, ok := retryDelay(sendErr); ok {
			destination.NextSend = now.Add(delay)
			return db.Transaction(func(tx *gorm.DB) error {
				if e := saveDelivery(tx, &delivery); e != nil {
					return e
				}
				return tx.Save(&destination).Error
			})
		} else if result == nil || result.Status == message.SendUnknown {
			delivery.Unknown = true
		} else if !step.Text {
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
				if accepted[0] && caption != "" {
					delivery.CaptionSent = true
				}
				remaining := make([]deliveryStep, 0)
				for index, item := range step.Media {
					if !accepted[uint32(index)] {
						remaining = append(remaining, deliveryStep{Media: []Media{item}, Local: true})
					}
				}
				if len(step.Media) == 1 && step.Local {
					delivery.Position++
				} else {
					steps = append(append(steps[:delivery.Position:delivery.Position], remaining...), steps[delivery.Position+1:]...)
					delivery.StepsJSON, err = encodeSteps(steps)
					if err != nil {
						return err
					}
				}
			}
		} else {
			// 文本明确失败保留错误，避免每次调度盲目重发。
			delivery.Unknown = true
		}
		slog.Warn("RSS delivery did not complete", "subscription_id", sub.ID, "entry_id", entry.ID, "error", sendErr)
	}
	weight := len(step.Media)
	if weight == 0 {
		weight = 1
	}
	destination.NextSend = now.Add(time.Duration(weight) * SendInterval)
	err = db.Transaction(func(tx *gorm.DB) error {
		if e := saveDelivery(tx, &delivery); e != nil {
			return e
		}
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&destination).Error
	})
	return errors.Join(err, sendErr)
}

// failMedia 记录媒体准备失败，将相册拆为单项或跳过失败单项后保存进度。
func failMedia(db *gorm.DB, delivery Delivery, steps []deliveryStep, step deliveryStep, cause error) error {
	delivery.LastError = cause.Error()
	if len(step.Media) > 1 {
		singles := make([]deliveryStep, 0, len(step.Media))
		for _, item := range step.Media {
			singles = append(singles, deliveryStep{Media: []Media{item}, Local: true})
		}
		steps = append(append(steps[:delivery.Position:delivery.Position], singles...), steps[delivery.Position+1:]...)
		var err error
		delivery.StepsJSON, err = encodeSteps(steps)
		if err != nil {
			return errors.Join(cause, err)
		}
	} else {
		delivery.Position++
	}
	return errors.Join(fmt.Errorf("prepare RSS media: %w", cause), saveDelivery(db, &delivery))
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
	if !sub.Telegraph || entry.TelegraphAttempted || (s.TelegraphToken == "" && s.TelegraphAccount == "") || (len([]rune(plainHTML(entry.Body))) <= s.PreviewCharacters && mediaCount <= maxAlbumMedia) {
		return nil
	}
	page, err := publish(ctx, s, *entry)
	entry.TelegraphAttempted = true
	if err != nil {
		entry.TelegraphError = err.Error()
		slog.Warn("RSS Telegraph publishing failed", "entry_id", entry.ID, "error", err)
	} else {
		entry.TelegraphURL = page
	}
	return db.Save(entry).Error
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
