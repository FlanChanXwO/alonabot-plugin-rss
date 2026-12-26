package handler

import "github.com/AlonaBot/AlonaBot/sdk"

// commandInput 描述 RSS 命令共用的可选原文参数。频道标识可出现在任意位置，
// 因此保留整段文本，由 input 在业务参数之外识别目标，不让 SDK 提前分词。
type commandInput struct {
	Tail string `arg:"tail,raw" default:""`
}

// commandRoute 声明普通聊天命令；menu 与 description 独立，非菜单命令也可带说明。
type commandRoute struct {
	value       string
	description string
	menu        bool
	handle      func(*sdk.CommandContext, commandInput) error
}

// Register 按菜单和命令的声明顺序注册聊天路由。
func Register(p *sdk.Plugin, version string) {
	routes := []commandRoute{
		{
			value:  "start",
			handle: Start,
		},
		{
			value:       "rsshelp",
			description: "Show RSS commands",
			menu:        true,
			handle:      Help,
		},
		{
			value:  "version",
			handle: func(c *sdk.CommandContext, in commandInput) error { return Version(c, in, version) },
		},
		{
			value:  "ping",
			handle: Ping,
		},
		{
			value:       "sub",
			description: "Subscribe to an RSS feed",
			menu:        true,
			handle:      Subscribe,
		},
		{
			value:       "unsub",
			description: "Unsubscribe from an RSS feed",
			menu:        true,
			handle:      Unsubscribe,
		},
		{
			value:       "list",
			description: "List subscriptions",
			menu:        true,
			handle:      List,
		},
		{
			value:       "set",
			description: "Configure a subscription",
			menu:        true,
			handle:      Settings,
		},
		{
			value:       "check",
			description: "Inspect feed and delivery status",
			menu:        true,
			handle:      Check,
		},
		{
			value:       "setfeedtag",
			description: "Set subscription tags",
			handle:      SetFeedTag,
		},
		{
			value:       "setinterval",
			description: "Set refresh interval in minutes",
			handle:      SetInterval,
		},
		{
			value:       "activeall",
			description: "Resume all subscriptions",
			menu:        true,
			handle:      ActivateAll,
		},
		{
			value:       "pauseall",
			description: "Pause all subscriptions",
			menu:        true,
			handle:      PauseAll,
		},
		{
			value:       "unsuball",
			description: "Unsubscribe from all feeds",
			menu:        true,
			handle:      UnsubscribeAll,
		},
		{
			value:       "import",
			description: "Import an OPML file",
			menu:        true,
			handle:      Import,
		},
		{
			value:       "export",
			description: "Export subscriptions as OPML",
			menu:        true,
			handle:      Export,
		},
	}

	for _, route := range routes {
		cmd := p.Command(route.value)
		if route.menu {
			cmd.Menu()
		}
		if route.description != "" {
			cmd.Description(route.description)
		}
		cmd.Handle(route.handle)
	}
}
