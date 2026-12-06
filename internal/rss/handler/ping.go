package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// Ping 回复存活检查。
func Ping(c *sdk.CommandContext, tail string) error {
	if _, _, err := input(c, tail); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("pong"))
}
