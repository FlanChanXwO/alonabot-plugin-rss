# 订阅与管理 RSS

[English](usage.md)

在已配置的 AlonaBot 会话发送 `/sub https://example.com/feed.xml`。首次订阅以现有条目建立基线，之后推送新增内容；`/list` 查看编号，`/set` 打开设置按钮。

## 命令

| 命令 | 操作 |
| --- | --- |
| /sub URL | 订阅源，重复订阅返回已有编号 |
| /unsub [编号或 URL] | 退订；省略参数时展示选择按钮 |
| /list | 当前目标的订阅 |
| /set [编号] | 设置标签、暂停与 Telegraph |
| /check | 最近抓取时间、源错误与待确认投递 |
| /setfeedtag 编号 [标签...] | 最多三个标签；省略标签时清空 |
| /setinterval 分钟数 编号... | 设置一个或多个订阅的间隔，正整数分钟 |
| /activeall、/pauseall | 恢复、暂停当前目标的全部订阅 |
| /unsuball | 确认后清空，提供取消按钮 |
| /import、/export | OPML 导入指引、导出文件 |
| /help、/start、/version、/ping | 帮助、入口、版本与存活检查 |

Telegram 命令后附上频道的数字 ID（例如 `-1001234567890`）可管理频道。当前 Adapter 的频道查询动作要求数字 ID，`@channel` 用户名解析待框架支持。执行者须是目标频道管理员，机器人也需具有查询和发送权限。OPML 文件说明中也可指定数字频道 ID。私聊管理自己的订阅；群组与频道管理要求管理员权限。每次按钮操作重新鉴权。

不同实例、会话和话题独立存储订阅设置；多个目标可以订阅同一源。暂停前的未决投递保留，暂停期间新增内容跳过；恢复后继续已有进度并接收后续新增内容。共享源按订阅所需的最短间隔抓取，各订阅按自身间隔投递一批新增条目。

## 配置

在 Core 的插件配置页面修改；开发模式可编辑忽略的数据目录下插件 config.json。字段以 [schema](../plugin_config_schema.json) 为准。

| 字段 | 默认值与用途 |
| --- | --- |
| refresh_minutes | 10，默认刷新／投递间隔 |
| preview_characters | 400，预览字符数；0 关闭预览 |
| message_template | 空时使用内置模板 |
| message_format | html，可改 markdown |
| user_agent | AlonaBot-RSS/0.1.0 |
| proxy_url | 空，可配置 HTTP／HTTPS／SOCKS5 代理 |
| allowed_users | 空列表；按目标权限开放。可填平台用户 ID 或 telegram:用户ID |
| telegraph_token | 可选 secret，使用已有账号 |
| telegraph_account | 空时关闭自动建号；填写账号短名后创建并保存 token |
| telegraph_author_name、telegraph_author_url | 阅读页作者 |

配置涉及宿主机的 RSS／媒体网络访问；私有 RSSHub 和内网源可访问。多人使用时通过 allowed_users 收紧使用者。凭据留在配置中，避免将带密钥的源地址、错误或导出文件发到公开会话。

## 模板与媒体

模板使用 Go text/template，字段为 SourceTitle、ContentTitle、RawLink、PreviewText、Tags、TelegraphURL、EnableTelegraph。插值按 html／markdown 转义，模板语法错误会阻止激活。

```html
<b>{{.SourceTitle}}</b>
<a href="{{.RawLink}}">{{.ContentTitle}}</a>
{{.PreviewText}}
{{.Tags}}
```

GIF 通过实际内容识别和框架上传保留动画。连续图片与视频每组最多十项；GIF 和音频单独发送，每条目最多四十个媒体地址。MP4 动图作为视频，音频作为文件，通知采用框架默认行为。

框架媒体说明为纯文本，说明中保留原文和阅读页实际 URL；超出 caption 限制时使用独立富文本正文。启用 Telegraph 后，长正文可生成阅读页，超过十项媒体的图集沿用阅读页展示。下载沿用 48 MiB 上限及 45 秒请求预算，并受框架调用 Context 的期限约束。

## 检查投递

源抓取失败不向会话刷错误消息；/check 查看原因，后续到期轮次继续探测。媒体明确失败时保留其他媒体与原文。已接受片段不会在相册拆分时重复发送。

/check 提示投递结果待确认时，先查看目标消息。网络中断或进程停止可能发生在平台接受消息之后；该步骤停止自动重发。确认消息后，可调整或退订再订阅；重建订阅会以当时条目建立新基线。OPML 传递源列表，旧 flowerss 数据库迁移由用户另行手动处理。
