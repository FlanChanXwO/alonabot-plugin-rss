package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Version 回复插件版本。
func Version(c *sdk.CommandContext, tail string) error {
	if _, _, err := input(c, tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("version"))
}
