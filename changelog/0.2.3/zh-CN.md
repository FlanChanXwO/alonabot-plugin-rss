# 0.2.3 - 2026-12-29

## 修复

- 订阅推送按游标查询下一条待发记录，避免反复读取全部历史条目。抓取或投递失败时，日志会说明后续处理方式。 ([#20](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/20))

## 变更

- 安装包使用 AlonaBot SDK v0.8.0 重新构建，升级时可保留原有配置和数据。
