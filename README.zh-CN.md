# AlonaBot RSS

[English](README.md)

为 AlonaBot 提供 RSS／Atom 订阅、话题独立管理、媒体推送及 OPML 导入导出。工程来自个人模板 [FlanChanXwO/alonabot-plugin-template](https://github.com/FlanChanXwO/alonabot-plugin-template)，业务代码独立实现。

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
go run ./cmd/alonabot-plugin-rss
```

在终端输入 `/ping`，收到 `pong` 后可按 Ctrl-C 停止。需要热重载时，用[与 SDK 匹配的 CLI](docs/development.zh-CN.md) 执行 `alonabot run . --data-dir ./data`。在会话中可发送：

```text
/sub https://example.com/feed.xml
/list
/set
```

GIF 下载并校验后通过框架上传，Telegram Adapter 使用原生动画发送。图片与视频组成相册；MP4 动图作为视频，音频作为文件，通知使用框架默认行为。订阅、标签、暂停与刷新设置按实例和会话／话题隔离。

完整命令、从 Core v0.5.0 升级的步骤、模板、Telegraph、权限和投递故障处理见[使用指南](docs/usage.zh-CN.md)。开发入口见[文档索引](docs/index.zh-CN.md)与[架构](ARCHITECTURE.md)。仓库为私库，运行数据与配置保存在忽略的 data/ 中。
