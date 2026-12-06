// Package rss 注册 RSS 命令、设置按钮、文件接收和定时任务。
package rss

import (
	"context"
	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/button"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/handler"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/rss/task"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
	"time"
)

// Register 注册 RSS 命令、设置回调、OPML 接收和刷新投递任务。
func Register(p *sdk.Plugin) {
	gormdb.Migrate(p, subscription.Migrate)
	// 配置在准备完成后读取；闭包只绑定当前插件的配置快照。
	p.OnReady(func(context.Context) error { return subscription.Configure(p.Config()).Validate() })
	p.Command("start").RawTail().Optional("tail", "").Handle(handler.Start)
	p.Command("help").RawTail().Optional("tail", "").Menu().Description("Show RSS commands").Handle(handler.Help)
	p.Command("version").RawTail().Optional("tail", "").Handle(handler.Version)
	p.Command("ping").RawTail().Optional("tail", "").Handle(handler.Ping)
	p.Command("sub").RawTail().Optional("tail", "").Menu().Description("Subscribe to an RSS feed").Handle(handler.Subscribe)
	p.Command("unsub").RawTail().Optional("tail", "").Menu().Description("Unsubscribe from an RSS feed").Handle(handler.Unsubscribe)
	p.Command("list").RawTail().Optional("tail", "").Menu().Description("List subscriptions").Handle(handler.List)
	p.Command("set").RawTail().Optional("tail", "").Menu().Description("Configure a subscription").Handle(handler.Settings)
	p.Command("check").RawTail().Optional("tail", "").Menu().Description("Inspect feed and delivery status").Handle(handler.Check)
	p.Command("setfeedtag").RawTail().Optional("tail", "").Description("Set subscription tags").Handle(handler.SetFeedTag)
	p.Command("setinterval").RawTail().Optional("tail", "").Description("Set refresh interval in minutes").Handle(handler.SetInterval)
	p.Command("activeall").RawTail().Optional("tail", "").Menu().Description("Resume all subscriptions").Handle(handler.ActivateAll)
	p.Command("pauseall").RawTail().Optional("tail", "").Menu().Description("Pause all subscriptions").Handle(handler.PauseAll)
	p.Command("unsuball").RawTail().Optional("tail", "").Menu().Description("Unsubscribe from all feeds").Handle(handler.UnsubscribeAll)
	p.Command("import").RawTail().Optional("tail", "").Menu().Description("Import an OPML file").Handle(handler.Import)
	p.Command("export").RawTail().Optional("tail", "").Menu().Description("Export subscriptions as OPML").Handle(handler.Export)
	sdkbutton.On(p, button.SelectAction).Handle(button.SelectFeed)
	sdkbutton.On(p, button.PauseAction).Handle(button.TogglePause)
	sdkbutton.On(p, button.TelegraphAction).Handle(button.ToggleTelegraph)
	sdkbutton.On(p, button.TagAction).Handle(button.SetTag)
	sdkbutton.On(p, button.RemoveAction).Handle(button.Remove)
	sdkbutton.On(p, button.ClearAction).Handle(button.Clear)
	sdkbutton.On(p, button.CancelAction).Handle(button.Cancel)
	p.On(sdk.MessageCreated).ID("rss.opml").Filter(sdk.MessageFilter{ChatTypes: []message.ChatType{message.ChatPrivate, message.ChatGroup, message.ChatChannel}}).Rule(handler.IsOPML).Handle(handler.Document)
	poller := &task.Poller{}
	dispatcher := &task.Dispatcher{}
	p.Every("rss.refresh", time.Minute).Handle(poller.Refresh)
	p.Every("rss.deliver", subscription.SendInterval).Handle(dispatcher.Deliver)
}
