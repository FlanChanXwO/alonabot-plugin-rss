# AlonaBot RSS

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

[简体中文](README.zh-CN.md)

Subscribe a conversation or topic to RSS and Atom feeds. The first fetch records existing entries without sending them; later entries are delivered with their text and supported media.

## Install

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

[Build an archive (Chinese)](docs/agent/releasing.md) for the operating system and architecture running Core, then install it with `alonabot plugin install <archive> --yes`. If upgrading from the v0.5.0 development Core, read the [migration steps (Chinese)](docs/agent/usage.md#从-core-v050-开发版升级) first.

## Usage

| Command | Example | Result |
| --- | --- | --- |
| Subscribe | `/sub https://example.com/feed.xml` | Get a linked title, subscription ID, Settings and Unsubscribe buttons |
| Inspect | `/list`, `/check` | Browse eight feeds per page or inspect fetch and delivery status |
| Configure | `/set 1` | Pause or resume delivery, toggle Telegraph, change the interval or set tags |
| Change interval | `/setinterval 15 1` | Set subscription 1's interval to 15 minutes |

Choose a feed in `/list` or `/set` to open its settings. ▶️ means active and ⏸️ means paused. After selecting **Set tags**, send up to three space-separated tags within 60 seconds, or clear or cancel. Use `/unsub` to select and confirm, or `/unsub 1` to remove subscription 1 immediately. On platforms without buttons, `/list` shows every feed in one text list. Plain text includes the source URL.

For proxy URLs with no clear media type, RSS checks the response headers and the beginning of the file. GIFs upload separately. If a video exceeds 48 MiB during download, fails to download or is ultimately rejected, RSS tries its poster once when available.

Group and channel management requires administrator permission. See the [usage guide (Chinese)](docs/agent/usage.md) for permissions, OPML, configuration and delivery recovery, or the [development guide (Chinese)](docs/agent/development.md) to run from source.
