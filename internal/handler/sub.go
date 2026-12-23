package handler

import (
	"context"
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Subscribe 建立订阅并回复源编号。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：源 URL，可附目标频道。
//
// 返回：回复发送失败时返回错误。
func Subscribe(c *sdk.CommandContext, in commandInput) error {
	target, args, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) != 1 {
		return c.Reply(c.T("usage_sub"))
	}
	row, duplicate, err := subscription.Subscribe(c, target, args[0], subscription.Configure(c.Config()))
	if err != nil {
		return c.Reply(c.T("error", "error", subscriptionError(c, err)))
	}
	if duplicate {
		return c.Reply(c.T("duplicate", "id", row.ID, "title", row.Source.Title))
	}
	return button.SendSubscribed(c, target, row)
}

// subscriptionError 为单次订阅和批量导入提供相同的超时提示。
func subscriptionError(c replyContext, err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return c.T("feed_timeout")
	}
	return err.Error()
}
