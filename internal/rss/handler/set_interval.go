package handler

import (
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
	"math"
	"strconv"
	"time"
)

// SetInterval 按分钟设置一个或多个订阅的刷新间隔。
func SetInterval(c *sdk.CommandContext, tail string) error {
	target, args, err := input(c, tail)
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
