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

### Install from source

From a checkout or an extracted copy of the source, run the installer. It builds for your machine and puts `findo` in `~/.local/bin`. The `--zsh` option also enables the prompt integration in your zsh startup file. Open a new zsh session after installation.

```sh
./install.sh --zsh
```

Run `./install.sh` for the standalone CLI and Workbench. Rerun the installer after updating your checkout. If your shell needs the install directory on `PATH`, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.zshrc` or `~/.bashrc`. In fish, run `fish_add_path "$HOME/.local/bin"`.

Verify the installation from outside the checkout.

```sh
cd "$HOME"
command -v findo
findo --help
```

### Install with Go from a published repository

Once the repository is public at the module path, you can build and install it from any directory. [Go install documentation](https://go.dev/doc/go-get-install-deprecation)

```sh
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install github.com/rajks24/findo@latest
```

### Enable zsh prompt integration manually

If you installed with Go or skipped `--zsh`, add these lines after your alias definitions in your zsh startup file. Run them in your current zsh session to enable the integration there as well.

```zsh
export PATH="$HOME/.local/bin:$PATH"
eval "$(command findo init zsh)"
```

With integration loaded, selecting an entry in `findo search` puts the text at your shell prompt. In the Workbench, press **Enter** to review a command. Send it with **Enter** when **Confirm run** is off or **y** when it’s on. Press **Enter** at the shell prompt when you’re ready to execute it. [Shell integration, completions, and clipboard setup](docs/shell-setup.md)

### Uninstall

From the checkout, run the same command on macOS or Linux.

```sh
./install.sh --uninstall
```

This removes the binary from `~/.local/bin` and the findo setup block written by `--zsh`. The installer and uninstaller report where findo keeps its data. Your entries, preferences, and backups remain available if you reinstall. Open a new terminal to clear integration already loaded in the current session. For custom install paths, manually added integration, or completions, see [Remove shell setup](docs/shell-setup.md#remove-shell-setup).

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

Run `findo config --paths` to see your active paths, or press **s** then **F3** in the Workbench. Change the defaults with `findo config --library-path`, `--preferences-path`, or `--backup-dir`. Existing files stay in their original locations, so a new library path may show an empty library. [Change storage locations](docs/configuration.md#change-storage-locations)

An absolute `XDG_CONFIG_HOME` changes the configuration directory. Environment variables `FINDO_FILE` and `FINDO_CONFIG` override the saved defaults for their respective files. Run `findo backup all` to save a TOML snapshot, or `findo backup list` to find saved backups and their restore paths.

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
