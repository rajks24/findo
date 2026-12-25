# Shell setup and troubleshooting

[README](../README.md) · [Workbench guide](workbench.md) · [CLI reference](cli.md) · [Configuration and backups](configuration.md)

## zsh prompt integration

After installing findo, confirm you can run `findo --help`. In zsh, add the following to `~/.zshrc` after your PATH setup and alias definitions. You can also run it in your current zsh session.

```zsh
eval "$(findo init zsh)"
```

This integration turns a selection from `findo search` or `findo ui` into editable prompt text. It also lets `findo run` return a saved partial to the prompt for completion. The next press of **Enter** at the shell prompt executes what you see there.

To search using the text you’ve already typed on the prompt, add an optional binding below the integration line.

```zsh
bindkey '^G' findo-pick
```

Type a query at the prompt and press **Ctrl+G** to open fzf. Your selection replaces the prompt buffer. Choose a different binding if **Ctrl+G** is already in use.

### Save a previous command

Run a command, then immediately run the following.

```zsh
findo add --last --name previous-command
```

This uses the previous recorded history entry in the current integrated zsh session. A command skipped by your history settings is unavailable to `--last`.

### Use and import aliases

```zsh
findo add 'git status --short' --name gs --type alias
findo list --type alias
findo import-aliases
```

`import-aliases` reads regular aliases from your current zsh session, including ones loaded by your startup files. Importing again skips existing definitions. If a library entry already uses the name for something different, findo reports the conflict and keeps it. An alias you already defined in the shell takes precedence over a saved findo alias.

When you add, edit, or remove aliases through the integrated shell, findo refreshes its managed aliases. After restoring aliases or editing the library directly, open a new integrated zsh session to load the current definitions.

## Tab completions

Completions suggest subcommands, flags, entry types, and saved names. They work independently of the zsh prompt integration. Try typing `findo show ` and pressing **Tab** after setup.

### zsh

```zsh
mkdir -p "$HOME/.zsh/completions"
findo completion zsh > "$HOME/.zsh/completions/_findo"
```

Add the directory to `fpath` in `~/.zshrc` before your framework loads or before `compinit` runs.

```zsh
fpath=("$HOME/.zsh/completions" "${fpath[@]}")
```

If your setup doesn’t already run `compinit`, add these lines after changing `fpath`.

```zsh
autoload -Uz compinit
compinit
```

Open a new terminal to pick up the configuration. If completion is already initialized in the current terminal, you can also load the generated file with `source "$HOME/.zsh/completions/_findo"`. [Cobra shell completion guide](https://cobra.dev/docs/how-to-guides/shell-completion/)

### Bash

Enable bash-completion, then generate the script in its per-user completion directory. The last line loads it into the current shell.

```bash
completion_home=${BASH_COMPLETION_USER_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/bash-completion}
completion_dir="${completion_home%%:*}/completions"
mkdir -p "$completion_dir"
findo completion bash > "$completion_dir/findo.bash"
source "$completion_dir/findo.bash"
```

[bash-completion documentation](https://github.com/scop/bash-completion)

### fish

```fish
mkdir -p "$__fish_config_dir/completions"
findo completion fish > "$__fish_config_dir/completions/findo.fish"
```

fish loads the file on demand. [fish completion documentation](https://fishshell.com/docs/current/completions.html#where-to-put-completions)

### PowerShell

Run this in a PowerShell session on macOS or Linux. Add the line to `$PROFILE` to load it in future sessions.

```powershell
findo completion powershell | Out-String | Invoke-Expression
```

## Common setup issues

| Symptom | What to check |
| --- | --- |
| `findo: command not found` | Make sure the binary directory is on `PATH`. The README build installs to `$HOME/.local/bin`. If you ran plain `go install .`, check `go env GOBIN GOPATH` |
| The picker says fzf is missing | Install fzf and check `command -v fzf`. The Workbench still works while you set up the picker |
| Selection prints instead of appearing at the prompt | Use an interactive zsh session, enable `findo init zsh`, and invoke `findo` normally so the shell function can handle the selection |
| `findo run` asks you to load integration for a partial | Enable zsh integration to finish it at the prompt, or use `findo run --print <ref>` to view the text |
| The Workbench reports it needs an interactive terminal | Run `findo ui` in a terminal with input and error output attached. Use `findo list` or `findo search --print` in scripts |
| Copy or **Ctrl+V** fails on Linux | Use `wl-clipboard` in a Wayland session, or `xclip` or `xsel` in an X11 session. Over SSH, a desktop clipboard may be unavailable. Use `findo copy --print <ref>` or your terminal’s paste shortcut |
| The Workbench shows stale entries or settings | Press **R** from the library. Check `FINDO_FILE` and `FINDO_CONFIG` if different sessions show different data |
| A restored command references a missing file or program | Check your working directory, `PATH`, and shell. Backup preserves command text. Its dependencies must be available in the destination environment |

On macOS, findo uses the system clipboard utilities. For navigation on a compact Mac keyboard, see the [Workbench shortcut table](workbench.md#browse-and-read).
