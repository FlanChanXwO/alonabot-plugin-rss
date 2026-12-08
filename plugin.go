// Package plugin 提供 RSS 插件的公开构造入口。
package plugin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss"
)

//go:embed plugin.yaml plugin_config_schema.json i18n
var projectFiles embed.FS

// New 创建独立 RSS 插件并注册命令、设置按钮和刷新投递任务。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(projectFiles))
	rss.Register(p)
	return p
}
