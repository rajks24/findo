# findo

findo keeps commands, partial commands, snippets, Markdown notes, and zsh aliases in a local library. Browse and edit entries in the full-screen Workbench, capture commands from zsh history, or use the CLI to search, run, copy, and back up your library.

![findo Workbench showing a snippet, its tags, and its content preview](docs/images/workbench.png)

## Install on macOS or Linux

You need **Go 1.23 or later** to build findo from source. Install **fzf** for `findo search`, `findo history`, and the interactive `findo rm` picker. Enable **zsh integration** for history capture, live shell aliases, and editable prompt insertion. The Workbench runs independently of fzf and zsh.

### macOS

With Homebrew installed, run the following on Apple Silicon or Intel. [Homebrew installation](https://docs.brew.sh/Installation)

```sh
brew install go fzf
```

Use the system zsh for prompt integration.

### Linux

Install the packages for your distribution. You can omit fzf and zsh if you only need the Workbench and direct CLI commands. [fzf installation](https://github.com/junegunn/fzf#installation), [Fedora Go package](https://packages.fedoraproject.org/pkgs/golang/golang/)

```sh
# Debian or Ubuntu
sudo apt install golang-go fzf zsh

# Fedora
sudo dnf install golang fzf zsh
```

Check `go version`. If your distribution ships an older Go release, use the official Go installer for your architecture. [Install Go](https://go.dev/doc/install)

### Build and check

Clone the repository using the URL under GitHub’s **Code** menu, or download and extract the source ZIP from that menu. From the findo source directory, run these commands in zsh, Bash, or another POSIX-style shell.

```sh
go version
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install .
export PATH="$HOME/.local/bin:$PATH"
command -v findo
findo --help
```

For future terminals, add the `export PATH` line to your shell startup file, such as `~/.zshrc` or `~/.bashrc`. For fish, run `fish_add_path "$HOME/.local/bin"` instead. To update a source installation, build again after updating your checkout.

### Enable zsh prompt integration

Add the following after your PATH setup and alias definitions in `~/.zshrc`. Run it in your current zsh session too if you want to enable it immediately.

```zsh
eval "$(findo init zsh)"
```

With integration loaded, selecting an entry in `findo search` puts the text at your shell prompt. In the Workbench, press **Enter** to review a command. Send it with **Enter** when **Confirm run** is off or **y** when it’s on. Press **Enter** at the shell prompt when you’re ready to execute it. [Shell integration, completions, and clipboard setup](docs/shell-setup.md)

## Try it

```sh
findo add 'git status --short' --name repo-status --tags git,review
findo add 'Check the diff before review.' --type note --name review-checklist --tags git,review
findo ui
```

In the Workbench, press **/** to search, **t** to filter by tag, **n** to add, or **s** for Settings. Press **?** to see shortcuts. Run `findo list` for a CLI view of the same library.

| What you want to do | Start here |
| --- | --- |
| Save the command you just ran | `findo add -l` in integrated zsh |
| Bring an older command back to the shell prompt | `findo history`, then **Enter** |
| Save an older command with tags | `findo history -t git,review`, then **Ctrl+S** |
| Find a saved entry and put it on your prompt | `findo search repo-status` |
| Browse and run an existing zsh alias | In `findo ui`, press **a**, select an alias, and press **Enter** to bring it to your prompt |
| Edit or override an existing zsh alias | In the shell alias browser, press **Ctrl+S** to open an editable copy. Save and quit to activate it. [Alias override walkthrough](docs/shell-setup.md#override-an-existing-alias) |
| Back up every entry | `findo backup all` |
| Back up selected types | `findo backup type cmd snippet` |

## Files and settings

| File | Default location |
| --- | --- |
| Entry library | `~/.config/findo/commands.toml` |
| Preferences | `~/.config/findo/config.toml` |
| Timestamped backups | `backups/` beside the active library |

An absolute `XDG_CONFIG_HOME` changes the default configuration directory. Use `FINDO_FILE` and `FINDO_CONFIG` to override the individual paths. Entries appear newest first by default. Run `findo config` to view your settings, `findo backup all` to save a TOML snapshot, or `findo backup list` to find saved backups and their restore paths.

## Documentation

| Guide | What it covers |
| --- | --- |
| [Workbench guide](docs/workbench.md) | Entry types, tabs, tags, the reader, editing, and keyboard shortcuts |
| [CLI reference](docs/cli.md) | Every public command and option, with examples for saving, searching, running, and managing entries |
| [Configuration and backups](docs/configuration.md) | Paths, preferences, sorting, scoped restore, and migration |
| [Shell setup](docs/shell-setup.md) | History capture, browsing and overriding zsh aliases, restoring original aliases, and shell completions |

Run `go test ./...` to check the project.

## Contributing and license

See [Contributing](CONTRIBUTING.md) for development and reporting guidelines and the [Security policy](SECURITY.md) for private reports.

findo is available under the [MIT License](LICENSE).
