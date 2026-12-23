package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// TogglePause 切换暂停状态并刷新按钮消息。
func TogglePause(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	if err = subscription.SetPaused(c, value.Target, row.ID, !row.Paused); err != nil {
		return failure(c, err)
	}
	row, err = authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	return editSettings(c, c.Event().Ref(), row, value)
}
