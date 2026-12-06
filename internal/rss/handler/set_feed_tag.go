package handler

import (
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
	"strings"
)

// SetFeedTag 保存订阅的三个以内标签；只有编号时清空标签。
func SetFeedTag(c *sdk.CommandContext, tail string) error {
	target, args, err := input(c, tail)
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
