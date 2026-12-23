package button

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// ListMode 保留翻页和返回时的命令入口，旧按钮默认返回详细列表。
type ListMode int

const (
	ListFeeds ListMode = iota
	ChooseFeed
	ChooseRemoval
)
const pageSize = 8

var pageAction = sdkbutton.Button[Value]("rss.page")

// feedList 生成当前页，订阅被删除后回到仍然存在的最后一页。
func feedList(c translator, rows []subscription.Listing, value Value) view {
	value.Page = min(value.Page, (len(rows)-1)/pageSize)
	start := value.Page * pageSize
	end := min(start+pageSize, len(rows))
	var v view
	action := SelectAction
	switch value.Mode {
	case ChooseFeed:
		v.text = message.Text(c.T("select_feed"))
	case ChooseRemoval:
		v.text = message.Text(c.T("select_remove"))
		action = RemoveAction
	}
	var keys [][]message.Button
	for _, row := range rows[start:end] {
		symbol, state := "▶️", "active"
		if row.Paused {
			symbol, state = "⏸️", "paused"
		}
		if value.Mode == ListFeeds {
			prefix := fmt.Sprintf("[%d] ", row.ID)
			if v.text.Text != "" {
				prefix = "\n\n" + prefix
			}
			detail := fmt.Sprintf("\n%s · %s", c.T(state), c.T("minutes", "n", row.IntervalMinutes))
			if row.Tags != "" {
				detail += " " + row.Tags
			}
			v.title(prefix, row.Source, detail)
		}
		value.ID = row.ID
		keys = append(keys, []message.Button{action.Button(fmt.Sprintf("%s [%d] %s", symbol, row.ID, row.Source.Title), value)})
	}
	var nav []message.Button
	value.ID = 0
	if start > 0 {
		prev := value
		prev.Page--
		nav = append(nav, pageAction.Button(c.T("previous"), prev))
	}
	if end < len(rows) {
		value.Page++
		nav = append(nav, pageAction.Button(c.T("next"), value))
	}
	if len(nav) > 0 {
		keys = append(keys, nav)
	}
	v.keys = message.Buttons(keys...)
	return v
}

// SendList 在无按钮平台一次列出全部订阅，保留源地址。
func SendList(c *sdk.CommandContext, target subscription.Target, mode ListMode) error {
	rows, err := subscription.List(c, target)
	if err != nil {
		return failure(c, err)
	}
	if len(rows) == 0 {
		return c.Reply(c.T("empty"))
	}
	value := Value{Target: target, Mode: mode}
	err = feedList(c, rows, value).send(c)
	if mode == ListFeeds && errcode.Of(err) == errcode.Unsupported {
		var pages []string
		for start := 0; start < len(rows); start += pageSize {
			value.Page = start / pageSize
			pages = append(pages, feedList(c, rows, value).plain)
		}
		return c.Reply(strings.Join(pages, "\n\n"))
	}
	return err
}

// showPage 翻页前重新鉴权并读取当前订阅。
func showPage(c *sdk.ButtonContext, value Value) error {
	target, err := subscription.AuthorizeTarget(c, value.Target)
	if err != nil {
		return failure(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failure(c, err)
	}
	if len(rows) == 0 {
		_, err = c.Edit(c.Event().Ref(), message.Text(c.T("empty")))
		return err
	}
	return feedList(c, rows, value).edit(c, c.Event().Ref())
}
