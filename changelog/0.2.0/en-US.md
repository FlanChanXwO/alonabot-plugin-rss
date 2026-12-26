# 0.2.0 - 2026-12-26

## Added

- Updates have a new layout: a bold source, a title linked to the original, the text in an expandable quote, and Original and Settings buttons. The formatting needs Telegram adapter v0.6.0; other platforms receive plain text. ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))
- Subscriptions can be managed with buttons: choose one in `/list` to pause it, toggle Telegraph, change the refresh interval, set tags, or unsubscribe. ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))

## Changed

- **Requires Core v0.7.0**: this release uses component protocol 3.0 and must be upgraded together with Core and the other components. Back up your data first. Older Core versions cannot load this package, and Core v0.7.0 cannot load older packages. ([#8](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/8), [#15](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/15))
- Renamed the help command from `/help` to `/rsshelp` to avoid conflicting with the builtin plugin's `/help` command. ([#16](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/16))
- `message_format` is a dropdown on the settings page. ([#12](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/12))
- Built with Go 1.27.5, which includes upstream security fixes in the standard library.

## Fixed

- OneBot 11 receives updates, and `/set`, `/unsub`, and `/unsuball` reply with text commands on platforms without buttons. Subscriptions stuck before the upgrade must be removed and added again. ([#10](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/10))
- GIFs without a file extension are sent as animations. If a video cannot be sent, its cover is sent instead, and oversized images are sent as files. ([#14](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/14))
- A slow feed gets a timeout reply. `/version` shows the actual version. ([#13](https://github.com/FlanChanXwO/alonabot-plugin-rss/pull/13))
