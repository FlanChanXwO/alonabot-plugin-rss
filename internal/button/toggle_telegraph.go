package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// ToggleTelegraph 切换阅读页设置并刷新按钮消息。
func ToggleTelegraph(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	// 旧面板没有明确的发布意图，仅刷新，避免点击旧的关闭按钮反而公开内容。
	if value.Publish == nil {
		return editSettings(c, c.Event().Ref(), row, value)
	}
	if err = subscription.SetTelegraph(c, value.Target, row.ID, *value.Publish); err != nil {
		return failure(c, err)
	}
	value.Publish = nil
	row, err = authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	return editSettings(c, c.Event().Ref(), row, value)
}
