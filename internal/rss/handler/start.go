package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Start 展示 RSS 插件入口。
func Start(c *sdk.CommandContext, tail string) error {
	if _, _, err := input(c, tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("help"))
}
