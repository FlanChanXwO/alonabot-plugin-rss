# AlonaBot RSS

[English](README.md)

在会话或话题中订阅 RSS 和 Atom 源。首次抓取只记录已有条目，不补发历史；之后发现的新条目会以正文和支持的媒体推送到订阅目标。

## 从源码运行

需要 Go 1.27.3，以及本仓库和模板子模块的读取权限。

```sh
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
go run ./cmd/alonabot-plugin-rss
```

在控制台输入 `/ping`，应收到 `pong`；按 Ctrl-C 停止。需要使用与 SDK 匹配的 AlonaBot CLI 时，见[开发指南](docs/development.zh-CN.md)。

## 使用

| 操作 | 示例 | 结果 |
| --- | --- | --- |
| 订阅 | `/sub https://example.com/feed.xml` | 抓取订阅源，返回订阅编号 |
| 查看 | `/list`、`/check` | 列出订阅或查看抓取和投递状态 |
| 设置 | `/set 1` | 打开编号 1 的设置按钮；省略编号可选择订阅 |
| 修改间隔 | `/setinterval 15 1` | 将编号 1 的订阅间隔改为 15 分钟 |

请将示例网址换成真实订阅源。各机器人实例、会话和话题的订阅与投递进度相互独立；群组和频道需要管理员权限。OPML 导入导出只转移源地址，**不包含标签、暂停状态或投递进度**。

## 配置

| 配置项 | 默认值 | 用途 |
| --- | --- | --- |
| `refresh_minutes` | `10` | 新订阅的初始间隔（分钟） |
| `preview_characters` | `400` | 正文预览长度；`0` 关闭预览 |
| `allowed_users` | `[]` | 限制可管理订阅的用户，不跳过会话权限检查 |

完整命令、Telegram 频道、媒体、模板、Telegraph 和投递恢复见[使用指南](docs/usage.zh-CN.md)；存储和调度策略见[架构说明](ARCHITECTURE.md)。
