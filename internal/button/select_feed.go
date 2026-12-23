package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// SelectFeed 打开已授权订阅的设置。
func SelectFeed(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	return editSettings(c, c.Event().Ref(), row, value)
}

// openDeliverySettings 在推送所在会话重新鉴权，另发面板以保留原消息。
func openDeliverySettings(c *sdk.ButtonContext, id uint) error {
	row, err := authorize(c, Value{Target: subscription.Target{Instance: c.Instance(), Session: c.Session()}, ID: id})
	if err != nil {
		return failure(c, err)
	}
	return SendSettings(c, row)
}
