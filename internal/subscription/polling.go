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
		source.NextFetch = now.Add(time.Duration(interval) * time.Minute)
		parsed, fetchErr := fetch(ctx, source.URL, settings)
		if fetchErr != nil {
			source.LastError = fetchErr.Error()
			if err = db.Save(&source).Error; err != nil {
				return errors.Join(fetchErr, err)
			}
			slog.Warn(fmt.Sprintf("RSS source #%d fetch failed: %s. Next fetch at %s", source.ID, logReason(fetchErr), source.NextFetch.Format(time.RFC3339)), "source_id", source.ID, "error", logReason(fetchErr))
			continue
		}
		source.Title = parsed.Title
		source.FetchedAt = now
		source.LastError = ""
		err = db.Transaction(func(tx *gorm.DB) error {
			if e := saveEntries(tx, source.ID, source.URL, parsed.Items); e != nil {
				return e
			}
			if e := tx.Save(&source).Error; e != nil {
				return e
			}
			latest, e := latestEntryID(tx, source.ID)
			if e != nil {
				return e
			}
			for _, snapshot := range subscriptions {
				var sub Subscription
				if e := tx.First(&sub, snapshot.ID).Error; e != nil {
					if errors.Is(e, gorm.ErrRecordNotFound) {
						continue
					}
					return e
				}
				if sub.Paused {
					sub.SkipThrough = latest
					if e := tx.Save(&sub).Error; e != nil {
						return e
					}
				}
			}
			return nil
		})
		if err != nil {
			failures = append(failures, fmt.Errorf("refresh source %d: %w", source.ID, err))
		}
	}
	return errors.Join(failures...)
}
