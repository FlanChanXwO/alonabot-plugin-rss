// Package subscription 管理按实例、会话和话题隔离的 RSS 订阅、条目与投递进度。
// 数据库从当前调用的 Context 获取，刷新和发送由框架任务触发。
package subscription

import (
	"context"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

// Target 指定订阅所属的实例和会话，Session 包含话题。
type Target struct {
	Instance string
	Session  string
}

// Source 保存源地址和抓取状态。
type Source struct {
	ID        uint   `gorm:"primaryKey"`
	URL       string `gorm:"uniqueIndex"`
	Title     string
	FetchedAt time.Time
	NextFetch time.Time
	LastError string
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
	TelegraphPending bool // 旧版已勾选但未配置发布账号，等待在订阅中确认。
	IntervalMinutes  int
	Cursor           uint
	NextDelivery     time.Time
	PauseAfter       uint // 暂停前已经发现的条目上界，其未决投递继续保留。
	SkipThrough      uint // 暂停期间发现的条目上界，恢复后跳过该区间。
	BatchThrough     uint // 本轮投递已经发现的条目上界，积压条目共享一次投递间隔。
}

// PublishesTelegraph 报告该订阅是否允许发布和展示公开阅读页。
func (s Subscription) PublishesTelegraph() bool { return s.Telegraph && !s.TelegraphPending }

// Entry 保存可在重启后继续投递的完整条目。
type Entry struct {
	ID                 uint   `gorm:"primaryKey"`
	SourceID           uint   `gorm:"uniqueIndex:source_entry;index"`
	Identity           string `gorm:"uniqueIndex:source_entry"`
	Title              string
	Link               string
	Body               string
	MediaJSON          string
	TelegraphURL       string
	TelegraphAttempted bool
	TelegraphError     string
	PublishedAt        time.Time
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
	// 只有旧行的新列为 NULL。后续修改账号或重启都不改变已确认的选择。
	missing := settings.TelegraphAccount == "" && settings.TelegraphToken == ""
	return db.Model(&Subscription{}).Where("telegraph_pending IS NULL").Update("telegraph_pending", gorm.Expr("telegraph AND ?", missing)).Error
}

// latestEntryID 只读指定源的最大条目编号，空源返回零。
func latestEntryID(db *gorm.DB, sourceID uint) (uint, error) {
	var entry Entry
	err := db.Select("ID").Order(clause.OrderByColumn{Column: clause.PrimaryColumn, Desc: true}).Limit(1).Find(&entry, Entry{SourceID: sourceID}).Error
	return entry.ID, err
}
