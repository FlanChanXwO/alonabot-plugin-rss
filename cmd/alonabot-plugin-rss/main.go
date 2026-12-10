// alonabot-plugin-rss 命令运行 RSS 插件。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/embedded"
	"github.com/FlanChanXwO/alonabot-plugin-rss"
)

// main 装配 RSS 插件并启动交互运行，失败时记录原因并退出。
func main() {
	if err := embedded.New().Plugin(plugin.New()).Console().Run(); err != nil {
		slog.Error("RSS plugin stopped", "error", err)
		os.Exit(1)
	}
}
