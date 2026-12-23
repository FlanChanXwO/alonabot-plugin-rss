package subscription

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Listing 连接订阅与源的展示内容。
type Listing struct {
	Subscription
	Source Source
}

// List 返回目标订阅，按编号排序。
func List(ctx context.Context, target Target) ([]Listing, error) {
	db, err := database(ctx)
	if err != nil {
		return nil, err
	}
	var subs []Subscription
	if err = db.Find(&subs, Subscription{Instance: target.Instance, Session: target.Session}).Error; err != nil {
		return nil, err
	}
	rows := make([]Listing, 0, len(subs))
	for _, sub := range subs {
		var src Source
		if err = db.First(&src, sub.SourceID).Error; err != nil {
			return nil, err
		}
		rows = append(rows, Listing{Subscription: sub, Source: src})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows, nil
}

// Subscribe 抓取源并为目标建立已有条目基线。
func Subscribe(ctx context.Context, target Target, rawURL string, settings Settings) (Listing, bool, error) {
	if err := validateURL(rawURL); err != nil {
		return Listing{}, false, err
	}
	db, err := database(ctx)
	if err != nil {
		return Listing{}, false, err
	}
	src := Source{URL: rawURL}
	sourceLookup := db.Limit(1).Find(&src, Source{URL: rawURL})
	err = sourceLookup.Error
	if err == nil && sourceLookup.RowsAffected == 0 {
		// 提前结束抓取，给回复留出时间，数据库操作仍用原上下文。
		fetchCtx := ctx
		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			fetchCtx, cancel = context.WithDeadline(ctx, deadline.Add(-5*time.Second))
			defer cancel()
		}
		parsed, e := fetch(fetchCtx, rawURL, settings)
		if e != nil {
			return Listing{}, false, e
		}
		src.Title = parsed.Title
		err = db.Transaction(func(tx *gorm.DB) error {
			if e := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&src).Error; e != nil {
				return e
			}
			if e := tx.Take(&src, Source{URL: rawURL}).Error; e != nil {
				return e
			}
			if e := saveEntries(tx, src.ID, src.URL, parsed.Items); e != nil {
				return e
			}
			src.FetchedAt = time.Now()
			src.NextFetch = src.FetchedAt.Add(time.Duration(settings.RefreshMinutes) * time.Minute)
			return tx.Save(&src).Error
		})
	}
	if err != nil {
		return Listing{}, false, fmt.Errorf("prepare source: %w", err)
	}
	sub := Subscription{Instance: target.Instance, Session: target.Session, SourceID: src.ID}
	subscriptionLookup := db.Limit(1).Find(&sub, sub)
	err = subscriptionLookup.Error
	if err == nil && subscriptionLookup.RowsAffected > 0 {
		return Listing{Subscription: sub, Source: src}, true, nil
	}
	if err != nil {
		return Listing{}, false, err
	}
	sub.IntervalMinutes = settings.RefreshMinutes
	sub.Telegraph = true
	err = db.Transaction(func(tx *gorm.DB) error {
		var entries []Entry
		if e := tx.Find(&entries, Entry{SourceID: src.ID}).Error; e != nil {
			return e
		}
		for _, entry := range entries {
			if entry.ID > sub.Cursor {
				sub.Cursor = entry.ID
			}
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&sub)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return tx.Take(&sub, Subscription{Instance: target.Instance, Session: target.Session, SourceID: src.ID}).Error
		}
		return nil
	})
	if err != nil {
		return Listing{}, false, err
	}
	return Listing{Subscription: sub, Source: src}, false, nil
}

// Select 返回当前目标内匹配编号或 URL 的订阅。
func Select(ctx context.Context, target Target, selector string) (Listing, error) {
	rows, err := List(ctx, target)
	if err != nil {
		return Listing{}, err
	}
	for _, row := range rows {
		if selector == strconv.FormatUint(uint64(row.ID), 10) || selector == row.Source.URL {
			return row, nil
		}
	}
	return Listing{}, fmt.Errorf("subscription %q not found in this target", selector)
}

// Remove 删除目标订阅及其投递进度。
func Remove(ctx context.Context, target Target, selector string) error {
	row, err := Select(ctx, target, selector)
	if err != nil {
		return err
	}
	db, err := database(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Delete(&Delivery{}, row.ID).Error; e != nil {
			return e
		}
		return tx.Delete(&row.Subscription).Error
	})
}

// Change 在事务中更新订阅设置。
func Change(ctx context.Context, target Target, id uint, change func(*Subscription)) error {
	row, err := Select(ctx, target, strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return err
	}
	db, err := database(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		sub := row.Subscription
		if e := tx.First(&sub, sub.ID).Error; e != nil {
			return e
		}
		change(&sub)
		return tx.Save(&sub).Error
	})
}

// SetPaused 切换暂停状态，保留暂停前进度并标记暂停期间应跳过的区间。
func SetPaused(ctx context.Context, target Target, id uint, paused bool) error {
	row, err := Select(ctx, target, strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return err
	}
	db, err := database(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var sub Subscription
		if e := tx.First(&sub, row.ID).Error; e != nil {
			return e
		}
		if sub.Paused == paused {
			return nil
		}
		var entries []Entry
		if e := tx.Find(&entries, Entry{SourceID: sub.SourceID}).Error; e != nil {
			return e
		}
		latest := sub.Cursor
		for _, entry := range entries {
			if entry.ID > latest {
				latest = entry.ID
			}
		}
		if paused {
			sub.PauseAfter = latest
		}
		sub.SkipThrough = latest
		sub.Paused = paused
		return tx.Save(&sub).Error
	})
}

// ErrTooManyTags 供命令与标签输入提示各自的用法。
var ErrTooManyTags = errors.New("at most three tags are allowed")

// SetTags 统一处理命令和对话输入，空列表清除标签。
func SetTags(ctx context.Context, target Target, id uint, fields []string) error {
	if len(fields) > 3 {
		return ErrTooManyTags
	}
	tags := make([]string, 0, len(fields))
	for _, tag := range fields {
		tag = strings.TrimPrefix(tag, "#")
		if tag == "" {
			return fmt.Errorf("tag must not be empty")
		}
		tags = append(tags, "#"+tag)
	}
	return Change(ctx, target, id, func(s *Subscription) { s.Tags = strings.Join(tags, " ") })
}

// SetInterval 修改投递间隔，并使下一轮重新计算源抓取时机。
func SetInterval(ctx context.Context, target Target, id uint, minutes int) error {
	row, err := Select(ctx, target, strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return err
	}
	if err = Change(ctx, target, id, func(s *Subscription) { s.IntervalMinutes = minutes; s.NextDelivery = time.Time{} }); err != nil {
		return err
	}
	db, err := database(ctx)
	if err != nil {
		return err
	}
	src := row.Source
	src.NextFetch = time.Time{}
	return db.Save(&src).Error
}

// SetTelegraph 修改订阅的阅读页开关。
func SetTelegraph(ctx context.Context, target Target, id uint, enabled bool) error {
	return Change(ctx, target, id, func(s *Subscription) { s.Telegraph = enabled })
}
