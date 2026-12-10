# AlonaBot RSS

<a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a> · [简体中文](README.zh-CN.md)

Subscribe a conversation or topic to RSS and Atom feeds. The first fetch records existing entries without sending them; later entries are delivered with their text and supported media.

## Install

[Build an archive](docs/releasing.md) for the operating system and architecture running Core, then install it with `alonabot install <archive> --yes`. If upgrading from the v0.5.0 development Core, read the [migration steps](docs/usage.md#upgrade-from-core-v050-development) first.

## Usage

| Command | Example | Result |
| --- | --- | --- |
| Subscribe | `/sub https://example.com/feed.xml` | Fetch a feed and return its subscription ID |
| Inspect | `/list`, `/check` | List subscriptions or inspect fetch and delivery status |
| Configure | `/set 1` | Open buttons for subscription 1; omit the ID to choose a feed |
| Change interval | `/setinterval 15 1` | Set subscription 1's interval to 15 minutes |

Group and channel management requires administrator permission. See the [usage guide](docs/usage.md) for permissions, OPML, configuration and delivery recovery, or the [development guide](docs/development.md) to run from source.
