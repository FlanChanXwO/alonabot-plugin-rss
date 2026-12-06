package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/button"
)

// UnsubscribeAll 请求确认当前目标的全部退订操作。
func UnsubscribeAll(c *sdk.CommandContext, tail string) error {
	target, _, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("confirm_clear"), button.ClearButton(c.T("confirm"), c.T("cancel"), target))
}
