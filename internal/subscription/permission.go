package subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"slices"
)

const telegramChatAdmin = "telegram.chat_admin" // Telegram Adapter 的公开权限名。

// Invocation 提供命令、事件和延续共有的权限与目标入口。
type Invocation interface {
	context.Context
	Session() string
	Instance() string
	User() string
	IsPrivate() bool
	Has(sdk.Permission) bool
	Config() config.Values
	CallAction(string, string, uint32, any, ...sdk.SendOption) (json.RawMessage, error)
}

// ResolveTarget 校验当前会话或显式 Telegram 频道的管理权限。
func ResolveTarget(c Invocation, channel string) (Target, error) {
	if err := allowedUser(c); err != nil {
		return Target{}, err
	}
	target := Target{Instance: c.Instance(), Session: c.Session()}
	if channel == "" {
		if !c.IsPrivate() && !c.Has(sdk.ChatAdmin) && !c.Has(sdk.PermissionName(telegramChatAdmin)) && !c.Has(sdk.Admin) {
			return Target{}, fmt.Errorf("chat administrator permission required")
		}
		return target, nil
	}
	adapter, _, _, err := message.ParseSID(c.Session())
	if err != nil {
		return Target{}, err
	}
	if adapter != "telegram" {
		return Target{}, fmt.Errorf("explicit channel targets require Telegram")
	}
	raw, err := c.CallAction(message.SID(adapter, channel, ""), "telegram.get_chat", 1, struct{}{}, sdk.Via(c.Instance()))
	if err != nil {
		return Target{}, fmt.Errorf("resolve channel: %w", err)
	}
	var chat struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(raw, &chat); err != nil {
		return Target{}, fmt.Errorf("decode channel: %w", err)
	}
	target.Session = message.SID(adapter, chat.ID, "")
	return AuthorizeTarget(c, target)
}

// AuthorizeTarget 检查按钮目标的实例、会话、话题和频道权限。
func AuthorizeTarget(c Invocation, target Target) (Target, error) {
	if err := allowedUser(c); err != nil {
		return Target{}, err
	}
	if target.Instance != c.Instance() {
		return Target{}, fmt.Errorf("target belongs to another instance")
	}
	if target.Session == c.Session() {
		return ResolveTarget(c, "")
	}
	adapter, _, thread, err := message.ParseSID(target.Session)
	if err != nil {
		return Target{}, err
	}
	if adapter != "telegram" || thread != "" {
		return Target{}, fmt.Errorf("target does not match this conversation")
	}
	current, _, _, err := message.ParseSID(c.Session())
	if err != nil || current != adapter {
		return Target{}, fmt.Errorf("target platform does not match")
	}
	_, user, err := message.ParseUID(c.User())
	if err != nil {
		return Target{}, err
	}
	raw, err := c.CallAction(target.Session, "telegram.get_chat_member", 1, map[string]string{"user_id": user}, sdk.Via(target.Instance))
	if err != nil {
		return Target{}, fmt.Errorf("check channel administrator: %w", err)
	}
	var member struct {
		Status string `json:"status"`
	}
	if err = json.Unmarshal(raw, &member); err != nil {
		return Target{}, fmt.Errorf("decode chat member: %w", err)
	}
	if member.Status != "creator" && member.Status != "administrator" {
		return Target{}, fmt.Errorf("channel administrator permission required")
	}
	return target, nil
}

func allowedUser(c Invocation) error {
	_, user, err := message.ParseUID(c.User())
	if err != nil {
		return err
	}
	allowed := c.Config().Strings("allowed_users")
	if len(allowed) > 0 && !slices.Contains(allowed, c.User()) && !slices.Contains(allowed, user) {
		return fmt.Errorf("user is not allowed to manage RSS")
	}
	return nil
}
