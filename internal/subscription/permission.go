package subscription

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/AlonaBot/AlonaBot/sdk/action"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
)

const telegramChatAdmin = "telegram.chat_admin" // Telegram Adapter 的公开权限名。
const telegram = adapter.Namespace("telegram")

type telegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type memberQuery struct {
	UserID string `json:"user_id"`
}

type telegramMember struct {
	Status string `json:"status"`
}

var (
	getChat       = action.Chat[struct{}, telegramChat](telegram).Name("get_chat")
	getChatMember = action.Chat[memberQuery, telegramMember](telegram).Name("get_chat_member")
)

// Invocation 提供命令、事件和延续共有的权限与目标入口。
type Invocation interface {
	context.Context
	action.Caller
	Session() string
	Instance() string
	Event() *message.Event
	User() string
	IsPrivate() bool
	Has(permission.Permission) bool
	Config() config.Config
}

// ResolveTarget 校验当前会话或显式 Telegram 频道的管理权限。
func ResolveTarget(c Invocation, channel string) (Target, error) {
	if err := allowedUser(c); err != nil {
		return Target{}, err
	}
	target := Target{Instance: c.Instance(), Session: c.Session()}
	if channel == "" {
		if !c.IsPrivate() && !c.Has(permission.ChatAdmin) && !c.Has(permission.PermissionName(telegramChatAdmin)) && !c.Has(permission.Admin) {
			return Target{}, fmt.Errorf("chat administrator permission required")
		}
		return target, nil
	}
	if c.Event().AdapterID != "telegram" {
		return Target{}, fmt.Errorf("explicit channel targets require Telegram")
	}
	sid := message.SID(c.Instance(), message.ChatChannel, channel, "")
	chat, err := getChat.Call(telegram.Client(c).To(sid), struct{}{})
	if err != nil {
		return Target{}, fmt.Errorf("resolve channel: %w", err)
	}
	var chatType message.ChatType
	switch chat.Type {
	case "channel":
		chatType = message.ChatChannel
	case "group", "supergroup":
		chatType = message.ChatGroup
	default:
		return Target{}, fmt.Errorf("unexpected Telegram chat type %q", chat.Type)
	}
	target.Session = message.SID(c.Instance(), chatType, strconv.FormatInt(chat.ID, 10), "")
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
	instance, _, _, thread, err := message.ParseSID(target.Session)
	if err != nil {
		return Target{}, err
	}
	if instance != target.Instance || c.Event().AdapterID != "telegram" || thread != "" {
		return Target{}, fmt.Errorf("target does not match this conversation")
	}
	_, user, err := message.ParseUID(c.User())
	if err != nil {
		return Target{}, err
	}
	member, err := getChatMember.Call(telegram.Client(c).To(target.Session), memberQuery{UserID: user})
	if err != nil {
		return Target{}, fmt.Errorf("check channel administrator: %w", err)
	}
	if member.Status != "creator" && member.Status != "administrator" {
		return Target{}, fmt.Errorf("channel administrator permission required")
	}
	return target, nil
}

// allowedUser 校验当前用户是否在配置的管理名单中，空名单沿用公开访问。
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
