// alonabot-plugin-rss 命令运行 RSS 插件。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/embedded"
	"github.com/FlanChanXwO/alonabot-plugin-rss"
)

func main() {
	if err := embedded.New().Plugin(plugin.New()).Console().Run(); err != nil {
		slog.Error("RSS plugin stopped", "error", err)
		os.Exit(1)
	}
}
