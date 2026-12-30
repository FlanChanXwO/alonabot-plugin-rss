package subscription

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log/slog"
	"time"
)

// Refresh 抓取到期源；单个源失败保留状态，其余源继续处理。
func Refresh(ctx context.Context, settings Settings, now time.Time) error {
	db, err := database(ctx)
	if err != nil {
		return err
	}
	var sources []Source
	if err = db.Find(&sources).Error; err != nil {
		return err
	}
	var failures []error
	for _, source := range sources {
		if ctx.Err() != nil {
			return errors.Join(append(failures, ctx.Err())...)
		}
		var subscriptions []Subscription
		if err = db.Find(&subscriptions, Subscription{SourceID: source.ID}).Error; err != nil {
			return err
		}
		if len(subscriptions) == 0 || source.NextFetch.After(now) {
			continue
		}
		interval := subscriptions[0].IntervalMinutes
		for _, sub := range subscriptions {
			if sub.IntervalMinutes < interval {
				interval = sub.IntervalMinutes
			}
		}
		nextFetch := now.Add(time.Duration(interval) * time.Minute)
		parsed, fetchErr := fetch(ctx, source.URL, settings)
		if fetchErr != nil {
			source.NextFetch = nextFetch
			source.LastError = fetchErr.Error()
			if err = db.Model(&source).Select("NextFetch", "LastError").Updates(&source).Error; err != nil {
				return errors.Join(fetchErr, err)
			}
			slog.Warn(fmt.Sprintf("RSS source #%d fetch failed: %s. Next fetch at %s", source.ID, logReason(fetchErr), source.NextFetch.Format(time.RFC3339)), "source_id", source.ID, "error", logReason(fetchErr))
			continue
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			// HTTP 请求期间可能已全部退订，旧响应只能写回原来的源。
			result := tx.Find(&source, source.ID)
			if result.Error != nil || result.RowsAffected == 0 {
				return result.Error
			}
			source.Title = parsed.Title
			source.FetchedAt = now
			source.NextFetch = nextFetch
			source.LastError = ""
			return saveEntries(tx, &source, parsed.Items)
		})
		if err != nil {
			failures = append(failures, fmt.Errorf("refresh source %d: %w", source.ID, err))
		}
	}
	return errors.Join(failures...)
}
