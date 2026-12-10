// Package button 处理 RSS 设置与退订的类型化按钮回调，每次点击重新校验目标权限。
package button

import (
	"fmt"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Value 携带回调操作的目标和订阅编号。
type Value struct {
	Target subscription.Target
	ID     uint
}

// SelectAction 打开某一订阅的设置。
var SelectAction = sdkbutton.Button[Value]("rss.select")

// PauseAction 切换订阅暂停状态。
var PauseAction = sdkbutton.Button[Value]("rss.pause")

// TelegraphAction 切换阅读页开关。
var TelegraphAction = sdkbutton.Button[Value]("rss.telegraph")

// TagAction 展示标签修改命令。
var TagAction = sdkbutton.Button[Value]("rss.tag")

// RemoveAction 删除选中的订阅。
var RemoveAction = sdkbutton.Button[Value]("rss.remove")

// ClearAction 确认清空目标的订阅。
var ClearAction = sdkbutton.Button[Value]("rss.clear")

// CancelAction 取消清空操作。
var CancelAction = sdkbutton.Button[Value]("rss.cancel")

type translator interface{ T(string, ...any) string }

// settingsContent 按订阅当前状态构造设置正文和带目标范围的操作按钮。
func settingsContent(c translator, row subscription.Listing) message.Chain {
	value := Value{Target: subscription.Target{Instance: row.Instance, Session: row.Session}, ID: row.ID}
	state := c.T("active")
	if row.Paused {
		state = c.T("paused")
	}
	title := fmt.Sprintf("[%d] %s\n%s\n%s · %d min\n%s", row.ID, row.Source.Title, row.Source.URL, state, row.IntervalMinutes, row.Tags)
	return message.Chain{message.Text(title), message.Buttons(
		[]message.Button{PauseAction.Button(c.T("toggle_pause"), value), TelegraphAction.Button(c.T("toggle_telegraph"), value)},
		[]message.Button{TagAction.Button(c.T("set_tags"), value)},
	)}
}

// Selection 构造每项订阅的设置或退订按钮。
func Selection(target subscription.Target, rows []subscription.Listing, remove bool) message.Segment {
	buttons := make([][]message.Button, 0, len(rows))
	for _, row := range rows {
		action := SelectAction
		if remove {
			action = RemoveAction
		}
		buttons = append(buttons, []message.Button{action.Button(fmt.Sprintf("[%d] %s", row.ID, row.Source.Title), Value{Target: target, ID: row.ID})})
	}
	return message.Buttons(buttons...)
}

// SendSettings 发送订阅设置与操作按钮。
func SendSettings(c *sdk.CommandContext, row subscription.Listing) error {
	_, err := c.Send(settingsContent(c, row), send.Options{ReplyConfig: true})
	return err
}

// ClearButton 构造带目标范围的确认和取消按钮。
func ClearButton(confirm, cancel string, target subscription.Target) message.Segment {
	value := Value{Target: target}
	return message.Buttons([]message.Button{ClearAction.Button(confirm, value), CancelAction.Button(cancel, value)})
}

// authorize 重新校验点击者对目标的权限，再读取该目标中的订阅。
func authorize(c *sdk.ButtonContext, value Value) (subscription.Listing, error) {
	target, err := subscription.AuthorizeTarget(c, value.Target)
	if err != nil {
		return subscription.Listing{}, err
	}
	return subscription.Select(c, target, strconv.FormatUint(uint64(value.ID), 10))
}

// failure 将操作错误按当前会话语言回复。
func failure(c *sdk.ButtonContext, err error) error {
	return c.Reply(c.T("error", "error", err.Error()))
}

// editSettings 使用订阅最新状态编辑触发点击的设置消息。
func editSettings(c *sdk.ButtonContext, row subscription.Listing) error {
	_, err := c.Edit(c.Event().Ref(), settingsContent(c, row))
	return err
}
