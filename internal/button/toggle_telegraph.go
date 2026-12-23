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
	if err = subscription.SetTelegraph(c, value.Target, row.ID, !row.Telegraph); err != nil {
		return failure(c, err)
	}
	row, err = authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	return editSettings(c, c.Event().Ref(), row, value)
}
