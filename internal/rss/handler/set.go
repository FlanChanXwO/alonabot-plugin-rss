package handler

import (
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Settings 展示当前目标的订阅设置按钮。
func Settings(c *sdk.CommandContext, tail string) error {
	target, args, err := input(c, tail)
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
		return button.SendSettings(c, row)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	if len(rows) == 0 {
		return c.Reply(c.T("empty"))
	}
	return c.Reply(c.T("select_feed"), button.Selection(target, rows, false))
}
