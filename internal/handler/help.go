package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Help 展示 RSS 命令帮助。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道。
//
// 返回：回复发送失败时返回错误。
func Help(c *sdk.CommandContext, in commandInput) error {
	if _, _, err := input(c, in.Tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("help"))
}
