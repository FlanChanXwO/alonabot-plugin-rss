package handler

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// SetFeedTag 保存订阅的三个以内标签；只有编号时清空标签。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：订阅编号和最多三个标签；省略标签则清空。
//
// 返回：回复发送失败时返回错误。
func SetFeedTag(c *sdk.CommandContext, in commandInput) error {
	target, args, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) < 1 || len(args) > 4 {
		return c.Reply(c.T("usage_tags"))
	}
	id, err := subscriptionID(args[0])
	if err != nil {
		return failed(c, err)
	}
	tags := make([]string, 0, len(args)-1)
	for _, tag := range args[1:] {
		tag = strings.TrimPrefix(tag, "#")
		if tag == "" {
			return failed(c, fmt.Errorf("tag must not be empty"))
		}
		tags = append(tags, "#"+tag)
	}
	if err = subscription.SetTags(c, target, id, strings.Join(tags, " ")); err != nil {
		return failed(c, err)
	}
	return c.Reply(c.T("updated"))
}
