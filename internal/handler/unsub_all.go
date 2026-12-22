package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/button"
)

// UnsubscribeAll 请求确认当前目标的全部退订操作。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道；不填时请求清空当前会话。
//
// 返回：回复发送失败时返回错误。
func UnsubscribeAll(c *sdk.CommandContext, in commandInput) error {
	target, _, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	return buttons(c, c.Reply(c.T("confirm_clear"), button.ClearButton(c.T("confirm"), c.T("cancel"), target)))
}
