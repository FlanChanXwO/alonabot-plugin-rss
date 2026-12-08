package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// SetTag 展示带订阅编号和频道目标的标签修改命令。
func SetTag(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	target := ""
	// 频道管理时保留目标会话，供用户在命令后指定频道 ID。
	if value.Target.Session != c.Session() {
		_, _, chat, _, e := message.ParseSID(value.Target.Session)
		if e != nil {
			return failure(c, e)
		}
		target = " " + chat
	}
	return c.Reply(c.T("tag_hint", "id", row.ID, "target", target))
}
