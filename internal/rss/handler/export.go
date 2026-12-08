package handler

import (
	"bytes"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Export 上传当前目标的 OPML 文件并回复。
func Export(c *sdk.CommandContext, tail string) error {
	target, _, err := input(c, tail)
	if err != nil {
		return failed(c, err)
	}
	rows, err := subscription.List(c, target)
	if err != nil {
		return failed(c, err)
	}
	var content bytes.Buffer
	if err = subscription.WriteOPML(&content, rows); err != nil {
		return failed(c, err)
	}
	ref, err := media.Upload(c, &content, "application/xml")
	if err != nil {
		return failed(c, err)
	}
	_, err = c.Send(message.File(ref.Source(), "subscriptions.opml"), send.Options{ReplyConfig: true})
	return err
}
