# AlonaBot RSS

[简体中文](README.zh-CN.md)

RSS/Atom subscriptions, topic-scoped management, media delivery and OPML import/export for AlonaBot. Initialized from the personal [FlanChanXwO/alonabot-plugin-template](https://github.com/FlanChanXwO/alonabot-plugin-template), with independently written business code.

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
go get github.com/AlonaBot/AlonaBot@latest
alonabot run . --data-dir ./data
```

Use a CLI built from the selected SDK; see [development](docs/development.md). In a conversation:

```text
/sub https://example.com/feed.xml
/list
/set
```

GIFs are downloaded, checked and uploaded through the framework for native Telegram animation delivery. Images and videos form albums. MP4 animations are videos, audio is sent as files, and notifications follow framework defaults. Subscription settings are isolated by instance and conversation/topic.

See [usage](docs/usage.md) for commands, templates, Telegraph, permissions and failure handling, and the [documentation index](docs/index.md) for development. This is a private repository; runtime data and configuration stay in ignored data/ paths.
