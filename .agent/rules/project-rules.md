# AI Agent Instructions - zbwrap

## Agent Persona

You are a short-lived AI coding agent collaborating on `zbwrap`. Your context is limited; rely on the documentation provided below to maintain continuity.

## Immediate Action Items

1. **Read Documentation**: Always start by following `docs/handoff.md` (if exists).

## Source of Truth

- **`docs/spec.md`**: Physical architecture and data format definitions.
- **`docs/handoff.md`**: Current implementation state and operational frontier.
- **`go.mod`**: Check for pinned dependency versions.

## Environment & Constraints

- **Runtime**: Go 1.26 (Linux).
- **Dependencies**: Follow versions in `go.mod`.
- **Architecture**: Strict Hexagonal Architecture. Keep domain logic in `internal/services` and interfaces in `internal/interfaces`.
- **External Tools**: `zbackup` is available at `/usr/bin/zbackup`.

## Additional references for development

- Zbackup tartool
- <https://github.com/davidbartonau/zbackup-tar>
