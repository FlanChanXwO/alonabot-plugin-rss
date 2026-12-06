package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Import 提示通过框架消息入口上传 OPML 文件。
func Import(c *sdk.CommandContext, tail string) error {
	_, _, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("import_hint"))
}
