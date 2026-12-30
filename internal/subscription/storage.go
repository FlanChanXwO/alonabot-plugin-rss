// Package subscription 管理按实例、会话和话题隔离的 RSS 订阅、条目与投递进度。
// 数据库从当前调用的 Context 获取，刷新和发送由框架任务触发。
package subscription

import (
	"context"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
	"time"
)

// Target 指定订阅所属的实例和会话，Session 包含话题。
type Target struct {
	Instance string
	Session  string
}

// Source 保存源地址和抓取状态。
type Source struct {
	ID            uint   `gorm:"primaryKey"`
	URL           string `gorm:"uniqueIndex"`
	Title         string
	FetchedAt     time.Time
	NextFetch     time.Time
	LastError     string
	LatestEntryID uint // 已发现的条目上界，清理历史时保持递增。
}

// Subscription 保存目标独立设置与条目游标。
type Subscription struct {
	ID               uint   `gorm:"primaryKey"`
	Instance         string `gorm:"uniqueIndex:target_source"`
	Session          string `gorm:"uniqueIndex:target_source"`
	SourceID         uint   `gorm:"uniqueIndex:target_source"`
	Tags             string
	Paused           bool
	Telegraph        bool
	TelegraphPending bool // 仅用于识别尚未迁移的旧订阅。
	IntervalMinutes  int
	Cursor           uint
	NextDelivery     time.Time
	PauseAfter       uint // 暂停前已经发现的条目上界，其未决投递继续保留。
	SkipThrough      uint // 暂停期间发现的条目上界，恢复后跳过该区间。
	BatchThrough     uint // 本轮投递已经发现的条目上界，积压条目共享一次投递间隔。
}

// Entry 保存源内去重标识，仍需投递时保留完整内容。
type Entry struct {
	ID                 uint   `gorm:"primaryKey"`
	SourceID           uint   `gorm:"uniqueIndex:source_entry;index"`
	Identity           string `gorm:"uniqueIndex:source_entry"`
	Title              string
	Link               string
	Body               string
	MediaJSON          string // 无媒体时也保存 JSON，空字符串表示投递内容已释放。
	TelegraphURL       string
	TelegraphAttempted bool
	TelegraphError     string
	PublishedAt        time.Time
	MissingSince       *time.Time // 首次成功抓取发现条目缺席的时间，回到源中时清空。
}

// Delivery 保存一个订阅当前条目的投递进度，未知结果停止自动重发。
type Delivery struct {
	SubscriptionID uint `gorm:"primaryKey"`
	EntryID        uint
	StepsJSON      string
	Position       int
	CaptionSent    bool
	Unknown        bool
	LastError      string
	ReceiptsJSON   string
}

// Destination 保存同一目标共享的发送节奏。
type Destination struct {
	Key      string `gorm:"primaryKey"`
	NextSend time.Time
}

// database 取得受管 GORM 连接，并绑定当前调用上下文。
func database(ctx context.Context) (*gorm.DB, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("open RSS database: %w", err)
	}
	return db.WithContext(ctx), nil
}

// Migrate 创建插件自有表，连接生命周期由 SDK 管理。
func Migrate(ctx context.Context, db *gorm.DB, settings Settings) error {
	db = db.WithContext(ctx)
	if err := db.AutoMigrate(&Source{}, &Subscription{}, &Entry{}, &Delivery{}, &Destination{}); err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		// 直接从旧版升级时，NULL 行中只有已勾选且缺少账号的订阅曾需要确认。
		missing := settings.TelegraphAccount == "" && settings.TelegraphToken == ""
		if err := tx.Model(&Subscription{}).
			Where("telegraph_pending IS NULL OR telegraph_pending = ?", true).
			Updates(map[string]any{
				"telegraph":         gorm.Expr("CASE WHEN COALESCE(telegraph_pending, telegraph AND ?) THEN ? ELSE telegraph END", missing, settings.DefaultTelegraph),
				"telegraph_pending": false,
			}).Error; err != nil {
			return err
		}
		if err := removeUnusedSources(tx, tx.Model(&Source{})); err != nil {
			return err
		}
		latest := tx.Model(&Entry{}).Select("COALESCE(MAX(id), 0)").Where("source_id = sources.id")
		return tx.Model(&Source{}).Where("latest_entry_id IS NULL").Update("latest_entry_id", latest).Error
	})
}

// latestEntryID 读取源的持久化上界，已过期的末条也计入暂停和批次边界。
func latestEntryID(db *gorm.DB, sourceID uint) (uint, error) {
	var source Source
	err := db.Select("latest_entry_id").First(&source, sourceID).Error
	return source.LatestEntryID, err
}
