# AlonaBot RSS

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rss/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rss.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

[简体中文](README.zh-CN.md)

Subscribe a conversation or topic to RSS and Atom feeds. The first fetch records existing entries without sending them; later entries are delivered with their text and supported media.

## Install

This release was built with AlonaBot SDK v0.8.0 and uses **component protocol 3.0**. We recommend Core v0.8.0. For source builds, use the CLI matching the SDK in `go.mod`. When migrating from protocol 2, upgrade Core and all components together.

[Build an archive (Chinese)](docs/development/releasing.md) for the operating system and architecture running Core, then install it with `alonabot plugin install <archive> --yes`. If upgrading from the v0.5.0 development Core, read the [migration steps (Chinese)](docs/guide/usage.md#从-core-v050-开发版升级) first.

## Usage

| Command | Example | Result |
| --- | --- | --- |
| Subscribe | `/sub https://example.com/feed.xml` | Get a title (plain text for single-label hosts), subscription ID, Settings and Unsubscribe buttons |
| Inspect | `/list`, `/check` | Browse eight feeds per page or inspect fetch and delivery status |
| Configure | `/set 1` | Pause or resume delivery, toggle Telegraph, change the interval or set tags |
| Change interval | `/setinterval 15 1` | Set subscription 1's interval to 15 minutes |

Choose a feed in `/list` or `/set` to open its settings. ▶️ means active and ⏸️ means paused. After selecting **Set tags**, send up to three space-separated tags within 60 seconds, or clear or cancel. Use `/unsub` to select and confirm, or `/unsub 1` to remove subscription 1 immediately. On platforms without buttons, `/list` shows every feed in one text list. Plain text includes the source URL.

After an entry has been absent from a feed for seven days, a successful refresh removes its record once all subscribers have received or skipped it. If the entry returns after cleanup, RSS delivers it again. Removing the last subscription deletes the feed and its history.

Posts show a bold source, a linked title and an expandable HTML preview. The preview skips text already used as the title. Open the original or tap **Settings** on a single photo, GIF, video or text post. Settings opens in a separate message. Albums include the original link in the caption. Plain text keeps the full URLs.

New subscriptions, including OPML imports, have public Telegraph pages enabled by default. When a post exceeds 400 characters or has more than 10 media items, RSS automatically creates or reuses an account and publishes a public page. Use `/set 1` to change this for subscription 1. On upgrade, pending subscriptions adopt the default once. Explicit choices are preserved. Disable the default before upgrading if pending feeds are private. With public pages off, Telegram splits 11 photos into 9 and 2, and the second album replies to the first photo.

Turn off **Preview content** to send just the original link and skip media and Telegraph. Network requests inherit the Core proxy by default. Select **No proxy** for a direct connection or **Use a proxy** to enter a URL.

For ambiguous proxy URLs, RSS checks the response headers and the beginning of the file. GIFs upload separately. If a video exceeds the download limit, fails to download or is ultimately rejected, RSS tries its poster once when available and notes this in the caption. If the platform rejects a photo for its size or dimensions, RSS tries the original as a file once.

`network.max_media_mb` defaults to 48 MiB per download. Telegram’s hosted Bot API accepts photos up to 10 MB and files up to 50 MB. Raise the limit only when using a self-hosted Bot API server. Core allows up to 100 MiB per item.

Group and channel management requires administrator permission. See the [usage guide (Chinese)](docs/guide/usage.md) for permissions, OPML, configuration and delivery recovery, or the [development guide (Chinese)](docs/development/README.md) to run from source.
