// Package handler 逐命令处理 RSS 参数、权限和回复；共享业务由 subscription 执行。
package handler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// replyContext 提供命令和 OPML 文件处理共用的目标鉴权、翻译与回复能力。
type replyContext interface {
	subscription.Invocation
	Config() config.Config
	T(string, ...any) string
	Reply(string, ...message.Segment) error
}

// input 从 tail 中分离位置不限的频道标识，并用 c 检查该用户对目标的管理权限。
// 返回已授权目标和保留原顺序的业务参数；频道重复或无法授权时返回错误。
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

// failed 将 err 转为本地化的错误回复；返回回复的发送结果，而不是重复上报业务错误。
func failed(c replyContext, err error) error { return c.Reply(c.T("error", "error", err.Error())) }

// buttons 将 err 中的平台不支持按钮转为可用命令的文字提示，其他结果原样返回。
func buttons(c replyContext, err error) error {
	if errcode.Of(err) == errcode.Unsupported {
		return c.Reply(c.T("buttons_unsupported"))
	}
	return err
}

// subscriptionID 将十进制文本转换为订阅编号；空值、零、负数或超出 uint64 范围均返回错误。
func subscriptionID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid subscription ID %q", raw)
	}
	return uint(id), nil
}

// listText 按 rows 的顺序格式化订阅；空列表使用 c 当前语言的提示。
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
