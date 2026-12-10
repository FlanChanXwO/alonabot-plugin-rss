// Package handler 逐命令处理 RSS 参数、权限和回复；共享业务由 subscription 执行。
package handler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

type replyContext interface {
	subscription.Invocation
	Config() config.Values
	T(string, ...any) string
	Reply(string, ...message.Segment) error
}

func input(c replyContext, tail string) (subscription.Target, []string, error) {
	fields := strings.Fields(tail)
	args := make([]string, 0, len(fields))
	channel := ""
	for _, field := range fields {
		if strings.HasPrefix(field, "@") || strings.HasPrefix(field, "-100") {
			if channel != "" {
				return subscription.Target{}, nil, fmt.Errorf("only one explicit channel is allowed")
			}
			channel = field
		} else {
			args = append(args, field)
		}
	}
	target, err := subscription.ResolveTarget(c, channel)
	return target, args, err
}
func failed(c replyContext, err error) error { return c.Reply(c.T("error", "error", err.Error())) }
func subscriptionID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid subscription ID %q", raw)
	}
	return uint(id), nil
}
func listText(c replyContext, rows []subscription.Listing) string {
	if len(rows) == 0 {
		return c.T("empty")
	}
	var text strings.Builder
	for _, row := range rows {
		state := c.T("active")
		if row.Paused {
			state = c.T("paused")
		}
		fmt.Fprintf(&text, "[%d] %s\n%s\n%s · %d min %s\n\n", row.ID, row.Source.Title, row.Source.URL, state, row.IntervalMinutes, row.Tags)
	}
	return strings.TrimSpace(text.String())
}
