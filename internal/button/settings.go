// Package button 处理 RSS 设置与退订的类型化按钮回调，每次点击重新校验目标权限。
package button

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Value 携带回调操作的目标和订阅编号。
type Value struct {
	Target  subscription.Target
	ID      uint
	Page    int      `json:",omitempty"`
	Mode    ListMode `json:",omitempty"`
	Minutes int      `json:",omitempty"`
	Publish *bool    `json:",omitempty"`
}

// SelectAction 打开某一订阅的设置。
var SelectAction = sdkbutton.New[Value]("rss.select")

// PauseAction 切换订阅暂停状态。
var PauseAction = sdkbutton.New[Value]("rss.pause")

// TelegraphAction 切换阅读页开关。
var TelegraphAction = sdkbutton.New[Value]("rss.telegraph")

// TagAction 等待用户输入标签。
var TagAction = sdkbutton.New[Value]("rss.tag")

// RemoveAction 请求退订确认。
var RemoveAction = sdkbutton.New[Value]("rss.remove")

// ClearAction 确认清空目标的订阅。
var ClearAction = sdkbutton.New[Value]("rss.clear")

// CancelAction 取消清空操作。
var CancelAction = sdkbutton.New[Value]("rss.cancel")

type translator interface{ T(string, ...any) string }

type panelContext interface {
	subscription.Invocation
	translator
	Reply(string, ...message.Segment) error
	Send(message.Content, ...send.Options) (*message.SendResult, error)
	Edit(string, message.Content) (*message.SendResult, error)
}

// view 保留链接的纯文本写法，供拒绝富文本的平台显示源地址。
type view struct {
	text  message.TextSegment
	plain string
	keys  message.Segment
}

// title 按 SDK 的 UTF-16 偏移给标题添加链接。
func (v *view) title(prefix string, src subscription.Source, suffix string) {
	v.text.Text += prefix
	// Telegram 拒绝单标签内网主机的标题链接，保留标题和操作按钮。
	u, err := url.Parse(src.URL)
	if src.Title != "" && (err != nil || !strings.Contains(u.Hostname(), ".")) {
		v.text.Text += src.Title + suffix
		v.plain += prefix + src.Title + suffix
		return
	}
	if src.Title != "" {
		v.text.Entities = append(v.text.Entities, message.TextEntity{Type: message.EntityTextLink, URL: src.URL, OffsetUTF16: uint32(len(utf16.Encode([]rune(v.text.Text)))), LengthUTF16: uint32(len(utf16.Encode([]rune(src.Title))))})
		v.text.Text += src.Title
	} else {
		v.text.Text += src.URL
	}
	v.text.Text += suffix
	v.plain += prefix + src.Title + "\n" + src.URL + suffix
}

// display 只在平台明确拒绝富文本时保留按钮改用明文。
func (v view) display(write func(message.Chain) (*message.SendResult, error)) error {
	result, err := write(message.Chain{v.text, v.keys})
	if len(v.text.Entities) > 0 && errcode.Of(err) == errcode.Unsupported && (result == nil || result.Status == message.SendRejected) {
		_, err = write(message.Chain{message.Text(v.plain), v.keys})
	}
	return err
}

// send 沿用当前会话的回复配置。
func (v view) send(c panelContext) error {
	return v.display(func(chain message.Chain) (*message.SendResult, error) {
		return c.Send(chain, send.Options{ReplyConfig: true})
	})
}

// edit 使用原按钮消息引用，标签回复来自另一条消息。
func (v view) edit(c panelContext, ref string) error {
	return v.display(func(chain message.Chain) (*message.SendResult, error) { return c.Edit(ref, chain) })
}

// settingsContent 将最近抓取和未完成投递的错误一起展示。
func settingsContent(c panelContext, row subscription.Listing, value Value) (view, error) {
	state, pause := "active", "pause"
	if row.Paused {
		state, pause = "paused", "resume"
	}
	telegraph, toggle := "off", "enable_telegraph"
	if row.TelegraphPending {
		telegraph = "telegraph_pending"
	} else if row.Telegraph {
		telegraph, toggle = "on", "disable_telegraph"
	}
	last := row.Source.LastError
	delivery, exists, err := subscription.DeliveryState(c, row.ID)
	if err != nil {
		return view{}, err
	}
	if exists && delivery.LastError != "" {
		last = strings.TrimSpace(last + "\n" + delivery.LastError)
	}
	if last == "" {
		last = "—"
	}
	tags := row.Tags
	if tags == "" {
		tags = "—"
	}
	var v view
	v.title(fmt.Sprintf("[%d] ", row.ID), row.Source, "\n"+c.T("panel", "state", c.T(state), "minutes", row.IntervalMinutes, "telegraph", c.T(telegraph), "tags", tags, "fetch", row.Source.FetchedAt.Format("2006-01-02 15:04:05 MST"), "error", last))
	publication := value
	publication.Publish = new(!row.PublishesTelegraph())
	v.keys = message.Buttons(
		[]message.Button{PauseAction.Button(c.T(pause), value), TelegraphAction.Button(c.T(toggle), publication)},
		[]message.Button{intervalAction.Button(c.T("interval"), value), TagAction.Button(c.T("set_tags"), value)},
		[]message.Button{RemoveAction.Button(c.T("unsubscribe"), value), pageAction.Button(c.T("back_list"), value)})
	return v, nil
}

// SendSettings 从命令或推送另发面板。
func SendSettings(c panelContext, row subscription.Listing) error {
	v, err := settingsContent(c, row, Value{Target: subscription.Target{Instance: row.Instance, Session: row.Session}, ID: row.ID})
	if err != nil {
		return failure(c, err)
	}
	return v.send(c)
}

// SendSubscribed 在订阅成功后提供当前目标的管理入口。
func SendSubscribed(c *sdk.CommandContext, target subscription.Target, row subscription.Listing) error {
	value := Value{Target: target, ID: row.ID}
	var v view
	v.title(c.T("subscribed", "id", row.ID)+" ", row.Source, "")
	v.keys = message.Buttons([]message.Button{SelectAction.Button(c.T("settings"), value), RemoveAction.Button(c.T("unsubscribe"), value)})
	err := v.send(c)
	if errcode.Of(err) == errcode.Unsupported {
		return c.Reply(v.plain)
	}
	return err
}

// ClearButton 构造带目标范围的确认和取消按钮。
func ClearButton(confirm, cancel string, target subscription.Target) message.Segment {
	value := Value{Target: target}
	return message.Buttons([]message.Button{ClearAction.Button(confirm, value), CancelAction.Button(cancel, value)})
}

// authorize 重新校验点击者对目标的权限，再读取该目标中的订阅。
func authorize(c panelContext, value Value) (subscription.Listing, error) {
	target, err := subscription.AuthorizeTarget(c, value.Target)
	if err != nil {
		return subscription.Listing{}, err
	}
	return subscription.Select(c, target, strconv.FormatUint(uint64(value.ID), 10))
}

// failure 将操作错误按当前会话语言回复。
func failure(c panelContext, err error) error {
	return c.Reply(c.T("error", "error", err.Error()))
}

// editSettings 将最新状态写回原面板。
func editSettings(c panelContext, ref string, row subscription.Listing, value Value) error {
	v, err := settingsContent(c, row, value)
	if err != nil {
		return failure(c, err)
	}
	return v.edit(c, ref)
}
