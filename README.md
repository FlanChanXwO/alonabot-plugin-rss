# AlonaBot RSS

[简体中文](README.zh-CN.md)

Subscribe a conversation or topic to RSS and Atom feeds. The first fetch records the existing entries without posting them; later entries are delivered with their text and supported media.

## Run from source

Use Go 1.27.3 and an account with access to this repository and its template submodule.

```sh
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
go run ./cmd/alonabot-plugin-rss
```

Send `/ping` in the console; it should reply `pong`. Press Ctrl-C to stop. See [development](docs/development.md) to run with a matching AlonaBot CLI.

## Usage

| Command | Example | Result |
| --- | --- | --- |
| Subscribe | `/sub https://example.com/feed.xml` | Fetch a feed and return its subscription ID |
| Inspect | `/list`, `/check` | List subscriptions or inspect fetch and delivery status |
| Configure | `/set 1` | Open buttons for subscription 1; omit the ID to choose a feed |
| Change interval | `/setinterval 15 1` | Set subscription 1's interval to 15 minutes |

Use a real feed URL in place of the example. Subscriptions and delivery progress are separate per instance and conversation/topic. Group and channel management requires administrator permission. OPML import/export transfers feed URLs, **not** tags, pause state or delivery progress.

## Configuration

| Field | Default | Purpose |
| --- | --- | --- |
| `refresh_minutes` | `10` | Initial interval for new subscriptions |
| `preview_characters` | `400` | Article preview length; `0` disables it |
| `allowed_users` | `[]` | Restrict who can manage feeds; normal chat permissions still apply |

See the [usage guide](docs/usage.md) for all commands, Telegram channels, media, templates, Telegraph and delivery recovery. See the [architecture](ARCHITECTURE.md) for storage and scheduling.
