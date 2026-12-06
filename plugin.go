// Package plugin 提供 RSS 插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss"
)

// New 创建独立 RSS 插件并注册命令、设置按钮和刷新投递任务。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	rss.Register(p)
	return p
}
