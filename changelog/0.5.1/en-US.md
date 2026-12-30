# 0.5.1 - 2026-12-30

## Fixed

- Fixed enabled Telegraph subscriptions being blocked by an incorrect migration state. New and existing enabled subscriptions now publish Telegraph reading pages when the configured threshold is met, with the existing media fallback on failure.
- RSS continues to send only image, animation, video, audio and file segments. The plugin does not create sticker messages.
