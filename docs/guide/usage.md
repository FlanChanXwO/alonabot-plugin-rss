# 订阅与管理 RSS

在已配置的 AlonaBot 会话发送 `/sub https://example.com/feed.xml`。首次订阅以现有条目建立基线，之后推送新增内容；订阅成功后，点标题访问源，点「设置」或「退订」管理该订阅。

## 命令

| 命令 | 操作 |
| --- | --- |
| /sub URL | 订阅源，重复订阅返回已有编号 |
| /unsub [编号或 URL] | 指定编号或 URL 立即退订；省略参数时选择订阅再确认 |
| /list | 查看总数、编号、源链接和标签，点订阅进入设置；已暂停的订阅带 ⏸️ |
| /set [编号] | 打开设置面板；省略编号时先选择订阅 |
| /check | 最近抓取时间、源错误与待确认投递 |
| /setfeedtag 编号 [标签...] | 最多三个标签；省略标签时清空 |
| /setinterval 分钟数 编号... | 设置一个或多个订阅的间隔，正整数分钟 |
| /activeall、/pauseall | 恢复、暂停当前目标的全部订阅 |
| /unsuball | 确认后清空，提供取消按钮 |
| /import、/export | OPML 导入指引、导出文件 |
| /rsshelp、/start、/version、/ping | 帮助、入口、版本与存活检查 |

Telegram 命令后附上频道的数字 ID（例如 `-1001234567890`）可管理频道。当前 Adapter 的频道查询动作要求数字 ID，`@channel` 用户名解析待框架支持。执行者须是目标频道管理员，机器人也需具有查询和发送权限。OPML 文件说明中也可指定数字频道 ID。私聊管理自己的订阅；群组与频道管理要求管理员权限。每次按钮操作重新鉴权。

## 用按钮管理订阅

`/list`、`/set` 和不带参数的 `/unsub` 每页显示 8 个订阅。▶️ 表示运行中，⏸️ 表示已暂停。点「上一页」「下一页」翻页。设置面板显示最近成功抓取时间和错误，可返回原列表。

- 点「暂停推送」「恢复推送」或 Telegraph 开关，面板随即更新。
- 点「刷新间隔」可选 1、5、10、30、60、180 分钟，✓ 标出当前选项。其他间隔用 `/setinterval`，例如 `/setinterval 15 1`。
- 点「设置标签」后，在同一会话和话题内于 60 秒内发送 `新闻 #摄影`，保存为 `#新闻 #摄影`。仅接收点击者的下一条消息，最多三个标签。点「清空标签」删除标签，点「取消」或超时保留原值。等待期间发送命令会退出设置，请重发该命令。
- 点「退订」后核对编号和标题，确认才删除，取消可返回。

OneBot 11 等无按钮平台的 `/list` 一次列出全部订阅，`/set`、`/unsuball` 和省略参数的 `/unsub` 会回复文字命令。平台拒绝富文本时，源链接显示为完整地址。

不同实例、会话和话题独立存储订阅设置；多个目标可以订阅同一源。暂停前的未决投递保留，暂停期间新增内容跳过；恢复后继续已有进度并接收后续新增内容。共享源按订阅所需的最短间隔抓取，各订阅按自身间隔投递一批新增条目。

## 历史记录自动清理

以日排行榜为例，插件从首次成功抓取发现作品离榜时开始计时。满 168 小时后，如果刷新时作品仍未回榜，且所有订阅都已处理或跳过它，插件会删除去重记录。清理前回榜会取消计时，清理后回榜会重新推送。一直在榜的作品持续去重。

刷新失败时跳过清理。恢复后先核对本次返回的条目，已开始的计时包含中断时间。暂停前的积压、未发完的相册、等待重试和结果未知的投递都会保留。

最后一个订阅退订时，插件会删除该源和历史。重新订阅或导入 OPML 时，以当时已有的内容建立起点。升级时，插件清理已无订阅和未决投递的旧源，其余旧记录从首次成功刷新开始判断缺席。

## 从 Core v0.5.0 开发版升级

用 Core v0.5.0 开发版保存的订阅使用旧会话地址。若旧地址恰好符合新格式且实例名一致，旧订阅仍可能投递。OPML 可保存源地址。标签、暂停状态、各订阅设置和投递进度需要重新建立。

1. 升级 Core 前，为每个订阅目标执行 `/export`，保存各自的 `subscriptions.opml`。旧版无法导出的目标（例如频道查询失败的 Telegram 频道）请保留旧库，按下方步骤离线导出。逐目标确认 OPML 文件已生成且包含预期源，再清理 RSS 数据。
2. 升级 Core 后，在安装、启用或从源码启动新版 RSS 前清理旧数据。
   - **通过归档安装。** 执行 `alonabot plugin uninstall alonabot-plugin-rss --purge-data` 核对清理范围，再加 `--yes` 确认。执行 `alonabot plugin install <新归档> --yes` 重装。若插件处于停用状态，执行 `alonabot plugin enable alonabot-plugin-rss`。这些命令使用同一个 Core 数据目录。
   - **从源码运行。** 先停止 Core，再将数据目录下的 `plugins/alonabot-plugin-rss/dev.sqlite` 及存在的 `-wal`、`-shm` 文件移出。保留 `config.json`，用升级后的源码重新启动。
3. 在对应的会话或话题上传 `.opml` 文件。导入 Telegram 频道时，在文件说明中附上频道数字 ID。`/import` 会显示上传指引。导入后用 `/list` 确认新订阅。

### 从数据库备份离线导出 OPML

停止旧 Core，将 RSS 的 SQLite 数据库和存在的 `-wal`、`-shm` 文件一并复制到备份目录。从源码运行的库位于 Core 数据目录下的 `plugins/alonabot-plugin-rss/dev.sqlite`，归档安装的库位于 `plugins/alonabot-plugin-rss/generations/<当前活动代次>/db.sqlite`。确认新订阅后再处置备份。

先填写备份路径并原样运行其余命令，列出目标。然后取消第二条 `set -l target` 的注释，填入目标的 `instance`、完整 `session`（含 `#话题`）和新的输出文件名，再运行一次。OPML 用源 URL 作标签。导出后核对源数量与 `feeds` 列相符，并检查文件中的 `xmlUrl` 是否包含预期源。

```fish
set -l database "/path/to/backup/dev.sqlite"
set -l target
# set -l target "test" "telegram:-1001234567890" "subscriptions-channel.opml"

uv run --no-project python -c '
from contextlib import closing
from pathlib import Path
import sqlite3
import sys
import xml.etree.ElementTree as xml

database, *target = sys.argv[1:]
uri = Path(database).resolve().as_uri() + "?mode=ro"
with closing(sqlite3.connect(uri, uri=True)) as db:
    if not target:
        print("instance\tsession\tfeeds")
        for instance, session, feeds in db.execute("""
            SELECT instance, session, COUNT(*)
            FROM subscriptions
            GROUP BY instance, session
            ORDER BY instance, session
        """):
            print(f"{instance}\t{session}\t{feeds}")
        sys.exit(0)

    instance, session, output = target
    rows = db.execute("""
        SELECT source.url
        FROM subscriptions AS sub
        LEFT JOIN sources AS source ON source.id = sub.source_id
        WHERE sub.instance = ? AND sub.session = ?
        ORDER BY sub.id
    """, (instance, session)).fetchall()
if not rows or any(not url for (url,) in rows):
    raise SystemExit("No subscriptions for this target, or a source URL is missing")

root = xml.Element("opml", version="2.0")
body = xml.SubElement(root, "body")
for (url,) in rows:
    xml.SubElement(body, "outline", type="rss", text=url, xmlUrl=url)
with Path(output).open("xb") as file:
    xml.ElementTree(root).write(file, encoding="utf-8", xml_declaration=True)
print(f"Exported {len(rows)} feeds to {output}")
' "$database" $target
```

## 配置

只想收到原文链接时，在「推送内容」中关闭「预览内容」。新投递只发链接，跳过模板、按钮、媒体和 Telegraph。缺少原文链接的条目会跳过并记录告警。已开始的投递沿用原步骤。

新订阅和 OPML 新导入项默认开启公开阅读页。任何拿到链接的人都能阅读。订阅私有源前，请先关闭「默认开启公开阅读页」。已有订阅通过 `/set` 单独调整，关闭后已发布的页面仍可访问。升级时，待确认的旧订阅自动采用一次默认值，已明确开启或关闭的选择保持不变。若待确认订阅包含私有源，请在升级前关闭默认开关。

在 Core 的插件配置页可调整以下四组[设置](../../plugin_config_schema.json)。

| 分组 | 可调整的内容 |
| --- | --- |
| 订阅 `subscription` | `refresh_minutes` 只影响新订阅，默认 10 分钟。订阅管理沿用会话权限。 |
| 推送内容 `message` | `preview` 默认开启。开启时可选 HTML 或 Markdown 格式 `format`，自定义模板 `template` 留空时使用内置排版。 |
| 网络与下载 `network` | `proxy_mode` 默认继承 Core（`core`），也可直连（`none`）或使用代理（`custom`）。选择使用代理时填写 `proxy_url`，支持 HTTP、HTTPS 和 SOCKS5。`max_media_mb` 默认 48 MiB，`user_agent` 用于请求源和媒体。 |
| Telegraph 阅读页 `telegraph` | `default_enabled` 控制新订阅及升级时待确认订阅的默认值。`token` 可填已有账号令牌，留空时插件首次发布会自动创建账号并保存令牌。 |

升级时，原预览字数为 0 的配置转为仅链接，正数转为开启预览。已有代理地址转为「使用代理」。原先使用插件用户白名单的管理员，请在 Core 中设置访问权限。

## 模板与媒体

单图、GIF、视频和独立文字推送在正文下方显示「原文」与「设置」。点「设置」会重新检查权限并另发面板，原推送保留。从列表打开设置仍在原消息内操作。相册只在首项说明末尾显示「原文」链接。没有原文地址时省略该入口，HTTP 地址用正文链接，HTTPS 地址可用按钮。自定义模板沿用这些规则。

媒体说明的加粗、链接和折叠引用需要声明了 `telegram.html` 格式的 Telegram 适配器，且 `message.format` 为 `html`。旧版适配器和其他平台的媒体说明为纯文本，末尾附完整网址，按钮只有「设置」。`markdown` 模板的媒体说明也按纯文本发送，独立正文保留格式。

默认 HTML 将来源加粗，标题链接到原文，预览放进可折叠引用。多图阅读页的标题直达 Telegraph，普通长文另显示「阅读全文」，末尾显示标签。Markdown 保留普通预览。标题取自正文开头时（X 的推文常见），用正文首行作标题，预览只放其余内容，比较时忽略空白和冒号。标题被截断且首行超过 400 字时保留原标题。没有标题的条目同样取正文首行。其余正文最多预览 400 字。

自定义模板使用 Go `text/template`，可用字段为 `SourceTitle`、`ContentTitle`、`RawLink`、`PreviewText`、`Tags`、`TelegraphURL`、`EnableTelegraph`。插值按 HTML 或 Markdown 转义，模板语法错误会阻止激活。HTML 支持 Telegram 的常用标签，包括 `<blockquote>`、`<blockquote expandable>` 和 `<tg-spoiler>`；`<br>`、`<p>`、`<div>` 转为换行，其他标签只保留文字。例如，只在有预览时添加普通引用。

```html
<b>{{.SourceTitle}}</b>
<a href="{{.RawLink}}">{{.ContentTitle}}</a>{{if .PreviewText}}
<blockquote>{{.PreviewText}}</blockquote>{{end}}
```

创建投递时，源地址和标签无法确定媒体类型的项目会并发读取响应头和文件开头，探测失败时记录警告并沿用原推断。GIF 单独上传，平台明确拒绝后继续投递正文。连续图片与视频每组最多十项。Telegram 中同一段媒体的续组回复首组第一条消息，纯图尽量避免末张单发，例如 11 张分为 9＋2，21 张分为 10＋9＋2。GIF 和音频单独发送，每条目最多四十个媒体地址。MP4 动图作为视频。视频超过下载上限、下载失败或最终被平台明确拒绝时，尝试发送一次 `poster` 封面。发送封面时在说明中注明视频发送失败。没有封面或封面失败时跳过该项。平台取不到相册中的链接时，先下载并整组上传，仍被拒绝才拆成单条。音频作为文件，通知采用框架默认行为。

说明超过 1024 个 UTF-16 码元时，有 Telegraph 阅读页就先去掉预览。仍然超长或没有阅读页时，正文在媒体之后单独发送。

开启预览和 Telegraph 后，正文超过 400 字或媒体超过 10 项时会发布阅读页。媒体超过 10 项且发布成功时只发一条消息，默认模板的标题直达阅读页，另保留原文入口。发布失败时按原方式发送媒体。关闭阅读页的订阅即使与其他订阅共享条目，模板中的 `TelegraphURL` 也为空，`EnableTelegraph` 为假。

已知平台限制会提前应用。平台明确拒绝且尚未送达时，依次去掉按钮并补上原文链接、使用带完整网址的纯文本、去掉媒体说明并在末尾发送正文。QQ 的媒体说明和 OneBot 11 的正文直接使用纯文本。OneBot 11 的文件另发正文。

Telegram 图片上限为 10 MB。图片因大小或尺寸被明确拒绝时，插件改发一次原图文件。文件也被拒绝就跳过该项，保留正文。下载按 `network.max_media_mb` 限制大小，每个文件最多下载 5 分钟，并受框架调用 Context 的期限约束。

## 检查投递

源抓取失败不向会话刷错误消息；/check 查看原因，后续到期轮次继续探测。媒体明确失败时保留其他媒体与原文。已接受片段不会在相册拆分时重复发送。

/check 提示投递结果待确认时，先查看目标消息。网络中断或进程停止可能发生在平台接受消息之后；该步骤停止自动重发。确认消息后，可调整或退订再订阅；重建订阅会以当时条目建立新基线。OPML 传递源列表，旧 flowerss 数据库迁移由用户另行手动处理。
