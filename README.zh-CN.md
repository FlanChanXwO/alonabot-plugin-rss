# AlonaBot RSS

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

[English](README.md)

在会话或话题中订阅 RSS 和 Atom 源。首次抓取只记录已有条目，不补发历史；之后的新条目会连同正文和支持的媒体推送到订阅目标。

## 安装

本版本使用 AlonaBot SDK v0.8.0 构建，采用**组件协议 3.0**，建议配套使用 Core v0.8.0。从源码构建时，请使用与 `go.mod` 中 SDK 版本匹配的 CLI。从协议 2 升级时，请一起更新 Core 和所有组件。

按 Core 所在系统和架构[构建安装包](docs/development/releasing.md)，然后运行 `alonabot plugin install <安装包路径> --yes`。从 Core v0.5.0 开发版升级前，先看[迁移步骤](docs/guide/usage.md#从-core-v050-开发版升级)。

## 使用

| 操作 | 示例 | 结果 |
| --- | --- | --- |
| 订阅 | `/sub https://example.com/feed.xml` | 显示编号、可点击的源标题和设置、退订按钮 （单标签主机名的标题显示为纯文本） |
| 查看 | `/list`、`/check` | 每页列出 8 个订阅，或查看抓取和投递状态 |
| 设置 | `/set 1` | 暂停或恢复推送、开关 Telegraph、修改间隔或设置标签 |
| 修改间隔 | `/setinterval 15 1` | 将编号 1 的订阅间隔改为 15 分钟 |

在 `/list` 或 `/set` 中点订阅打开设置。▶️ 表示运行中，⏸️ 表示已暂停。点「设置标签」后，在 60 秒内发送最多三个用空格分隔的标签，也可清空或取消。`/unsub` 先选择再确认，`/unsub 1` 立即退订编号 1。无按钮平台的 `/list` 显示完整文字列表，纯文本中保留源地址。

条目从源中消失满 7 天，且所有会话都已处理或跳过后，插件在成功刷新时自动清理记录。清理后再次出现的条目会重新推送。最后一个会话退订时，插件会删除该源和历史记录。

默认推送将来源加粗，标题链接到原文，HTML 预览可折叠，并省去与标题重复的内容。单图、GIF、视频和文字推送可点「原文」或「设置」。设置面板另发，原推送保留。相册在说明末尾提供原文链接。平台仅支持纯文本时保留完整网址。

新订阅和 OPML 新导入项默认开启 Telegraph。正文超过 400 字或媒体超过 10 项时，插件自动创建或复用账号，发布公开阅读页。用 `/set 1` 可单独调整订阅 1。升级时，待确认的旧订阅自动采用一次默认值，已明确开启或关闭的设置保留。若待确认订阅包含私有源，请在升级前关闭默认开关。关闭阅读页时，Telegram 会把 11 张图片分成 9 张和 2 张，第二组回复第一组的首张图片。

关闭「预览内容」后只发送原文链接，跳过媒体和 Telegraph。网络请求默认继承 Core 代理，选择「不使用代理」可直连，选择「使用代理」可填写地址。

代理地址的媒体类型不明确时，插件会读取响应头和文件开头。GIF 单独上传。视频下载失败、超限或最终被拒绝时，有封面就尝试发送一次封面并注明。图片因大小或尺寸被拒绝时改发一次原图文件。

`network.max_media_mb` 默认允许每项下载 48 MiB。Telegram 官方 Bot API 的图片上限为 10 MB，文件上限为 50 MB。只有使用自建 Bot API 服务时才需要调大，Core 单个媒体上限为 100 MiB。

在群组和频道中管理订阅需要管理员权限。权限、OPML、配置和投递恢复见[使用指南](docs/guide/usage.md)；从源码运行见[开发指南](docs/development/README.md)。
