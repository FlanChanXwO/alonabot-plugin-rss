package handler

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Check 展示源抓取与当前投递错误。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：可附目标频道；默认检查当前会话。
//
// 返回：回复发送失败时返回错误。
func Check(c *sdk.CommandContext, in commandInput) error {
	target, _, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	if len(rows) == 0 {
		return c.Reply(c.T("empty"))
	}
	var output strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&output, "[%d] %s\n%s: %s\n", row.ID, row.Source.Title, c.T("last_fetch"), row.Source.FetchedAt.Format("2006-01-02 15:04:05 MST"))
		if row.Source.LastError != "" {
			fmt.Fprintf(&output, "%s\n", row.Source.LastError)
		}
		delivery, exists, e := subscription.DeliveryState(c, row.ID)
		if e != nil {
			return failed(c, e)
		}
		if exists && delivery.LastError != "" {
			fmt.Fprintf(&output, "%s\n", delivery.LastError)
		}
		if exists && delivery.Unknown {
			output.WriteString(c.T("delivery_unknown"))
			output.WriteByte('\n')
		}
	}
	return c.Reply(output.String())
}
