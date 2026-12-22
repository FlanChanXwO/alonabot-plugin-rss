package handler

import (
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Settings 展示当前目标的订阅设置按钮。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可选订阅编号；省略时列出可设置的订阅。
//
// 返回：配置面板或回复发送失败时返回错误。
func Settings(c *sdk.CommandContext, in commandInput) error {
	target, args, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) > 1 {
		return failed(c, fmt.Errorf("expected at most one subscription ID"))
	}
	if len(args) == 1 {
		row, e := subscription.Select(c, target, args[0])
		if e != nil {
			return failed(c, e)
		}
		return buttons(c, button.SendSettings(c, row))
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	if len(rows) == 0 {
		return c.Reply(c.T("empty"))
	}
	return buttons(c, c.Reply(c.T("select_feed"), button.Selection(target, rows, false)))
}
