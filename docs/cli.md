# CLI reference

[README](../README.md) · [Workbench guide](workbench.md) · [Configuration and backups](configuration.md) · [Shell setup](shell-setup.md)

Run `findo` or `findo -h` to see the command list. Every public command supports `-h` and `--help`, including nested commands. For example, use `findo backup type -h` or `findo help backup type`.

## Commands at a glance

| Command | What it does |
| --- | --- |
| `findo help [command]` | Show the command list or help for a specific command |
| `findo --print [query]` | Print the first fuzzy match using the same behavior as `findo search --print` |
| `findo add '<content>'` | Save one entry. Use `--type`, `--name`, `--desc`, `--tags`, or `--confirm` to set fields |
| `findo add -l --name <name>` | Save the previous recorded zsh history command. `--last` is the long form |
| `findo history [query]` | Browse recorded zsh commands in fzf. **Enter** recalls the selection at your prompt and **Ctrl+S** saves it as a Command entry |
| `findo list` | List entries. Filter with `--type` or `--tag`, and override the order with `--sort` |
| `findo search [query]` | Open the fzf picker. Use `--print` for the first match without opening the picker |
| `findo ui [query]` | Open the full-screen Workbench |
| `findo show <ref>` | Display one entry as TOML, with timestamps in your local time zone |
| `findo edit <ref>` | Edit one entry in your configured editor |
| `findo copy <ref>` | Copy to the clipboard. Use `--print` to print the text instead |
| `findo run <ref>` | Run a saved command, snippet, or alias, or put a partial on an integrated zsh prompt |
| `findo rm [ref]` | Remove by name or number. Omit the reference to choose in fzf and confirm |
| `findo config` | Show or save preferences. Use `--paths` to see all active storage paths or `--path` to print just the preferences file |
| `findo backup [file]` | Write an editable TOML snapshot. Use `--type` to limit its scope |
| `findo backup all [file]` | Back up all entry types to the active folder or a specified file |
| `findo backup type <type> [type ...]` | Back up selected types. Accepts separate words or commas and an optional `-o` or `--output` path |
| `findo backup list` | Show backups in the active folder with their scopes and restore paths |
| `findo backup path` | Print the active backup folder |
| `findo backup delete <file>` | Delete a backup from the active backup folder |
| `findo restore <file>` | Validate and restore entries. Accepts `--type`, `--dry-run`, and `--replace` |
| `findo init zsh` | Print the script that enables zsh prompt integration |
| `findo import-aliases` | Import regular aliases from the current integrated zsh session |
| `findo aliases` | Show saved and live zsh aliases with their sources. An override and its original are shown together when both exist in the current zsh session |
| `findo completion <shell>` | Generate completions for zsh, Bash, fish, or PowerShell |

## Command options

| Command | Options and examples |
| --- | --- |
| `add` | Use `--type` to pick an entry type, `-n` or `--name` for its name, `-d` or `--desc` for its description, and `-t` or `--tags` for comma-separated tags. Use `--confirm` on an executable entry or `-l` or `--last` in place of content. See the [entry examples](#save-entries-and-set-fields) |
| `history` | Accepts an optional initial query, `-n` or `--name`, `-d`, `--desc`, or `--description`, `-t` or `--tags`, and `--confirm`. See [capture commands from zsh history](shell-setup.md#capture-commands-from-zsh-history) |
| `list` | Combine `--type`, `--tag`, and `--sort`. For example, `findo list --type cmd --tag git --sort modified` |
| `search` | Pass a query or use `--print` to return the first match. For example, `findo search --print repo-status` |
| `ui` | Pass an optional starting query. For example, `findo ui '#git'` |
| `copy` | Use `--print` to write to standard output. For example, `findo copy --print 'Release checklist'` |
| `run` | Use `--print` to inspect the shell-ready text or `--confirm` to request confirmation for this run. For example, `findo run --confirm repo-status` |
| `config` | Use `--paths`, `--path`, `--library-path`, `--preferences-path`, `--backup-dir`, `--sort`, `--pinned-first`, `--start-tab`, `--history-height`, and `--confirm-prompt`. See [storage examples](configuration.md#change-storage-locations) and [settings and sorting](configuration.md#settings-and-sorting) |
| `backup` | The base command accepts `--type`. The `type` subcommand accepts `-o` or `--output`. See [backup examples](configuration.md#create-a-backup) |
| `restore` | Use `--type` to scope the restore, `--dry-run` to preview changes, and `--replace` for an exact replacement. See [restore examples](configuration.md#restore-all-entries-or-a-selected-type) |
| `completion` | Shell generators accept `--no-descriptions`. For example, `findo completion zsh --no-descriptions`. See [Tab completion setup](shell-setup.md#tab-completions) |

## Find, view, and edit saved entries

A reference is a saved name or the **CLI number** shown by `findo list`, the picker, or the Workbench detail pane. Quote names containing spaces. Numbers start at 1 and shift when entries are removed. Filters and sort order preserve the CLI number attached to an entry. If an entry is literally named `2`, `findo show 2` matches that name first. Use `findo show '#2'` to select position 2 when `2` is a saved name.

```sh
findo list --type partial --tag git
findo list --type note --sort name
findo show 'Release checklist'
findo show '#2'
findo edit repo-status
```

The CLI's tag filter matches the saved tag exactly. The Workbench's tag picker groups case variants together.

## Save entries and set fields

Run `findo add --help` for an overview and examples for every entry type. For details on one type, run `findo add --type alias --help` or substitute `cmd`, `partial`, `snippet`, or `note`.

```sh
findo add 'git status --short' -n repo-status -d 'See changed files' -t git,review
findo add 'git log --author=' -n author-log --type partial -t git
findo add 'git diff --stat <branch=main>...HEAD' -n branch-review --type snippet -t git
findo add 'Run the test suite before tagging.' -n 'Release checklist' --type note -t release
findo add 'git status --short' -n gs --type alias
findo add 'git diff --stat' --name diff-size --confirm
findo add -l --name previous-command
```

Pass content as one argument. Use the Workbench to paste and edit long text, or pass a quoted variable for multiline input in a shell script. Aliases need an explicit name. For other types, findo can generate a name from the first word of the content and add a numeric suffix to avoid a collision. Run the `-l` example immediately after the command you want to keep in an integrated zsh session.

| TOML field | Meaning |
| --- | --- |
| `name` | Unique name across the library. CLI flag `-n` or `--name` |
| `type` | `cmd`, `partial`, `snippet`, `note`, or `alias`. The default for `add` is `cmd` |
| `command` | Stored text for every type, including notes |
| `description` | Optional searchable summary. CLI flag `-d` or `--desc` |
| `tags` | Array of text tags. In `add`, pass a comma-separated list with `-t` or `--tags` |
| `confirm` | The per-entry **Confirm run** flag for commands, snippets, and aliases. It controls CLI run confirmation and the Workbench’s send key during prompt review |
| `pinned` | Boolean used by the Workbench’s Pinned tab. Toggle it with **p** |
| `alias_origin` | `zsh` for an imported alias or `zsh-override` for a saved override. findo preserves it in backups |
| `created_at`, `modified_at` | Dates findo maintains when you add, import, or change entries. Legacy entries can lack dates |

`findo show` uses the local UTC offset in the TOML timestamps. The Workbench shows local time with a zone abbreviation and labels legacy entries with no creation date **Added unknown**.

### Edit in vi or another editor

`findo edit` opens a temporary TOML draft using `VISUAL`, then `EDITOR`, then `vi`. Keep one `[[entries]]` block, preserve the required `name`, `type`, and `command` strings, and use actual TOML booleans such as `confirm = false`. Timestamps are managed by findo and are absent from the edit draft.

In vi, use `:wq` to save the draft and exit for validation, or `:q!` to discard unsaved buffer changes. Invalid TOML, unknown fields, incorrect value types, invalid names, or name conflicts prevent the change from being saved. In an interactive terminal, you can reopen the rejected draft. If findo retains its copy, it prints the path. If someone else changes the entry during editing, reopen the current entry before applying your changes.

## Search, insert, copy, and execute

```mermaid
flowchart LR
  SEARCH["findo search"] --> SELECT["Selected command, partial, snippet, or alias"]
  UI["Workbench Enter"] --> SEND["When review is enabled, send with Enter or y according to Confirm run"]
  SEND --> SELECT
  SELECT --> PROMPT["Editable zsh prompt"]
  SELECT --> OUTPUT["Printed text without prompt integration"]
  PROMPT --> SHELL["Press Enter to execute in your shell"]
  RUN["findo run or Workbench r"] --> REVIEW["Confirmation when required"]
  REVIEW --> PROCESS["Execute in a shell subprocess"]
  COPY["findo copy or Workbench y"] --> CLIP["Clipboard"]
```

The Run branch applies to executable entries. A CLI run of a partial uses the prompt instead. Use the Workbench to read notes, `findo show` to inspect their TOML, or `findo copy` to copy their text. The interactive fzf picker points you to these actions when you select a note.

```sh
findo search git status
findo search --print 'repo-status'
findo copy 'Release checklist'
findo run --print repo-status
findo run --confirm repo-status
```

- `findo search --print` and its shorthand `findo --print <query>` use fzf without opening its UI. `findo copy --print` and `findo run --print` print text by reference without copying or executing it.
- An executable entry runs through `$SHELL -c`, or `/bin/sh -c` if `SHELL` is unset. It inherits the current working directory. Use the prompt workflow for a command such as `cd` that needs to change your current shell.
- For CLI runs, **Confirm run On** prompts first and **Off** executes directly unless you request `--confirm`. The Workbench’s **r** action always asks for confirmation. When **Confirm prompt** is enabled, the review screen accepts **Enter** for entries with **Confirm run Off** and requires **y** for entries with **Confirm run On**.
- Stored line endings are preserved in the library and backup. When preparing shell text, findo normalizes CRLF and legacy CR line endings to LF. Use `findo show` to inspect the original stored text and `findo run --print` to see the shell-ready form.
- `findo rm <ref>` removes directly. For example, `findo rm previous-command` removes the saved example above. Run `findo rm` with no reference or use **d** in the Workbench to review a selection before confirming.

### Snippet placeholders

Use `<name>` for a required value and `<name=default>` to offer a default. The name starts with a letter or underscore and may also contain digits or hyphens after the first character. A repeated placeholder uses the first occurrence’s default and prompts only once.

```sh
findo add 'git diff --stat <branch=main>...HEAD' --name branch-review --type snippet
findo run --print branch-review
# git diff --stat main...HEAD
```

Interactive use and copying ask for values. Print-only modes use defaults and return an error if a required value is missing. Values are substituted literally, so put shell quoting where the command needs it. Save general code as a snippet when you want to reuse or copy it. Use Run only when the resolved text is valid for your shell.
