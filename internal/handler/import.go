package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Import 提示通过框架消息入口上传 OPML 文件。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道；本命令仅回复上传说明。
//
// 返回：回复发送失败时返回错误。
func Import(c *sdk.CommandContext, in commandInput) error {
	_, _, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("import_hint"))
}
