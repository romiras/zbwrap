# zbwrap

`zbwrap` is a stateful, human-centric management layer for the **ZBackup** deduplicating backup tool.

ZBackup is excellent at deduplication and compression but lacks built-in management for repository locations, human-readable naming conventions, and metadata. `zbwrap` fills this gap by acting as an orchestration wrapper that adds a registry-based workflow, automatic naming, and metadata sidecars.

## Key Features

- **Centralized Registry**: Manage multiple ZBackup repositories using logical aliases.
- **Human-Centric Names**: Automatic enforced naming schema (`YYYY-MM-DD_HHMM-<suffix>.zbk`) for chronological sorting.
- **Metadata Sidecars**: Every backup is accompanied by a `.meta` JSON file containing MIME types, user descriptions, and success status.
- **Deep Inspection**: A `sync` command that can retroactively generate missing metadata and "deeply" sniff MIME types by restoring and probing archive headers.
- **Backup inventory**: An `inspect` command that walks a backups directory, runs `zbackup inspect deep` on each `.zbk` file, and reports listed bundle-file footprint plus the largest backups.
- **Multiple Output Modes**: Choose between human-readable text, machine-readable JSON, or silent output for automation.

## Prerequisites

- **Go**: Version 1.26 or higher.
- **ZBackup**: Must be installed and available in your `PATH` or configured in the registry.
- **file**: Used for robust MIME type detection.

## Installation

```bash
# Clone the repository
git clone https://github.com/romiras/zbwrap.git
cd zbwrap

# Build the binary
make build

# Optional: Move to your PATH
mv zbwrap /usr/local/bin/
```

## Quick Start

### 1. Register a Repository
Initialize or link an existing ZBackup repository:
```bash
zbwrap add my-backups /path/to/backup/repo
```

### 2. Configure ZBackup Path (Optional)
If `zbackup` is not in your standard PATH:
```bash
# Edit ~/.config/zbwrap/registry.json to set "zbackup_path"
```

### 3. Create a Backup
Pipe data directly to `zbwrap`:
```bash
tar -cf - /home/user/data | zbwrap backup my-backups --suffix monthly --description "January Full Backup"
```

### 4. List Backups
```bash
zbwrap info my-backups
```

### 5. Synchronize Metadata
If you have old backups created via raw `zbackup`:
```bash
zbwrap sync my-backups --deep
```

### 6. Inventory a backups tree
Walk nested `.zbk` files and summarize listed bundle files on disk (not unique chunks). Repository root is auto-detected from `bundles/` and `index/` unless you pass `--repo`:
```bash
zbwrap inspect /path/to/backup/repo/backups --non-encrypted
zbwrap inspect /path/to/backup/repo/backups -j
```

## Architecture

- **Registry**: Stored at `~/.config/zbwrap/registry.json`.
- **Sidecars**: Metadata is stored alongside backups as `<filename>.zbk.meta`.
- **Logic**: Built with a hexagonal (ports and adapters) architecture to separate core logic from the CLI and ZBackup execution.

## Configuration & Flag Handling

`zbwrap` distinguishes between **command-specific flags** and **global settings**.

### Global Flags
These flags are available for all commands and control the overall behavior of `zbwrap`:
- `--output <format>, -o <format>`: Sets the output format.
  - `text`: (Default) Human-readable, verbose output.
  - `json`: Machine-readable JSON output. Suppresses all other logging.
  - `silent`: No output unless an error occurs. Critical for scripting.

### Command-Specific Flags
These are CLI-level arguments applied to a single operation:
- `--suffix, --description`: Applied only to the current `backup` operation.
- `--deep`: Toggles expensive MIME-sniffing during `sync`.
- `--repo, --non-encrypted, --password-file, --json`: Applied to `inspect`. Unlike `backup`/`sync`, `inspect` takes a backups directory path and does not read encryption from the registry.

### Persistent Registry Settings
Stored in `~/.config/zbwrap/registry.json` and managed via `Viper`:
- `zbackup_path`: The absolute path to the `zbackup` binary.
- `encryption`: Configures global encryption settings (e.g., `password-file` and its path).
- `repositories`: A map of logical aliases to physical filesystem paths.

### Flag Translation
One of `zbwrap`'s primary roles is translating registry state into the appropriate flags for the underlying `zbackup` process. For example, if a `password-file` is configured in the registry, `zbwrap` automatically injects the `--password-file` flag into every `backup` or `restore` call, relieving the user from manual flag management.

## License

[MIT](LICENSE)
