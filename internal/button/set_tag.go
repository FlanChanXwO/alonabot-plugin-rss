package button

import (
	"strings"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

var clearTagAction = sdkbutton.Button[Value]("rss.clear_tag")
var cancelTagAction = sdkbutton.Button[Value]("rss.cancel_tag")

// tagPrompts 按原消息保存退出信号。Core 的 Wait 只消费消息，收不到取消按钮。
type tagPrompts struct{ pending sync.Map }

// setTag 在独立延续中等待同一话题、同一用户的下一条消息。
func (p *tagPrompts) setTag(c *sdk.ButtonContext, value Value) error {
	if _, err := authorize(c, value); err != nil {
		return failure(c, err)
	}
	ref := c.Event().Ref()
	return c.Continue(func(c *sdk.ContinuationContext) error {
		stop := make(chan struct{})
		if _, loaded := p.pending.LoadOrStore(ref, stop); loaded {
			return c.Reply(c.T("tag_waiting"))
		}
		defer p.pending.CompareAndDelete(ref, stop)
		_, err := c.Edit(ref, message.Chain{message.Text(c.T("tag_hint", "id", value.ID)), message.Buttons([]message.Button{clearTagAction.Button(c.T("clear_tags"), value), cancelTagAction.Button(c.T("cancel"), value)})})
		if err != nil {
			return err
		}
		// 返回延续后 Core 撤销等待，缓冲允许 Wait 在取消后完成。
		type answer struct {
			next *sdk.ContinuationContext
			err  error
		}
		done := make(chan answer, 1)
		go func() { next, err := c.Wait(60 * time.Second); done <- answer{next, err} }()
		var a answer
		select {
		case <-stop:
			return nil
		case a = <-done:
		}
		if !p.pending.CompareAndDelete(ref, stop) {
			return nil
		}
		if a.err != nil && errcode.Of(a.err) != errcode.DeadlineExceeded {
			return failure(c, a.err)
		}
		var caller panelContext = c
		var text string
		if a.err == nil {
			caller = a.next
			text = strings.TrimSpace(a.next.Text())
		}
		row, err := authorize(caller, value)
		if err != nil {
			return failure(caller, err)
		}
		switch {
		case strings.HasPrefix(text, "/"):
			err = caller.Reply(c.T("tag_command"))
		case text != "":
			if e := subscription.SetTags(caller, value.Target, row.ID, strings.Fields(text)); e != nil {
				err = failure(caller, e)
			} else {
				row, err = authorize(caller, value)
			}
		}
		if err != nil {
			return err
		}
		return editSettings(caller, ref, row, value)
	})
}

// end 释放原面板上的等待，再显示最新设置。
func (p *tagPrompts) end(c *sdk.ButtonContext, value Value, clear bool) error {
	if _, err := authorize(c, value); err != nil {
		return failure(c, err)
	}
	if stop, ok := p.pending.LoadAndDelete(c.Event().Ref()); ok {
		close(stop.(chan struct{}))
	}
	if clear {
		if err := subscription.SetTags(c, value.Target, value.ID, nil); err != nil {
			return failure(c, err)
		}
	}
	return SelectFeed(c, value)
}

// cancel 保留已有标签。
func (p *tagPrompts) cancel(c *sdk.ButtonContext, value Value) error { return p.end(c, value, false) }

// clear 清除当前订阅的标签。
func (p *tagPrompts) clear(c *sdk.ButtonContext, value Value) error { return p.end(c, value, true) }
