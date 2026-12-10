package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// List 展示当前目标的订阅。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道；默认列出当前会话。
//
// 返回：回复发送失败时返回错误。
func List(c *sdk.CommandContext, in commandInput) error {
	target, _, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	return c.Reply(listText(c, rows))
}
