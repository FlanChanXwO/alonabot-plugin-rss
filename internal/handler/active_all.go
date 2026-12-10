package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// ActivateAll 恢复当前目标的全部订阅。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道；不填时恢复当前会话订阅。
//
// 返回：回复发送失败时返回错误。
func ActivateAll(c *sdk.CommandContext, in commandInput) error {
	target, _, err := input(c, in.Tail)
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
