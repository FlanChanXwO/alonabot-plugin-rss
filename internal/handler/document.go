package handler

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/event"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// RegisterDocuments 注册私聊、群组及频道的 OPML 附件入口；保留 rss.opml 路由 ID。
func RegisterDocuments(p *sdk.Plugin) {
	p.OnMessage().ID("rss.opml").Filter(event.MessageFilter{ChatTypes: []message.ChatType{message.ChatPrivate, message.ChatGroup, message.ChatChannel}}).Rule(IsOPML).Handle(Document)
}

// IsOPML 仅匹配尚未被命令消费的 OPML 文件消息。
func IsOPML(c *sdk.RuleContext) (bool, error) {
	if c.CommandConsumed() {
		return false, nil
	}
	for _, segment := range c.Event().Payload.(*message.CreatedPayload).Chain {
		if file, ok := segment.(message.FileSegment); ok && strings.HasSuffix(strings.ToLower(file.Filename), ".opml") {
			return true, nil
		}
	}
	return false, nil
}

// Document 将文件处理放入框架延续，避免普通消息处理期限限制批量导入。
func Document(c *sdk.MessageContext) error { return c.Continue(ImportDocument) }

// ImportDocument 导入文件中的订阅，并逐项报告结果。
func ImportDocument(c *sdk.ContinuationContext) error {
	target, _, err := input(c, c.Text())
	if err != nil {
		return failed(c, err)
	}
	for _, segment := range c.Event().Payload.(*message.CreatedPayload).Chain {
		file, ok := segment.(message.FileSegment)
		if !ok || !strings.HasSuffix(strings.ToLower(file.Filename), ".opml") {
			continue
		}
		reader, e := media.Open(c, file.Source)
		if e != nil {
			return failed(c, e)
		}
		outlines, parseErr := subscription.ReadOPML(reader)
		closeErr := reader.Close()
		if parseErr != nil {
			return failed(c, parseErr)
		}
		if closeErr != nil {
			return failed(c, closeErr)
		}
		settings := subscription.Configure(c.Config())
		success := 0
		var failures []string
		for _, outline := range outlines {
			if c.Err() != nil {
				return c.Err()
			}
			_, _, e = subscription.Subscribe(c, target, outline.URL, settings)
			if e != nil {
				failures = append(failures, outline.URL+": "+subscriptionError(c, e))
			} else {
				success++
			}
		}
		summary := c.T("import_result", "success", success, "failed", len(failures))
		if len(failures) > 0 {
			summary += "\n" + strings.Join(failures, "\n")
		}
		return c.Reply(summary)
	}
	return failed(c, fmt.Errorf("OPML attachment is missing"))
}
