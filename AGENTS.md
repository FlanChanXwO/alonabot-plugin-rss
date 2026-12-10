# RSS 插件开发约定

公开入口是 `plugin.go`；命令、按钮、文件接收和任务在 `internal/rss/register.go` 直接注册具名函数。命令逐文件放在 `internal/rss/handler/`，按钮在 `internal/rss/button/`，任务在 `internal/rss/task/`；业务归 `internal/subscription/`。仓库为个人私库，修改在独立 worktree，commit、push、发行和部署须有明确授权。

## 按任务读取

| 任务 | 本仓依据 |
| --- | --- |
| 实现、诊断、重构 | [架构](ARCHITECTURE.md)、[规范](docs/agent/coding-standards.md)、[开发](docs/agent/development.md) |
| 代码注释 | [规范](docs/agent/coding-standards.md) |
| 测试、验证 | [开发](docs/agent/development.md) |
| 审查 | [架构](ARCHITECTURE.md)、[规范](docs/agent/coding-standards.md) |
| 文档、词典、changelog | [索引](docs/agent/index.md) |
| PR、GitHub Actions | [贡献指南](CONTRIBUTING.zh-CN.md)、[发行](docs/agent/releasing.md) |

共享技能中的模板示例路径按本仓目录映射；架构、业务和验证命令以本仓文档为准。

## 工作约定

- 注释与内部维护说明使用简体中文；日志、错误、标识符和 CLI 输出使用英文；用户文字经 i18n，公开文档中英同步。
- 命令直接注册函数，注册入口只连接路由；数据库与配置从当前调用 Context 获取。
- 新依赖先说明必要性和替代方案并取得批准。现有新增解析依赖为 gofeed；HTML 解析复用其依赖闭包中的 x/net/html。
- 只在外部输入边界校验；限额、等待、重试和降级要有契约或复现依据；保留错误和部分成功。
- 主路径集成测试随源码维护；局部验证写在忽略的 `*_local_test.go`。真实平台结果与模拟端结果分别记录。
- ADR、spec、goal、执行计划留在本机维护区；运行数据、凭据和构建产物留在忽略路径。
