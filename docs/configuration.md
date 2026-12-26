# Configuration and backups

[README](../README.md) · [Workbench guide](workbench.md) · [CLI reference](cli.md) · [Shell setup](shell-setup.md)

## Where findo stores data

| Item | Default | Override |
| --- | --- | --- |
| Entries | `~/.config/findo/commands.toml` | `--library-path` or `FINDO_FILE` |
| Preferences | `~/.config/findo/config.toml` | `--preferences-path` or `FINDO_CONFIG` |
| Backup destination | `backups/` beside the active library | Set `--backup-dir` or supply a path for a single backup |

Run `findo config --paths` to see all three active paths. `findo config` shows them below the settings, and `findo config --path` prints just the preferences file path. In the Workbench, press **s** for Settings and then **F3** for Storage paths.

With an absolute `XDG_CONFIG_HOME`, the default files live under `$XDG_CONFIG_HOME/findo/`. The saved library and preferences defaults are stored in `locations.toml` in that configuration directory. To try features against a separate library, set both environment overrides. Changing the library path alone still uses your usual preferences.

```sh
mkdir -p "$HOME/findo-sandbox"
export FINDO_FILE="$HOME/findo-sandbox/commands.toml"
export FINDO_CONFIG="$HOME/findo-sandbox/config.toml"
findo ui
```

The library and settings are plain TOML. findo rewrites a file when saving changes, so comments or custom formatting may be lost. The files contain the values you save, including command arguments, in plain text.

## Change storage locations

```sh
findo config --paths
findo config --library-path "$HOME/findo-data/commands.toml" --preferences-path "$HOME/findo-data/config.toml"
findo config --backup-dir "$HOME/findo-backups"
```

**Before switching paths, make a backup or copy the files you want to keep using to the new locations.** findo leaves the existing files in place. A missing library starts empty, a missing preferences file uses built-in settings, and an empty backup folder lists no snapshots. If the backup folder is set to its default, it follows the active library. A custom backup folder is stored in the active preferences file.

In **Settings → F3 Storage paths**, enter absolute file paths and press **Ctrl+S**. Quit and reopen the Workbench to switch files. Change the **Backup folder** field on the main Settings page. To reset a path, clear the field or pass an empty value to the corresponding CLI flag. `FINDO_FILE` and `FINDO_CONFIG` take precedence over saved defaults, and **Storage paths** identifies overrides when they are set.

In integrated zsh, changing the library with `findo config --library-path` also refreshes findo-managed aliases in the current shell.

## Settings and sorting

Press **s** in the Workbench. Use **↑/↓** to select a setting, **←/→** to change it, and **Ctrl+S** to save. **Esc** discards the changes. Press **R** from the library to reload changes written by another session. A different startup tab takes effect on the next launch.

![The Settings page showing sorting, startup tab, prompt review, history height, and backup folder](images/settings.png)

```sh
findo config
findo config --path
findo config --sort modified --pinned-first=true --start-tab commands
findo config --history-height quarter
findo config --confirm-prompt=false
findo config --confirm-prompt=true
findo list --type note --sort name
```

| TOML key | CLI flag | Default | Effect |
| --- | --- | --- | --- |
| `sort` | `--sort` | `newest` | Shared sort order for all Workbench tabs and `findo list` |
| `pinned_first` | `--pinned-first=true` or `--pinned-first=false` | `false` | Group pinned entries first in the All tab |
| `start_tab` | `--start-tab` | `all` | Open `all`, `pinned`, `commands`, `partials`, `snippets`, `notes`, or `aliases` |
| `backup_dir` | `--backup-dir` | Empty | Use an absolute backup folder path. An empty value uses `backups/` beside the active library |
| `history_height` | `--history-height` | `half` | Set the history picker to `quarter`, `half`, `three-quarter`, or `full` |
| `confirm_prompt` | `--confirm-prompt=true` or `--confirm-prompt=false` | `true` | Review the selected entry before sending it to the shell prompt. The entry’s **Confirm run** value determines the send key |

A missing settings file uses defaults. The first save creates it. This is the default content if you want to configure the file by hand.

```toml
sort = "newest"
pinned_first = false
start_tab = "all"
backup_dir = ""
history_height = "half"
confirm_prompt = true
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
findo backup all
findo backup all ./library-backup.toml
findo backup type note
findo backup type cmd partial
findo backup type cmd,partial --output ./shell-entries-backup.toml
findo backup type snippet -o ./snippets-backup.toml
```

Press **Tab** after `findo backup ` to choose a subcommand and after `findo backup type ` to choose an entry type. The shorter `findo backup` and the `findo backup [file] --type cmd,partial` form also work. On the base command and on restore, you can repeat the flag as in `--type cmd --type partial`. Backups with no destination go to the active backup folder and include their scope in the filename, such as `findo-all-<timestamp>.toml` or `findo-cmd-partial-<timestamp>.toml`. Every backup is a new owner-accessible file. A destination that already exists is left intact.

The snapshot includes field values and known timestamps. Multiline content is readable in the file. TOML escapes preserve details such as CRLF, quotes, tabs, and trailing whitespace. A backup covers **entries**. To move preferences too, copy the separate file reported by `findo config --path`.

### Find and manage saved backups

```sh
findo backup list
findo backup path
findo config --backup-dir "$HOME/Documents/findo backups"
findo config --backup-dir=""
```

On macOS and Linux the default is `~/.config/findo/backups/` when the library uses its standard path. With `FINDO_FILE` or an absolute `XDG_CONFIG_HOME`, the default folder follows the active library. To change it from the Workbench, press **s**, select **Backup folder**, type an absolute path, and press **Ctrl+S**. Clear the field to reset it. Changing the setting leaves existing backups at their original paths.

`findo backup list` lists valid TOML backups in the active folder, including files created before filenames included the scope. It shows the file modification time, backed-up types, entry count, and full path. Copy the path into `findo restore "<path>"`. You can also move the file or restore from any other directory. To remove a saved backup from the active folder, use `findo backup delete "<filename-or-path>"`.

```mermaid
flowchart LR
  A["Active library"] --> B["Back up all entries or selected types"]
  B --> C["TOML snapshot"]
  C --> D["Preview restore with --dry-run"]
  D --> E["Merge entries or replace the selected types"]
  E --> F["Destination library"]
```

## Restore all entries or a selected type

| Goal | Command |
| --- | --- |
| Validate and preview a merge | `findo restore ./library-backup.toml --dry-run` |
| Add missing entries from the snapshot | `findo restore ./library-backup.toml` |
| Merge only notes | `findo restore ./library-backup.toml --type note` |
| Merge commands and partials | `findo restore ./shell-entries-backup.toml --type cmd,partial` |
| Preview an exact replacement of notes | `findo restore ./library-backup.toml --type note --replace --dry-run` |
| Apply the exact replacement of notes | `findo restore ./library-backup.toml --type note --replace` |

**Merge is the default.** It adds missing entries by name, skips identical entries, and rejects same-name differences before saving any changes. To keep both versions, give the incoming entry a different name in the backup.

**Replacement makes the selected types match the snapshot.** It can add, update, and remove entries. With no `--type`, replacement applies to the types declared in the backup. For example, restoring a commands-only backup with `--replace` replaces commands and leaves notes, snippets, partials, and aliases intact. An empty snapshot for a selected type removes that type's existing entries during replacement. Entries outside the scope keep their data and relative order. A name collision with an entry outside the scope still prevents the restore.

Preview with `--dry-run` first. Restore validates the file and saves changes as one library update. It preserves stored content and recorded timestamps. Use **R** to reload an already-open Workbench. If you run restore through the zsh integration, it also refreshes saved aliases in that shell.

Alias backups preserve the saved expansion and whether it is an [override](shell-setup.md#override-an-existing-alias). The original definition comes from the destination zsh session. To preview restoring just the saved aliases, run `findo restore ./library-backup.toml --type alias --dry-run`.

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
