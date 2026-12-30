# 0.5.0 - 2026-12-30

## Added

- RSS now cleans up history automatically. A successful refresh removes an entry after seven days of absence once all subscriptions have processed or skipped it. Returning before cleanup resets the timer. Returning after cleanup triggers a new delivery.
- RSS keeps the backlog from before a pause, unfinished albums and deliveries awaiting confirmation. Removing the last subscription deletes the feed and its history.

## Upgrade notes

- The upgrade removes feeds with no subscribers or pending deliveries, along with their history. Back up the plugin database first if you need those records. For other feeds, the first successful refresh after the upgrade starts tracking absent entries.
