# 开发 RSS 插件

[English](development.md)

使用 asdf 管理的 Go 1.27.3 或兼容版本。入口与依赖边见 [ARCHITECTURE.md](../ARCHITECTURE.md)。工程身份已完成模板重命名。

## 克隆与共享技能

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
```

已有检出执行 `git submodule update --init --recursive`。共享技能来自 `.shared/plugin-template` Git 子模块，`.agents/skills` 通过相对软链接指向其中的技能目录。RSS 仓库记录模板提交版本，技能在个人模板仓库统一维护。

更新共享技能时执行 `git submodule update --remote .shared/plugin-template`，审阅变化后提交子模块引用。CI 在检出时初始化子模块。本机 Git 需支持软链接；Windows 检出时应启用符号链接支持。

## 使用匹配的 CLI

从插件根目录执行：

```fish
go get github.com/AlonaBot/AlonaBot@latest
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

CLI 与插件使用同一个 SDK 和 Go 工具链，避免生成器读取不同版本的导出数据。go.mod 记录实际解析版本，CI／发行继续沿用模板的 @latest 策略。

## 验证

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

plugin_test.go 通过公开 New、真实 Core、SQLite 和测试 Adapter 验证订阅、设置按钮、隔离、刷新、GIF 上传与 OPML 导出。局部回归写入忽略的 *_local_test.go；不为测试增加生产导出符号。模拟端验证与真实 Telegram 联调分别记录。五平台构建与归档见[发行指南](releasing.zh-CN.md)。

## 定位故障

1. /check 查看源 ID、最近成功抓取、抓取错误与投递待确认状态。
2. 以日志 source_id、subscription_id、entry_id 定位抓取、媒体准备或发送阶段。
3. 以本地 HTTP fixture 重现源和媒体响应；使用隔离测试数据目录。
4. 对未知投递先检查平台消息，保持已确认步骤和原始回执。

src 的订阅基线、不同实例／话题隔离和部分成功由集成／本地回归及审查验证；导入边界由编译和人工审查检查。当前 CI 不含额外架构扫描器。修改边界时同步架构，修改行为时同步使用说明和词典。

新鲜会话应从 AGENTS.md 跳到本页和架构，再定位注册入口及负责的 handler。共享技能通过本地软链接目录读取，本地规则提供本仓实际路径与命令。链接检查只证明导航可达，冷启动代理行为需另行实际验证。
