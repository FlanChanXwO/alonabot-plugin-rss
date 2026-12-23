# RSS 插件架构

本文维护模块职责、状态所有者和 import 边界；修改包职责、任务或持久化语义时同步更新。

## 入口与依赖

`A → B` 表示 A import B。允许的本仓依赖如下；其余跨包边禁止，Go 编译检查循环依赖。

- `cmd/alonabot-plugin-rss → 根 plugin 包`
- `根 plugin 包 → internal/handler、internal/button、internal/task、internal/subscription`
- `handler → button、subscription`
- `button → subscription`
- `task → subscription`
- `subscription` 依赖 SDK、Core 的 `contracts/markdown`、标准库、gofeed、x/net/html 和 SDK 已有的 GORM。

16 条聊天命令按[路由表](internal/handler/routes.go)的声明顺序注册，默认空原文参数由 SDK 标签绑定。[按钮入口](internal/button/button.go)直接注册固定 action，标签输入由每个插件实例的 Continuation 等待；OPML 文件事件和定时任务各有独立入口。源模型、数据库操作、HTML 与 OPML 处理按职责就近定义；没有通用 Commands、Manager 或全局数据库对象。

## 业务与状态

| 所有者 | 职责与副作用 |
| --- | --- |
| 根 plugin 包 | 每次 New 创建独立插件；注册迁移、路由、调度和配置检查 |
| handler | 命令参数、文件接收、用户回复；调用业务函数 |
| button | 类型化按钮值、逐次鉴权和设置消息更新 |
| task | 每个插件实例自己的刷新锁、发送锁；连接 SDK 调度 |
| subscription | 源、订阅、条目、投递步骤与目标发送节奏；HTTP、受管 SQLite 和 SDK 媒体／消息操作 |

受管连接由 SDK 打开与关闭。源与条目在插件实例内共享；订阅以机器人实例、完整 Session（含话题）和源唯一。新增订阅以已有条目建立基线。条目身份优先 GUID，再用原文 URL，二者缺失时使用标题、发布时间与正文组合。

源按订阅所需的最短间隔抓取，订阅按自己的间隔投递一批条目。暂停时保留已有投递进度，单独记录暂停期间的条目区间，恢复后跳过该区间。OPML 只传递源列表。

## 投递与失败

创建步骤前并发探测类型未明的媒体，已有步骤按持久化内容继续。视频最终明确失败时，原位置可替换为单张封面上传步骤。单图因大小或尺寸被明确拒绝后，用 `AsFile` 记录下一步按文件上传原图。一个投递步骤包含一组连续图片／视频、单独 GIF／音频文件或正文。已确认步骤和平台回执落库后再执行下一步。同目标按每条物理消息 3.5 秒留出发送间隔；明确的 retry_after 通过后续调度等待。

目标声明 `telegram.html` 时，正文用插件自行声明的同名扩展片段发送，不 import 适配器；其他平台用标准片段。正文和按钮只附在承载正文的消息上。首项被接受且携带说明时记录 `CaptionSent`，后续媒体和末尾步骤跳过正文。推送设置按钮携带订阅编号，由按钮处理器在点击会话重新鉴权并另发面板。

发送前将步骤标记为结果未知，发送结束后保存实际回执。进程中断或平台结果未知时停止自动重发，检查命令显示状态。链接相册整体被拒时先整组上传，再次明确拒绝时拆分剩余媒体；已接受的片段保留。媒体失败继续保留正文与原文链接。抓取失败只写状态与日志，后续轮次继续探测。

Telegraph 仅在启用且正文较长或媒体超过十项时创建；每条目保存阅读页或失败原因。自动创建的账号 token 放在 SDK KV；配置 token 使用 secret 字段。

## 验证归属

- 编译与 vet：接口、导入和静态错误。
- plugin_test.go：公开 New、真实 Core、SQLite、按钮和 GIF 上传主路径。
- 本地回归测试：媒体解析、错误与部分成功。
- Telegram 联调：原生动画、相册、频道权限和话题投递；需测试实例。
- 跨包职责、直接注册和数据语义由代码审查检查；文档列出的边未配置额外自动导入检查器。
