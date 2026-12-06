package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Subscribe 建立订阅并回复源编号。
func Subscribe(c *sdk.CommandContext, tail string) error {
	target, args, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) != 1 {
		return c.Reply(c.T("usage_sub"))
	}
	row, duplicate, err := subscription.Subscribe(c, target, args[0], subscription.Configure(c.Config()))
	if err != nil {
		return failed(c, err)
	}
	key := "subscribed"
	if duplicate {
		key = "duplicate"
	}
	return c.Reply(c.T(key, "id", row.ID, "title", row.Source.Title))
}
