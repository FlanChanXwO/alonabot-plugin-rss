# 0.2.0 - 2026-12-26

## 新增

- 推送改用新排版：来源加粗，标题链接到原文，正文放进可折叠引用，并带「原文」「设置」按钮。格式需要 Telegram 适配器 v0.6.0，其他平台发送纯文本。 ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))
- 可以用按钮管理订阅：在 `/list` 中选择订阅后，可暂停、开关 Telegraph、改刷新间隔、设置标签和退订。 ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))

## 变更

- **需要 Core v0.7.0**：使用组件协议 3.0，须与 Core 和其他组件一起升级。升级前请备份数据；旧版 Core 不能加载本版本，新版 Core 也不能加载旧包。 ([#8](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/8), [#15](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/15))
- 帮助命令由 `/help` 改为 `/rsshelp`，避免与内置插件的 `/help` 命令冲突。 ([#16](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/16))
- `message_format` 在设置页改为下拉选择。 ([#12](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/12))
- 使用 Go 1.27.5 构建，包含上游对标准库的安全修复。

## 修复

- OneBot 11 可以收到推送，`/set`、`/unsub` 和 `/unsuball` 在不支持按钮的平台上会给出文字命令。升级前已卡住的订阅需要退订后重新添加。 ([#10](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/10))
- 没有扩展名的 GIF 作为动图发送；视频发送失败时改发封面，图片超出限制时改发原图文件。 ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))
- 订阅源响应太慢时会回复超时提示。`/version` 显示实际版本。 ([#13](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/13))
