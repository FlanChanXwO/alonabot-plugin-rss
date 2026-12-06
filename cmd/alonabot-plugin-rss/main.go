// alonabot-plugin-rss 命令运行 RSS 插件。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss"
)

func main() {
	if err := sdk.Run(plugin.New()); err != nil {
		slog.Error("RSS plugin stopped", "error", err)
		os.Exit(1)
	}
}
