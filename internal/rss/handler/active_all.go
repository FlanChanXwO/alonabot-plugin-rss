package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// ActivateAll 恢复当前目标的全部订阅。
func ActivateAll(c *sdk.CommandContext, tail string) error {
	target, _, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	for _, row := range rows {
		if err = subscription.SetPaused(c, target, row.ID, false); err != nil {
			return failed(c, err)
		}
	}
	return c.Reply(c.T("updated"))
}
