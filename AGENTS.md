# RSS 插件开发约定

公开入口是 `plugin.go`；命令、按钮、文件接收和任务在 `internal/rss/register.go` 直接注册具名函数。命令逐文件放在 `internal/rss/handler/`，按钮在 `internal/rss/button/`，任务在 `internal/rss/task/`；业务归 `internal/subscription/`。仓库为个人私库，修改在独立 worktree，commit、push、发行和部署须有明确授权。

## 按任务读取

| 任务 | 本仓依据 | 共享技能 |
| --- | --- | --- |
| 实现、诊断、重构 | [架构](ARCHITECTURE.md)、[规范](docs/coding-standards.zh-CN.md)、[开发](docs/development.zh-CN.md) | [开发技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-develop/SKILL.md) |
| 代码注释 | [规范](docs/coding-standards.zh-CN.md) | [注释技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-code-commenting/SKILL.md) |
| 测试、验证 | [开发](docs/development.zh-CN.md) | [测试技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-test/SKILL.md) |
| 审查 | [架构](ARCHITECTURE.md)、[规范](docs/coding-standards.zh-CN.md) | [审查技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-review/SKILL.md) |
| 文档、词典、changelog | [索引](docs/index.zh-CN.md) | [文档技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-docs/SKILL.md) |
| PR、GitHub Actions | [贡献指南](CONTRIBUTING.zh-CN.md)、[发行](docs/releasing.zh-CN.md) | [PR 技能](https://github.com/FlanChanXwO/alonabot-plugin-template/blob/main/.agents/skills/alonabot-pr/SKILL.md) |

共享技能通过源链接读取；其中的相对链接属于模板仓库。本仓路径、业务、验证命令与授权以上表本地文档为准。共享技能访问失败时报告缺口，继续遵循本仓完整规则。

## 工作约定

- 注释与内部维护说明使用简体中文；日志、错误、标识符和 CLI 输出使用英文；用户文字经 i18n，公开文档中英同步。
- 命令直接注册函数，注册入口只连接路由；数据库与配置从当前调用 Context 获取。
- 新依赖先说明必要性和替代方案并取得批准。现有新增解析依赖为 gofeed；HTML 解析复用其依赖闭包中的 x/net/html。
- 只在外部输入边界校验；限额、等待、重试和降级要有契约或复现依据；保留错误和部分成功。
- 主路径集成测试随源码维护；局部验证写在忽略的 `*_local_test.go`。真实平台结果与模拟端结果分别记录。
- ADR、spec、goal、执行计划留在本机维护区；运行数据、凭据和构建产物留在忽略路径。
