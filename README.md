# AlonaBot RSS

[简体中文](README.zh-CN.md)

RSS/Atom subscriptions, topic-scoped management, media delivery and OPML import/export for AlonaBot. Initialized from the personal [FlanChanXwO/alonabot-plugin-template](https://github.com/FlanChanXwO/alonabot-plugin-template), with independently written business code.

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
go run ./cmd/alonabot-plugin-rss
```

Type `/ping` in the terminal to get `pong`. Press Ctrl-C to stop. Run `alonabot run . --data-dir ./data` with a [matching CLI](docs/development.md) for development with hot reload. In a conversation, use:

```text
/sub https://example.com/feed.xml
/list
/set
```

GIFs are downloaded, checked and uploaded through the framework for native Telegram animation delivery. Images and videos form albums. MP4 animations are videos, audio is sent as files, and notifications follow framework defaults. Subscription settings are isolated by instance and conversation/topic.

See [usage](docs/usage.md) for commands, the upgrade from Core v0.5.0, templates, Telegraph, permissions and delivery troubleshooting. See the [documentation index](docs/index.md) for development. This is a private repository; runtime data and configuration stay in ignored data/ paths.
