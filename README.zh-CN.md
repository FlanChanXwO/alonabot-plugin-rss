# AlonaBot RSS

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

[English](README.md)

在会话或话题中订阅 RSS 和 Atom 源。首次抓取只记录已有条目，不补发历史；之后的新条目会连同正文和支持的媒体推送到订阅目标。

## 安装

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

按 Core 所在系统和架构[构建安装包](docs/agent/releasing.md)，然后运行 `alonabot plugin install <安装包路径> --yes`。从 Core v0.5.0 开发版升级前，先看[迁移步骤](docs/agent/usage.md#从-core-v050-开发版升级)。

## 使用

| 操作 | 示例 | 结果 |
| --- | --- | --- |
| 订阅 | `/sub https://example.com/feed.xml` | 显示编号、可点击的源标题和设置、退订按钮 |
| 查看 | `/list`、`/check` | 每页列出 8 个订阅，或查看抓取和投递状态 |
| 设置 | `/set 1` | 暂停或恢复推送、开关 Telegraph、修改间隔或设置标签 |
| 修改间隔 | `/setinterval 15 1` | 将编号 1 的订阅间隔改为 15 分钟 |

在 `/list` 或 `/set` 中点订阅打开设置。▶️ 表示运行中，⏸️ 表示已暂停。点「设置标签」后，在 60 秒内发送最多三个用空格分隔的标签，也可清空或取消。`/unsub` 先选择再确认，`/unsub 1` 立即退订编号 1。无按钮平台的 `/list` 显示完整文字列表，纯文本中保留源地址。

代理地址的媒体类型不明确时，插件会读取响应头和文件开头。GIF 单独上传。视频下载超过 48 MiB、下载失败或最终被平台明确拒绝时，有封面就尝试发送一次封面。

在群组和频道中管理订阅需要管理员权限。权限、OPML、配置和投递恢复见[使用指南](docs/agent/usage.md)；从源码运行见[开发指南](docs/agent/development.md)。
