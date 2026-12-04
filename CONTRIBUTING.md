# Contributing to Scratchy

Scratchy is a Go desktop app built with [MyGo](https://github.com/egoist/mygo)
and the [MyGo framework](https://github.com/auron-labs/mygo-framework). Its UI
is native, drawn in Go: there is no web frontend or JavaScript toolchain.

## Set up

You need [mise](https://mise.jdx.dev), which installs the pinned Go version and
the lint tools from `mise.toml`.

```sh
git clone https://github.com/auron-labs/scratchy.git
cd scratchy
mise install
mise run setup
```

`mise run setup` downloads the Go modules and installs the Git hooks, which
format and lint staged files and check that commit messages follow
[Conventional Commits](https://www.conventionalcommits.org).

Check that your machine can build MyGo apps:

```sh
go tool framework doctor
```

## Run from source

```sh
mise run dev
```

This builds the app and restarts it when you change a file. On macOS it is
signed with your Apple Development certificate, if you have one, so macOS
doesn't ask for permissions again after each rebuild.

Your development copy uses the same notes as an installed Scratchy. To keep
them apart, run with another data directory:

```sh
go run . -data-dir /tmp/scratchy-dev
```

## Test and lint

```sh
mise run test    # all tests, against an empty home directory
mise run check   # every lint and format check
mise run fix     # apply automatic fixes
```

The tests run headless and never open a window. CI runs them on Linux and
Windows for every push and pull request, along with `golangci-lint` and
`go tool mygo vet .`.

## Change UI text

User-facing strings live in `locales/en.json`. After editing it, regenerate
the typed accessors in `locales/catalog_gen.go`:

```sh
go tool mygo generate
```

CI fails if the generated files are out of date.

## Inspect the UI without a window

`-mcp` serves a headless copy of the panel over the
[Model Context Protocol](https://modelcontextprotocol.io), for driving and
screenshotting the UI from an MCP client. It never touches your notes.

```sh
go run . -mcp 127.0.0.1:8765
```

## Build and install locally

```sh
mise run dist      # package for this machine into build/<os>-<arch>/
mise run install   # package, then install it for your user
```

On macOS, `mise run install` replaces `/Applications/Scratchy.app`. Set
`SCRATCHY_APP_DIR` to install somewhere else.

## Pull requests

- Use Conventional Commit messages: `feat:` for something users will notice,
  `fix:` for a bug fix, and `chore:`, `docs:`, `test:` or `refactor:` for
  everything else. The release notes are written from them.
- Run `mise run test` and `mise run check` before you push.

## Releases

Releases are made by [release-please](https://github.com/googleapis/release-please)
through the shared [release-actions](https://github.com/auron-labs/release-actions)
workflow.

1. Each push to `main` updates an open release pull request. It bumps the
   version in `mygo.json` and adds the new commits to `CHANGELOG.md`.
2. Merging that pull request tags the version and creates a draft GitHub
   release.
3. The workflow builds Scratchy for macOS, Windows and Linux and uploads the
   installers, install scripts and signed update files to the draft.
4. Once every build succeeds, the release is published, and installed copies
   of Scratchy see the update.

If a build fails, the release stays a draft. Re-run the failed jobs from the
Actions tab to finish it.

### One-time setup

The release workflow needs these repository secrets:

| Secret | Required | Purpose |
|---|---|---|
| `MYGO_UPDATER_PRIVATE_KEY` | Yes | Signs updates. Installed apps only accept updates signed with it. |
| `SENTRY_DSN` | No | Builds error reporting into the app. Without it, no error reports are sent. |

Create the update signing key pair once, with:

```sh
go tool mygo keygen
```

Put the contents of `mygo-update.pub` in `updates.publicKey` in `mygo.json`,
and store `mygo-update.key` as the `MYGO_UPDATER_PRIVATE_KEY` secret and in a
password manager. Never commit the private key. If it is lost, installed copies
can no longer update; if it leaks, anyone can publish an update to them.

In the repository's **Settings > Actions > General**, allow GitHub Actions to
create pull requests, so release-please can open the release pull request.
Pull requests opened that way don't trigger CI. To run CI on the release pull
request, add `APP_ID` and `APP_PRIVATE_KEY` for a GitHub App, or a
`RELEASE_PLEASE_PAT`, and pass them under `secrets:` in
`.github/workflows/release.yml`, as described in
[release-actions](https://github.com/auron-labs/release-actions#release-please-authentication).

macOS builds are not signed with a Developer ID or notarized, so Gatekeeper
blocks the downloaded `.dmg`. The install script is unaffected, because
`curl` doesn't mark downloads as quarantined.
