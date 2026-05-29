# anytype-tui Quickstart

A terminal UI for [Anytype](https://anytype.io) built with Bubble Tea and gRPC.

## Prerequisites

- Go 1.22+
- Anytype desktop app installed (provides the `anytypeHelper` daemon binary)

The daemon binary is expected at:
```
/opt/Anytype/resources/app.asar.unpacked/dist/anytypeHelper
```

## Build & Run

```bash
# Build
go build ./...

# Run (uses default port 31009 and bundled daemon path)
go run ./main.go

# Custom port or daemon path
go run ./main.go --port 31009 --daemon-path /path/to/anytypeHelper
```

Or use Make:

```bash
make build
make run
```

## First Launch

1. anytype-tui starts `anytypeHelper` automatically if the daemon is not running.
2. On first run you will be prompted to authenticate:
   - **LocalLink** — answer the challenge shown in the Anytype desktop app.
   - **Mnemonic** — enter your 12-word recovery phrase.
3. On success, your session key is saved to `~/.config/anytype-tui/config.json` and reused on future launches.

## Navigation

| Key | Action |
|-----|--------|
| `↑` / `↓` | Move selection |
| `Enter` | Open / drill in |
| `Esc` / `Backspace` | Go back |
| `Tab` | Switch panels |
| `/` | Search |
| `?` | Toggle help |
| `q` / `Ctrl+C` | Quit |

## Config File

`~/.config/anytype-tui/config.json` — created automatically. Fields:

| Field | Description |
|-------|-------------|
| `app_key` | Persistent auth credential (set after first login) |
| `last_account_id` | Last used account |
| `daemon_port` | Override default port (31009) |

## Development

```bash
make test    # go test ./...
make lint    # go vet ./...
make gen-proto  # regenerate gRPC stubs (requires protoc)
```

Proto sources live in `proto/`; generated code lands in `gen/`.
