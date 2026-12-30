// Package plugin 提供 RSS 插件的公开构造入口。
package plugin

import (
	"context"
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/handler"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/task"
	"gorm.io/gorm"
)

//go:embed plugin.yaml plugin_config_schema.json i18n
var projectFiles embed.FS

// New 创建独立 RSS 插件并注册命令、设置按钮和刷新投递任务。
func New() *sdk.Plugin {
	metadata := component.FromFS(projectFiles)
	p := sdk.NewPlugin(metadata)
	p.OnConfigLoad(subscription.MigrateConfig)
	gormdb.Migrate(p, func(ctx context.Context, db *gorm.DB) error {
		return subscription.Migrate(ctx, db, subscription.Configure(p.Config()))
	})
	p.OnReady(func(context.Context) error { return subscription.Configure(p.Config()).Validate() })

	handler.Register(p, metadata.Version)
	button.Register(p)
	handler.RegisterDocuments(p)
	task.Register(p)
	return p
}
