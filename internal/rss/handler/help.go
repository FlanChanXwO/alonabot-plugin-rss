package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Help 展示 RSS 命令帮助。
func Help(c *sdk.CommandContext, tail string) error {
	if _, _, err := input(c, tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("help"))
}
