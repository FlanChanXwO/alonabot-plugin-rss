package handler

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// SetInterval 按分钟设置一个或多个订阅的刷新间隔。
//
// 参数：
//   - c：当前会话的权限与回复上下文。
//   - in：分钟数及至少一个订阅编号。
//
// 返回：回复发送失败时返回错误。
func SetInterval(c *sdk.CommandContext, in commandInput) error {
	target, args, err := input(c, in.Tail)
	if err != nil {
		return failed(c, err)
	}
	if len(args) < 2 {
		return c.Reply(c.T("usage_interval"))
	}
	minutes, err := strconv.Atoi(args[0])
	if err != nil || minutes < 1 || int64(minutes) > math.MaxInt64/int64(time.Minute) {
		return failed(c, fmt.Errorf("interval must be a positive number of minutes"))
	}
	var ids []uint
	for _, raw := range args[1:] {
		id, e := subscriptionID(raw)
		if e != nil {
			return failed(c, e)
		}
		if _, e = subscription.Select(c, target, raw); e != nil {
			return failed(c, e)
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		if err = subscription.SetInterval(c, target, id, minutes); err != nil {
			return failed(c, err)
		}
	}
	return c.Reply(c.T("updated"))
}
