package button

import "github.com/AlonaBot/AlonaBot/sdk"

// SelectFeed 打开已授权订阅的设置。
func SelectFeed(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	return editSettings(c, c.Event().Ref(), row, value)
}
