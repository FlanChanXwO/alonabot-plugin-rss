# Develop the RSS plugin

[简体中文](development.zh-CN.md)

Use asdf-managed Go 1.27.3 or a compatible version. See [architecture](../ARCHITECTURE.md) for ownership and imports. Template identity renaming is complete.

## Clone and shared skills

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rss.git
cd alonabot-plugin-rss
```

For an existing checkout, run `git submodule update --init --recursive`. Shared skills live in the `.shared/plugin-template` Git submodule; `.agents/skills` is a relative symlink to its skills directory. RSS records a template commit, while the personal template repository owns skill maintenance.

To update, run `git submodule update --remote .shared/plugin-template`, review the changes and commit the updated submodule reference. CI initializes submodules during checkout. Git must support symlinks; enable symbolic-link support on Windows.

## Run directly or embed the plugin

From the repository root, run `go run ./cmd/alonabot-plugin-rss`, enter `/ping` and press Ctrl-C to stop. The console uses the `data/` directory by default.

Import `github.com/FlanChanXwO/alonabot-plugin-rss` in a Go host and start Core with `embedded.New().Plugin(plugin.New()).Start(ctx)`. Cancel the context and call `Wait()` on the returned Core to stop it.

`New()` uses `component.FromFS` to load the embedded manifest, configuration schema and translations. CLI-injected project resources take precedence. `alonabot pack` generates its own component process entry point. Commands with optional scalar arguments specify their names with `.Args("tail")` so plain Go builds retain the same usage.

## Build a matching CLI

Run from the plugin root:

```fish
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

Use the same SDK and Go toolchain for the CLI and plugin to avoid export-data generator incompatibilities. CI and release builds use `@upgrade` to pick up newer SDK versions while keeping the version in `go.mod` as the minimum.

## Verify

```fish
go build ./...
go vet ./...
go test ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

`plugin_test.go` uses `plugintest.New(t).Plugin(p).Config(p, config).Start()` to exercise subscriptions, buttons, isolation, refresh, GIF uploads and OPML export with Core, SQLite and a test Adapter. Keep narrow regressions in ignored *_local_test.go files and avoid production exports for testing. Report simulated and real Telegram checks separately. See [releasing](releasing.md) for five-platform builds and packages.

## Diagnose

1. /check shows source IDs, successful fetch times, fetch errors and unresolved delivery.
2. Correlate source_id, subscription_id and entry_id with fetch, media preparation and send stages.
3. Reproduce with local HTTP fixtures and isolated test data.
4. Inspect destination messages before handling unresolved delivery; preserve confirmed steps and receipts.

Integration/local regressions and review check baselines, target isolation and partial success. Compilation and review check import boundaries; CI has no additional architecture scanner. Update architecture with boundary changes and usage/translations with behavior changes.

Fresh agents start at AGENTS.md, follow this guide and architecture, then locate registration and the relevant handler. Shared skills are read through the local symlinked directory; local rules provide this repository's actual paths and commands. Link checks prove navigation only; fresh-session agent behavior needs its own observed trial.
