package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Unsubscribe 删除指定订阅，缺少参数时展示选择按钮。
func Unsubscribe(c *sdk.CommandContext, tail string) error {
	target, args, err := input(c, tail)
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
		return c.Reply(c.T("select_remove"), button.Selection(target, rows, true))
	}
	if len(args) != 1 {
		return c.Reply(c.T("usage_unsub"))
	}
	if err = subscription.Remove(c, target, args[0]); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("removed"))
}
