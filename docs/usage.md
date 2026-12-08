# Subscribe to RSS feeds

[简体中文](usage.zh-CN.md)

Send `/sub https://example.com/feed.xml` in a configured AlonaBot conversation. Existing entries establish the initial baseline; later entries are delivered. Use /list for IDs and /set for settings.

## Commands

| Command | Action |
| --- | --- |
| /sub URL | Subscribe; duplicates return the existing ID |
| /unsub [ID or URL] | Unsubscribe; omit the argument for selection buttons |
| /list | List this target's subscriptions |
| /set [ID] | Tags, pause and Telegraph settings |
| /check | Last fetch, source errors and unresolved delivery |
| /setfeedtag ID [tags...] | Up to three tags; omit tags to clear |
| /setinterval minutes IDs... | Positive integer refresh/delivery interval |
| /activeall, /pauseall | Resume or pause this target's subscriptions |
| /unsuball | Confirm or cancel removing all subscriptions |
| /import, /export | OPML upload instructions and export |
| /help, /start, /version, /ping | Help, entry, version and liveness |

Append a Telegram numeric channel ID, such as -1001234567890, to manage a channel. The current Adapter lookup action requires a numeric ID; @channel username resolution awaits framework support. The actor must administer that channel, and the bot needs lookup and sending permissions. File captions may also specify the numeric channel ID. Private chats manage their own subscriptions; groups and channels require administrator permission. Buttons recheck authorization on every click.

Instances, conversations and topics have independent settings and may share a feed. Pending deliveries from before a pause are retained; entries discovered during the pause are skipped. Shared feeds use the shortest requested interval; each subscription delivers a batch on its own cadence.

## Upgrade from Core v0.5.0 development

Subscriptions saved while developing against Core v0.5.0 use old session addresses. Delivery may continue when an old address fits the new format and names the same instance. OPML preserves feed URLs. Tags, pause state, per-subscription settings and delivery progress need a fresh start.

1. Before upgrading Core, run `/export` for each subscribed target and save its `subscriptions.opml`. When a target has no export, including Telegram channels whose old lookup fails, keep the database and use the offline steps below. Confirm each OPML file contains the expected feeds before cleaning up any RSS data.
2. After upgrading Core, reset the old data before installing, enabling or starting the updated RSS plugin.
   - **Archive installation.** Run `alonabot uninstall alonabot-plugin-rss --purge-data` to review the affected data. Repeat with `--yes`, then run `alonabot install <new-archive> --yes`. Run `alonabot enable alonabot-plugin-rss` if the plugin is disabled. Use the same Core data directory for all commands.
   - **Source run.** Stop Core and move `plugins/alonabot-plugin-rss/dev.sqlite` and any accompanying `-wal` and `-shm` files out of the Core data directory. Keep `config.json` in place, then restart with the updated source.
3. Upload each `.opml` file in its destination conversation or topic. For a Telegram channel, put the numeric channel ID in the file caption. `/import` shows the upload instructions. Use `/list` to confirm the new subscriptions.

### Export OPML from a database backup

Stop the old Core and copy the RSS SQLite database and any accompanying `-wal` and `-shm` files together. Use `plugins/alonabot-plugin-rss/dev.sqlite` in the Core data directory for a source run, or `plugins/alonabot-plugin-rss/generations/<active-generation>/db.sqlite` for an archive installation. Keep the backup until the new subscriptions are confirmed.

Fill in the backup path and run the rest of the block as shown to list targets. Then uncomment the second `set -l target` line, enter the exact `instance`, full `session` including any `#topic` suffix, and a new output filename. Run the block again. The OPML uses feed URLs as labels. Compare the exported feed count with the `feeds` column and check the `xmlUrl` values before proceeding.

```fish
set -l database "/path/to/backup/dev.sqlite"
set -l target
# set -l target "test" "telegram:-1001234567890" "subscriptions-channel.opml"

uv run --no-project python -c '
from contextlib import closing
from pathlib import Path
import sqlite3
import sys
import xml.etree.ElementTree as xml

database, *target = sys.argv[1:]
uri = Path(database).resolve().as_uri() + "?mode=ro"
with closing(sqlite3.connect(uri, uri=True)) as db:
    if not target:
        print("instance\tsession\tfeeds")
        for instance, session, feeds in db.execute("""
            SELECT instance, session, COUNT(*)
            FROM subscriptions
            GROUP BY instance, session
            ORDER BY instance, session
        """):
            print(f"{instance}\t{session}\t{feeds}")
        sys.exit(0)

    instance, session, output = target
    rows = db.execute("""
        SELECT source.url
        FROM subscriptions AS sub
        LEFT JOIN sources AS source ON source.id = sub.source_id
        WHERE sub.instance = ? AND sub.session = ?
        ORDER BY sub.id
    """, (instance, session)).fetchall()
if not rows or any(not url for (url,) in rows):
    raise SystemExit("No subscriptions for this target, or a source URL is missing")

root = xml.Element("opml", version="2.0")
body = xml.SubElement(root, "body")
for (url,) in rows:
    xml.SubElement(body, "outline", type="rss", text=url, xmlUrl=url)
with Path(output).open("xb") as file:
    xml.ElementTree(root).write(file, encoding="utf-8", xml_declaration=True)
print(f"Exported {len(rows)} feeds to {output}")
' "$database" $target
```

## Configuration

Edit plugin configuration in Core, or the plugin config.json under the ignored development data directory. The [schema](../plugin_config_schema.json) is authoritative.

| Field | Default and purpose |
| --- | --- |
| refresh_minutes | 10, default refresh/delivery interval |
| preview_characters | 400; zero disables previews |
| message_template | Empty selects the built-in template |
| message_format | html or markdown |
| user_agent | AlonaBot-RSS/0.1.0 |
| proxy_url | Optional HTTP, HTTPS or SOCKS5 proxy |
| allowed_users | Empty permits users with target permissions; accepts platform IDs or telegram:userID |
| telegraph_token | Optional secret for an existing account |
| telegraph_account | Empty disables account creation; otherwise a short name for a persisted account |
| telegraph_author_name, telegraph_author_url | Reading-page author |

RSS and media requests use the host network, including private RSSHub and intranet feeds. Restrict allowed_users for shared deployments. Keep credentials in configuration; avoid posting token-bearing URLs, errors or exports in public chats.

## Templates and media

Go text/template fields: SourceTitle, ContentTitle, RawLink, PreviewText, Tags, TelegraphURL and EnableTelegraph. Values are escaped for the selected format. Invalid templates prevent activation.

```html
<b>{{.SourceTitle}}</b>
<a href="{{.RawLink}}">{{.ContentTitle}}</a>
{{.PreviewText}}
{{.Tags}}
```

GIF content is checked and uploaded through the framework. Consecutive images/videos form albums of at most ten; GIFs and audio files are separate. Each entry processes at most forty media URLs. MP4 animations are videos; audio uses files and notifications follow framework defaults.

Framework captions are plain text and retain actual article/reading URLs. Longer content uses a separate rich-text message. Telegraph creates reading pages for long articles and hosts galleries over ten media items. Downloads retain the 48 MiB limit and 45-second request budget, subject to the framework Context deadline.

## Inspect delivery

Fetch failures update status/logs without posting chat errors; later due polls probe again. Explicit media failures preserve other media and the original article. Accepted album segments are excluded from fallback sends.

If /check reports an unresolved delivery, inspect the destination first: a network failure or process interruption can follow platform acceptance. That step stops automatic resending. After inspection, adjust or recreate the subscription; recreation establishes a new baseline. OPML transfers feed lists. Migration from an old flowerss database remains a separate manual operation.
