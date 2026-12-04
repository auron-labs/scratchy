# Scratchy

![Scratchy. Your scratchpad, one hotkey away.](docs/readme-banner.jpg)

A native MyGo application with Onevra components and typed SQLite preferences.

Onevra is maintained in the framework module and uses its release version.
Import UI packages from `github.com/auron-labs/mygo-framework/v2/onevra/...`; see
[the Onevra guide](https://github.com/auron-labs/scratchy/blob/main/onevra/README.md).

Requires Go 1.27.3 and the native libraries required by MyGo for your platform.

MyGo MCP is included as a pinned dependency.

```sh
go mod download
go tool framework dev
go tool framework doctor
go tool framework build
```

`go tool framework` runs the framework CLI pinned in `go.mod` (a globally
installed `framework` works too, but may differ in version). It delegates to
the pinned `go tool mygo`. You can also use
`go run .`, `go tool mygo dev`, and `go tool mygo build` directly.
No JavaScript runtime or frontend is required.

```sh
go test ./...
CGO_ENABLED=0 go test ./...
go tool mygo vet .
golangci-lint run
```

`.github/workflows/ci.yml` runs these on Linux and Windows for every push and
pull request, and fails when `go tool mygo generate` would change a file.

Scratchy is a scratchpad that a global hotkey (`Cmd+L` on macOS, `Ctrl+L`
elsewhere, changeable in Settings) summons as a floating panel on the display
under the pointer. Clicking elsewhere or pressing Esc hides it. It has no Dock icon;
the tray icon opens it and quits the app.

Notes live in tabs (`Cmd/Ctrl+T` new, `Cmd/Ctrl+W` close, `Ctrl+Tab` next).
Every edit, tab change and setting is saved as you go in the SQLite settings
store (`app.db`), under `~/Library/Application Support/scratchy` on macOS,
`%AppData%` on Windows and `$XDG_CONFIG_HOME` (usually `~/.config`) on Linux, so
a restart restores tabs, text and the active tab. `Cmd/Ctrl+S` saves a tab to a
file. Run with `-data-dir DIR` to use another directory. `preferences.go`
defines the typed settings keys.

## Inspect and interact through MCP

Start the headless UI harness instead of a desktop window:

```sh
go run . -mcp 127.0.0.1:8080
```

Connect an MCP client using Streamable HTTP to `http://127.0.0.1:8080/mcp`.
Ask it to list sessions, inspect the view, click **New tab**,
and capture a screenshot. The harness reuses the application's view and Onevra
theme with fresh in-memory state. It never loads or saves your preferences.
Stop it with Ctrl+C; restart it to reset the fixture.

The listener requires an explicit loopback IP and port. It has no authentication;
keep it local and use test state and services when extending `nativeFixture` in
`mcp.go`. Headless fixtures cannot control a running desktop window, OS dialogs,
or webviews. See the [MyGo MCP agent guide](https://github.com/auron-labs/scratchy/blob/main/mygomcp/docs/AGENT_GUIDE.md)
for tool inputs and observation rules.

User-visible strings live in `locales/en.json`; views call the generated
`locales` functions, and `go tool mygo generate` (run by `go tool framework dev` and
`go tool framework build`) refreshes `locales/catalog_gen.go`. To add a language, copy
`en.json` to `<tag>.json` and translate it.

Signed updates are off until `mygo.json` has an `updates` section (public key and
release location); then the app checks once at launch and offers **Install
update** when a newer version exists. Keep the private signing key out of the
repository. `profiles/` keeps one SQLite file per named profile.

Set `SENTRY_DSN` to send unexpected errors and panics to Sentry; without it
nothing is initialised or sent. The home directory is replaced with `~` in
error text.

## Tasks

`mise run setup` downloads the Go modules and installs the Git hooks.
`mise run check` runs every lint and format check, and `mise run fix` applies
the automatic fixes.

`mise run dev` runs the app with live reload, `mise run test` runs the tests
against an empty home directory, `mise run dist` packages the app for this
machine, and `mise run install` installs it. On macOS `dev` and `dist` sign
with your Apple Development identity so the app keeps its permissions between
builds; set `SCRATCHY_SIGN_IDENTITY` to a certificate hash to choose one.
