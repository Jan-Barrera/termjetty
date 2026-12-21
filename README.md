# <img src="icon.png" width="80" height="80" alt="" /> TermJetty

An SSH terminal manager built with **Go**, **Wails v3**, **React/TypeScript**, and **xterm.js**.

## Features (MVP)

- Save SSH hosts and credentials
- Search and connect to saved SSH hosts
- Tabbed SSH sessions (independent PTY per tab)
- Strict SSH host key verification with trust UI
- Password, private key, and SSH-agent authentication

## Prerequisites

- Go 1.23+
- Node.js 18+
- Xcode Command Line Tools
- [Wails v3 CLI](https://v3.wails.io/getting-started/installation)

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

## Development

```bash
make deps      # first time
make dev       # hot reload
```

## Build

```bash
make build     # bin/TermJetty.app
make run       # build and open the app
```

See `make help` for all targets.

The app bundle is written to `bin/TermJetty.app`.

## Releases

1. Bump the version everywhere (or run `./build/scripts/set-version.sh 0.0.2`).
2. Commit and push to `main`.
3. Tag and push:

```bash
git tag v0.0.2
git push origin v0.0.2
```

The [Release](.github/workflows/release.yml) workflow builds `TermJetty.app`, zips it for the runner architecture, and publishes a GitHub Release for that tag.

You can also run **Release** manually from the Actions tab and pass the same semver (it must match `internal/version/version.go`).

## Keyboard shortcuts

| Shortcut | Action |
|----------|--------|
| ⌘N | Add host |
| ⌘W | Close current tab |
| ⌘F | Focus host search |

Remote shell shortcuts (Ctrl+C, Ctrl+D, etc.) are sent to the active SSH session.

## Security model

- No secrets in SQLite; only opaque Keychain references.
- `known_hosts` at `~/Library/Application Support/TermJetty/known_hosts` (mode 0600).
- Unknown or changed host keys require explicit user approval.