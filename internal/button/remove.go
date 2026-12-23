package button

import (
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

var confirmRemoveAction = sdkbutton.Button[Value]("rss.confirm_remove")

// confirmRemove 让旧退订按钮也先经过确认，取消时回到发起操作的页面。
func confirmRemove(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	back := SelectAction
	if value.Mode == ChooseRemoval {
		back = pageAction
	}
	_, err = c.Edit(c.Event().Ref(), message.Chain{message.Text(c.T("confirm_remove", "id", row.ID, "title", row.Source.Title)), message.Buttons([]message.Button{confirmRemoveAction.Button(c.T("confirm"), value), back.Button(c.T("cancel"), value)})})
	return err
}

// Remove 删除已授权的订阅。
func Remove(c *sdk.ButtonContext, value Value) error {
	if _, err := authorize(c, value); err != nil {
		return failure(c, err)
	}
	if err := subscription.Remove(c, value.Target, strconv.FormatUint(uint64(value.ID), 10)); err != nil {
		return failure(c, err)
	}
	_, err := c.Edit(c.Event().Ref(), message.Text(c.T("removed")))
	return err
}

// Clear 删除目标范围的全部订阅。
func Clear(c *sdk.ButtonContext, value Value) error {
	target, err := subscription.AuthorizeTarget(c, value.Target)
	if err != nil {
		return failure(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failure(c, err)
	}
	for _, row := range rows {
		if err = subscription.Remove(c, target, strconv.FormatUint(uint64(row.ID), 10)); err != nil {
			return failure(c, err)
		}
	}
	_, err = c.Edit(c.Event().Ref(), message.Text(c.T("removed")))
	return err
}

// Cancel 关闭已授权的清空确认。
func Cancel(c *sdk.ButtonContext, value Value) error {
	if _, err := subscription.AuthorizeTarget(c, value.Target); err != nil {
		return failure(c, err)
	}
	_, err := c.Edit(c.Event().Ref(), message.Text(c.T("cancelled")))
	return err
}
