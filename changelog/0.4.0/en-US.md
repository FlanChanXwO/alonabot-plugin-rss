# 0.4.0 - 2026-12-30

## Changed

- Turn off **Preview content** to send only the original link. A previous preview length of zero selects link-only delivery. Enabled previews show up to 400 characters.
- New subscriptions and new OPML imports default to public Telegraph pages for posts exceeding 400 characters or 10 media items. The account token is optional. Turn off this default before subscribing to private feeds. Existing subscriptions keep their settings. Use `/set` to change them individually.
- Network requests inherit the Core proxy by default. Choose a direct connection or enter a custom proxy URL. Existing proxy URLs remain active.
- RSS uses conversation permissions. If you relied on `allowed_users`, configure access in Core.
