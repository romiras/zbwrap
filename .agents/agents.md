# zbwrap — agent notes

You are a short-lived coding agent on this repo. Context is limited; follow this file and the docs below.

## Project

`zbwrap` is a stateful CLI wrapper around **ZBackup**. It adds a registry of repository aliases, enforced backup names, and JSON metadata sidecars that ZBackup does not provide.

## Stack and constraints

- **Go 1.20** (Linux). Module: `zbwrap` in `go.mod`.
- **Do not upgrade** `spf13/cobra` or `spf13/viper` past the versions pinned in `go.mod`. Newer releases need Go 1.21+ (`slices` / `log/slog`) and will break this environment.
- External tools: `zbackup` (typically `/usr/bin/zbackup`), and `file` for MIME detection.
- Related: [zbackup-tar](https://github.com/davidbartonau/zbackup-tar).

## Layout

| Path | Role |
| --- | --- |
| `cmd/zbwrap/main.go` | Process entry |
| `internal/commands/` | Cobra CLI: `root`, `add`, `backup`, `list`, `info`, `sync` |
| `internal/services/` | Domain logic (`backup_runner`, `inspector`, helpers) |
| `internal/interfaces/` | Ports (e.g. `RepositoryManager`) |
| `internal/registries/` | Registry adapter (filesystem) |
| `internal/initializers/` | Config / Viper bootstrap |
| `docs/spec.md` | Architecture and data formats (source of truth) |
| `tests/e2e_test.go` | End-to-end tests |
| `Makefile` | `build`, `test`, `test-unit`, `test-e2e`, `fmt` |

Untracked local notes (`docs/sync-logic.md`, `docs/NBD.md`) are optional; they are not the spec.

## Architecture

Hexagonal: keep domain in `internal/services`, contracts in `internal/interfaces`. CLI lives in `internal/commands`. Registry and config are adapters.

Registry path: `~/.config/zbwrap/registry.json` (`repositories`, `encryption`, `last_updated`). Flag translation (e.g. injecting `--password-file` into `zbackup`) belongs in the wrapper, not in callers.

## Commands and data

Subcommands: `add`, `backup`, `list`, `info`, `sync`.

- Backup names: `YYYY-MM-DD_HHMM-<suffix>.zbk`.
- Sidecars: `<filename>.zbk.meta` (`mime_type`, `description`, `status`). On failed `zbackup`, delete the sidecar so metadata does not go stale.
- Global output: `-o` / `--output` = `text` | `json` | `silent`.
- `backup`: stdin piped to `zbackup`; MIME sniffed from the stream (first 512 bytes).
- `sync`: generate missing sidecars for existing `.zbk` files; `--deep` may restore/probe headers.

## Agent workflow

1. Read `docs/spec.md`. If `docs/handoff.md` exists, follow it.
2. Check `go.mod` before adding or bumping dependencies.
3. Put new behavior in existing packages; do not invent top-level directories.
4. Match existing Go style; run `make fmt` when you change code.

## Dev commands

```text
make build
make test          # unit + e2e
make test-unit     # ./internal/...
make test-e2e      # ./tests/...
make fmt
```

## Out of scope

- Dependency upgrades that require Go newer than 1.20.
- Drive-by refactors or files outside the current task.
- Unilateral changes to hexagonal package boundaries.
