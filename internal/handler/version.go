package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Version 回复插件版本。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道。
//   - p：已启动的 RSS 插件。
//
// 返回：读取版本或发送回复失败时返回错误。
func Version(c *sdk.CommandContext, in commandInput, p *sdk.Plugin) error {
	if _, _, err := input(c, in.Tail); err != nil {
		return failed(c, err)
	}
	version, err := p.Version()
	if err != nil {
		return err
	}
	return c.Reply(c.T("version", "version", version))
}
