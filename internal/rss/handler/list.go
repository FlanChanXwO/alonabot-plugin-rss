package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// List 展示当前目标的订阅。
func List(c *sdk.CommandContext, tail string) error {
	target, _, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	return c.Reply(listText(c, rows))
}
