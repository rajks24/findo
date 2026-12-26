# Shell setup and troubleshooting

[README](../README.md) · [Workbench guide](workbench.md) · [CLI reference](cli.md) · [Configuration and backups](configuration.md)

## zsh prompt integration

The [public installer](../README.md#option-1---install-script) can set up zsh automatically with `--zsh`. From a checkout, run `./install.sh --zsh` to build from local source. The installer adds one marked setup block to `${ZDOTDIR:-$HOME}/.zshrc`. Open a new zsh session to load it.

For manual setup, add this line after your alias definitions in the same startup file. Run it in your current zsh session to enable it there. Check `whence -p findo` from outside the source folder to verify that zsh resolves the intended binary. If you installed with Homebrew, use Homebrew’s PATH setup. If you installed into `~/.local/bin`, add that directory to `PATH` if needed.

```zsh
eval "$(command findo init zsh)"
```

This integration turns a selection from `findo search` or `findo ui` into editable prompt text. It also lets `findo run` return a saved partial to the prompt for completion. The next press of **Enter** at the shell prompt executes what you see there.

To search using the text you’ve already typed on the prompt, add an optional binding below the integration line.

```zsh
bindkey '^G' findo-pick
```

Type a query at the prompt and press **Ctrl+G** to open fzf. Your selection replaces the prompt buffer. Choose a different binding if **Ctrl+G** is already in use.

## Capture commands from zsh history

### Save the command you just ran

Immediately after the command you want to keep, use `findo add -l`. To save it with metadata in the same step, use this form.

```zsh
findo add --last --name repo-status --desc 'Check changed files' --tags git,review
```

`-l` is shorthand for `--last`. It uses the previous recorded history entry in the current integrated zsh session. A command skipped by your history settings is unavailable to this option.

Name, description, and tags can be added later in the Workbench.

### Recall or save any recorded command

```zsh
findo history
findo history 'git diff' -n review-diff -d 'Review local changes' -t git,review
findo history 'git status' --name repo-status --description 'Check changed files' --tags git,review
findo history 'git diff' --confirm
```

Type to narrow the list and move with **↑/↓**. The picker uses the history available to your current zsh session, including entries loaded from your history file.

| Key | Action |
| --- | --- |
| **Enter** | Put the selected command on your editable shell prompt. Press **Enter** again at the prompt to run it. Your findo library stays untouched |
| **Ctrl+S** | Save the selected command to your findo library and return to an empty prompt |
| **Esc** | Close the picker |

Both actions keep multiline commands intact. The optional name, description, tags, and `--confirm` apply when saving. If you omit the name, findo chooses one. With `--confirm`, the saved entry asks for confirmation when you execute it later with `findo run`.

![History picker with the newest command selected at the bottom and the Enter, Ctrl+S, and Esc shortcuts below the search field](images/history.png)

The history picker opens with the newest command selected at the bottom of the list. Press **↑** for older commands or **↓** to return toward newer ones. The counter shows the selection’s position among the current search results. Older fzf versions show a position next to each command. The picker uses half the terminal height by default. Set another size with `findo config --history-height three-quarter` or the [History height setting](configuration.md#settings-and-sorting).

## Browse and manage zsh aliases

```zsh
findo aliases
findo add 'git status --short' --name fstatus --type alias
alias fstatus
fstatus
```

`findo aliases` shows the aliases currently defined by zsh alongside the aliases saved in findo. In the Workbench, press **a** to open the searchable shell alias browser. The **Aliases** tab shows the saved entries and their source.

In the shell alias browser, use **↑/↓** to select an alias and press **Enter** to put its name on your zsh prompt. Add arguments if needed, then press **Enter** at the prompt to run it. For a name containing spaces or shell syntax, findo sends the expansion instead.

![Shell alias browser showing the original expansion with the Enter To prompt and Ctrl+S Override shortcuts](images/shell-aliases.png)

| Source | What it means |
| --- | --- |
| zsh session | A live definition from the current shell. The snapshot includes its name and expansion. The original definition file is unavailable |
| findo library | A saved alias created in findo or an older entry without a recorded import source |
| Imported from zsh | A saved copy created by `findo import-aliases` |
| Override of zsh alias | An editable copy saved from the shell alias browser. The same alias name uses the findo expansion |

Browse existing aliases directly with `findo aliases`. Run `findo import-aliases` when you want a saved copy for backup or reuse. Repeating the import skips matching entries and reports name conflicts.

### Override an existing alias

After installing an update, reopen zsh or reload the integration in your current session.

```zsh
eval "$(command findo init zsh)"
```

Try the workflow with an alias defined in your current shell.

```zsh
alias fdemo='print original'
findo ui
```

1. Press **a**, type `fdemo` to find the alias, and press **Ctrl+S** to open the override editor. If the library already has an alias with that name, the editor opens the saved copy.
2. Keep the name `fdemo`, change **Content** to `print customized`, and press **Ctrl+S** again to save.
3. Press **q** to return to zsh. Run `fdemo` to see `customized`. To make another change, select it in the **Aliases** tab and press **e**.
4. To restore the original, select the saved override in **Aliases**, press **d** and **y**, then quit. You can also run `findo rm fdemo` directly in integrated zsh. Run `fdemo` again to see `original`.

```mermaid
flowchart LR
  A["Original alias in zsh"] --> B["Open with Ctrl+S"]
  B --> C["Edit and save the findo copy"]
  C --> D["Exit Workbench and use the override"]
  D --> E["Remove the saved copy"]
  E --> F["Original alias is active again"]
```

The shell alias browser keeps showing the original expansion and marks names with a saved override using `*`. Run `findo aliases` to see both definitions together, or `alias fdemo` to check which definition is active in zsh.

The override is stored in the findo library. zsh startup files and plugin definitions stay intact. Regular saved aliases and bulk imports give an existing zsh definition precedence. After setup, `findo add`, `findo edit`, `findo rm`, and `findo restore` refresh aliases in the current shell. Workbench changes take effect when you leave the Workbench.

Alias content is shell syntax. To create an alias that prints a message, save a command that prints it.

```zsh
findo add "printf '%s\\n' 'This is a test alias'" --type alias --name fhello
fhello
findo edit fhello
findo rm fhello
```

## Tab completions

Completions suggest subcommands, flags, entry types, and saved names. They work independently of the zsh prompt integration. After setup, type `findo show ` and press **Tab** for saved names, or try `findo backup type ` for entry types. Pass `--no-descriptions` to any completion generator if you prefer shorter suggestions, for example `findo completion zsh --no-descriptions`.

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
| Running an alias gives `zsh: command not found: this` | Check its expansion with `alias <name>`. If the expansion starts with `this`, zsh tries to run `this` as a command. Use a command such as `printf` to display a message |
| The Workbench reports it needs an interactive terminal | Run `findo ui` in a terminal with input and error output attached. Use `findo list` or `findo search --print` in scripts |
| Copy or **Ctrl+V** fails on Linux | Use `wl-clipboard` in a Wayland session, or `xclip` or `xsel` in an X11 session. Over SSH, a desktop clipboard may be unavailable. Use `findo copy --print <ref>` or your terminal’s paste shortcut |
| The Workbench shows stale entries or settings | Press **R** from the library. Check `FINDO_FILE` and `FINDO_CONFIG` if different sessions show different data |
| A restored command references a missing file or program | Check your working directory, `PATH`, and shell. Backup preserves command text. Its dependencies must be available in the destination environment |

On macOS, findo uses the system clipboard utilities. For navigation on a compact Mac keyboard, see the [Workbench shortcut table](workbench.md#browse-and-read).

## Remove shell setup

Follow the [uninstall instructions](../README.md#uninstall) on macOS or Linux to remove the standard binary and the setup blocks added by the installer. Uninstall works without Go. If you installed to a custom directory, locate the binary with `whence -p findo` in zsh or `command -v findo` in Bash, then remove that binary.

If you configured zsh manually, remove the findo initialization line and any `bindkey` line for `findo-pick` from your zsh startup file. If you installed completions, remove the generated findo completion file or the corresponding PowerShell profile line. Open a new terminal to clear loaded integrations and completions.

Uninstall preserves [entries, preferences, and backups](configuration.md#where-findo-stores-data).
