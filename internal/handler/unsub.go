package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Unsubscribe 删除指定订阅，缺少参数时展示选择按钮。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：订阅编号或 URL；不填则显示选择按钮。
//
// 返回：回复发送失败时返回错误。
func Unsubscribe(c *sdk.CommandContext, in commandInput) error {
	target, args, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) == 0 {
		rows, e := subscription.List(c, target)
		if e != nil {
			return failed(c, e)
		}
		if len(rows) == 0 {
			return c.Reply(c.T("empty"))
		}
		return buttons(c, c.Reply(c.T("select_remove"), button.Selection(target, rows, true)))
	}
	if len(args) != 1 {
		return c.Reply(c.T("usage_unsub"))
	}
	if err = subscription.Remove(c, target, args[0]); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("removed"))
}
