package subscription

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

const historyRetention = 7 * 24 * time.Hour

// cleanHistory 在成功抓取的事务中先确认回归条目，再释放已处理内容和过期身份。
func cleanHistory(tx *gorm.DB, sourceID uint, seen []string, now time.Time) error {
	// 整份列表只绑定一个参数，避免大源超过 SQLite 的参数数量上限。
	encoded, err := json.Marshal(seen)
	if err != nil {
		return err
	}
	present := tx.Table("json_each(?)", string(encoded)).Select("value")
	entries := tx.Model(&Entry{}).Where(Entry{SourceID: sourceID}).Session(&gorm.Session{})
	if err := entries.Where("missing_since IS NOT NULL AND identity IN (?)", present).Update("missing_since", nil).Error; err != nil {
		return err
	}
	if err := entries.Where("missing_since IS NULL AND identity NOT IN (?)", present).Update("missing_since", now.UTC()).Error; err != nil {
		return err
	}
	// 暂停期间跳过的条目不阻塞同源清理，暂停前的积压仍由订阅保护。
	handled := entries.Where("NOT EXISTS (?)", pendingSubscriptions(tx)).
		Where("NOT EXISTS (?)", tx.Model(&Delivery{}).Select("1").Where("entry_id = entries.id")).Session(&gorm.Session{})
	if err := handled.Where("missing_since <= ?", now.UTC().Add(-historyRetention)).Delete(&Entry{}).Error; err != nil {
		return err
	}
	return handled.Where("body <> '' OR media_json <> ''").Updates(map[string]any{"body": "", "media_json": ""}).Error
}

// pendingSubscriptions 供投递和清理共用，返回仍应收到外层条目的订阅。
func pendingSubscriptions(tx *gorm.DB) *gorm.DB {
	return tx.Model(&Subscription{}).Select("1").
		Where("source_id = entries.source_id AND cursor < entries.id").
		Where("entries.id <= pause_after OR entries.id > skip_through")
}

// removeUnusedSources 在退订或迁移事务中清理候选源，保留仍有订阅或投递引用的源。
func removeUnusedSources(tx, sources *gorm.DB) error {
	subscribed := tx.Model(&Subscription{}).Select("1").Where("source_id = sources.id")
	referenced := tx.Model(&Delivery{}).Select("1").Joins("JOIN entries ON entries.id = deliveries.entry_id").Where("entries.source_id = sources.id")
	unused := sources.Where("NOT EXISTS (?) AND NOT EXISTS (?)", subscribed, referenced).Session(&gorm.Session{})
	if err := tx.Where("source_id IN (?)", unused.Select("id")).Delete(&Entry{}).Error; err != nil {
		return err
	}
	return unused.Delete(&Source{}).Error
}
