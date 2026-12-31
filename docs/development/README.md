# 开发 RSS 插件

使用 asdf 管理的 Go 1.27.5 或兼容版本。入口与依赖边见 [ARCHITECTURE.md](../../ARCHITECTURE.md)。工程身份已完成模板重命名。

## 克隆与共享技能

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
```

已有检出执行 `git submodule update --init --recursive`。共享技能来自 `.shared/plugin-template` Git 子模块，`.agents/skills` 通过相对软链接指向其中的技能目录。RSS 仓库记录模板提交版本，技能在个人模板仓库统一维护。

更新共享技能时执行 `git submodule update --remote .shared/plugin-template`，审阅变化后提交子模块引用。CI 在检出时初始化子模块。本机 Git 需支持软链接；Windows 检出时应启用符号链接支持。

## 直接运行或嵌入宿主

在仓库根目录执行 `alonabot build ./cmd/alonabot-plugin-rss --out bin`，再启动 `./bin/alonabot-plugin-rss`，输入 `/ping`，按 Ctrl-C 停止。终端模式默认使用 `data/` 目录。

Go 宿主导入 `github.com/FlanChanXwO/alonabot-plugin-rss`，用 `embedded.New().Plugin(plugin.New()).Start(ctx)` 启动 Core。停止时取消 context，再调用返回的 Core 的 `Wait()`。

配套 AlonaBot CLI 在构建时自动收集清单、配置 Schema、翻译和静态资源。直接使用 `go build` 时，Go 工具链不会注入工程资源。`/version` 从运行时清单读取版本。`alonabot pack` 生成自己的组件进程入口。聊天命令在[路由表](../../internal/handler/routes.go)通过 SDK 标签声明可选原文参数 `tail`，未填写时为空字符串，普通 Go 构建也遵循同一规则。

## 使用匹配的 CLI

从插件根目录执行：

```fish
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

CLI 与插件使用同一个 SDK 和 Go 工具链，避免生成器读取不同版本的导出数据。CI 和发行使用 `go.mod` 中的版本。

## 验证

```fish
go build ./...
go vet ./...
go test ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

`plugin_test.go` 用 `plugintest.New(t).Plugin(p).Config(p, config).Start()` 启动 Core、SQLite 和测试 Adapter，验证订阅、设置按钮、隔离、刷新、GIF 上传与 OPML 导出。局部回归写入忽略的 *_local_test.go；不为测试增加生产导出符号。模拟端验证与真实 Telegram 联调分别记录。五平台构建与归档见[发行指南](releasing.md)。

## 定位故障

1. /check 查看源 ID、最近成功抓取、抓取错误与投递待确认状态。
2. 以日志 source_id、subscription_id、entry_id 定位抓取、媒体准备或发送阶段。
3. 以本地 HTTP fixture 重现源和媒体响应；使用隔离测试数据目录。
4. 对未知投递先检查平台消息，保持已确认步骤和原始回执。

src 的订阅基线、不同实例／话题隔离和部分成功由集成／本地回归及审查验证；导入边界由编译和人工审查检查。当前 CI 不含额外架构扫描器。修改边界时同步架构，修改行为时同步使用说明和词典。

新鲜会话应从 AGENTS.md 跳到本页和架构，再定位注册入口及负责的 handler。共享技能通过本地软链接目录读取，本地规则提供本仓实际路径与命令。链接检查只证明导航可达，冷启动代理行为需另行实际验证。

## SDK 与质量门禁

CI 与发布使用 `go.mod` 锁定的 SDK 和配套 CLI，避免自动降级到不兼容的组件协议。[Component quality](../../.github/workflows/ci.yml) 在 PR 中检查仓库范围和空白，涉及组件时运行 gofmt、lint、构建和单测。手动运行时追加注释检查、vet、竞态测试、五平台构建、组件声明检查和离线加载。既有 Dependabot 继续维护依赖更新。
