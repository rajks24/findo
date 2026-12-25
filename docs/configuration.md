# Configuration and backups

[README](../README.md) · [Workbench guide](workbench.md) · [CLI reference](cli.md) · [Shell setup](shell-setup.md)

## Where findo stores data

| Item | Default | Override |
| --- | --- | --- |
| Entries | `~/.config/findo/commands.toml` | `FINDO_FILE` |
| Settings | `~/.config/findo/config.toml` | `FINDO_CONFIG` |
| Automatic backup destination | `backups/` beside the active library | Supply a path to `findo backup` |

With an absolute `XDG_CONFIG_HOME`, the two default files live under `$XDG_CONFIG_HOME/findo/`. `findo config --path` shows the effective settings path. To try features against a separate library, set both overrides. Because they’re independent, changing the library path alone still uses your usual preferences.

```sh
mkdir -p "$HOME/findo-sandbox"
export FINDO_FILE="$HOME/findo-sandbox/commands.toml"
export FINDO_CONFIG="$HOME/findo-sandbox/config.toml"
findo ui
```

The library and settings are plain TOML. findo rewrites a file when saving changes, so comments or custom formatting may be lost. The files contain the values you save, including command arguments, in plain text.

## Settings and sorting

Press **s** in the Workbench. Use **↑/↓** to select a setting, **←/→** to change it, and **Ctrl+S** to save. **Esc** discards the changes. Press **R** from the library to reload changes written by another session. A different startup tab takes effect on the next launch.

![The Settings page with sort order, pinned-first preference, and startup tab](images/settings.png)

```sh
findo config
findo config --path
findo config --sort modified --pinned-first=true --start-tab commands
findo list --type note --sort name
```

| TOML key | CLI flag | Default | Effect |
| --- | --- | --- | --- |
| `sort` | `--sort` | `newest` | Shared sort order for all Workbench tabs and `findo list` |
| `pinned_first` | `--pinned-first=true` or `--pinned-first=false` | `false` | Group pinned entries first in the All tab |
| `start_tab` | `--start-tab` | `all` | Open `all`, `pinned`, `commands`, `partials`, `snippets`, `notes`, or `aliases` |

A missing settings file uses defaults. The first save creates it. This is the default content if you want to configure the file by hand.

```toml
sort = "newest"
pinned_first = false
start_tab = "all"
```

| Sort value | Order |
| --- | --- |
| `newest` | Most recently created first |
| `oldest` | Earliest creation date first |
| `modified` | Most recent change first, using creation time for unedited entries |
| `name` | Alphabetical by name, ignoring case |
| `library` | Saved file order |

Date sorts place undated entries after dated entries and use library position to break ties. Workbench text search ranks by relevance first and uses the configured order for ties. A one-off `findo list --sort` leaves the saved preference alone. Sorting leaves both CLI and per-type entry numbers attached to the same entries.

## Create a backup

```sh
findo backup
findo backup ./library-backup.toml
findo backup ./shell-entries.toml --type cmd,partial
```

Use comma-separated types or repeat `--type`. With no type filter, findo backs up all five types. With no destination, it creates a timestamped TOML file under `backups/`. Every backup is a new owner-accessible file. A destination that already exists is left intact.

The snapshot includes field values and known timestamps. Multiline content is readable in the file. TOML escapes preserve details such as CRLF, quotes, tabs, and trailing whitespace. A backup covers **entries**. To move preferences too, copy the separate file reported by `findo config --path`.

```mermaid
flowchart LR
  A["Active library"] --> B["findo backup"]
  B --> C["Editable TOML snapshot"]
  C --> D["findo restore --dry-run"]
  C --> E["findo restore"]
  E --> F["Destination library"]
  F --> G["Workbench R reloads entries"]
```

## Restore all entries or a selected type

| Goal | Command |
| --- | --- |
| Validate and preview a merge | `findo restore ./library-backup.toml --dry-run` |
| Add missing entries from the snapshot | `findo restore ./library-backup.toml` |
| Merge only notes | `findo restore ./library-backup.toml --type note` |
| Preview an exact replacement of notes | `findo restore ./library-backup.toml --type note --replace --dry-run` |
| Apply the exact replacement of notes | `findo restore ./library-backup.toml --type note --replace` |

**Merge is the default.** It adds missing entries by name, skips identical entries, and rejects same-name differences before saving any changes. To keep both versions, give the incoming entry a different name in the backup.

**Replacement makes the selected types match the snapshot.** It can add, update, and remove entries. With no `--type`, replacement applies to the types declared in the backup. For example, restoring a commands-only backup with `--replace` replaces commands and leaves notes, snippets, partials, and aliases intact. An empty snapshot for a selected type removes that type's existing entries during replacement. Entries outside the scope keep their data and relative order. A name collision with an entry outside the scope still prevents the restore.

Preview with `--dry-run` first. Restore validates the file and saves changes as one library update. It preserves stored content and recorded timestamps. Use **R** to reload an already-open Workbench. To load any restored aliases into a new zsh session, start a new terminal with the integration enabled.

## Edit a backup or move to another machine

To append an entry, keep the backup header and add a new `[[entries]]` block. The `type` must be listed in the backup’s `types` field. Use a unique name. For an empty backup, remove `entries = []` before adding the first block. Hand-added entries can omit timestamps.

```toml
[[entries]]
name = "before-release"
type = "note"
command = """
## Before release
- Run tests
- Review release notes
"""
description = "Release checklist"
tags = ["release"]
pinned = true
```

For migration, create a full backup on the old machine and copy it to the new machine. Install findo there, check the destination with `FINDO_FILE` or use the default library, then run a dry run followed by restore. If the destination has an existing library, back it up before choosing a replacement. Commands still depend on the shell, tools, paths, and environment available on the new machine.
