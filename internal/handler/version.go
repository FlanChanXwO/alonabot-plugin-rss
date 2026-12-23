package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Version 回复插件版本。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道。
//   - version：组件清单中的版本。
//
// 返回：回复发送失败时返回错误。
func Version(c *sdk.CommandContext, in commandInput, version string) error {
	if _, _, err := input(c, in.Tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("version", "version", version))
}
