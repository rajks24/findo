# findo

[![Go 1.23 or later](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms: macOS and Linux](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-2E7D52)](#install-on-macos-or-linux)
[![CI](https://github.com/rajks24/findo/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/rajks24/findo/actions/workflows/ci.yml)
[![MIT License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

findo keeps commands, partial commands, snippets, Markdown notes, and zsh aliases in a local library. Browse and edit entries in the full-screen Workbench, capture commands from zsh history, or use the CLI to search, run, copy, and back up your library.

![findo Workbench showing a snippet, its tags, and its content preview](docs/images/workbench.png)

## Install on macOS or Linux

All three options work on macOS and Linux. The standalone CLI and Workbench work without zsh. Enable zsh integration for history capture, editable prompt insertion, and live shell aliases.

### Option 1 - Install script

Install the [source build prerequisites](#source-build-prerequisites), then choose the line for your shell. The installer builds findo from the public `main` branch and installs to `~/.local/bin`. [Review the installer](install.sh)

```sh
# Bash
curl -fsSL https://raw.githubusercontent.com/rajks24/findo/main/install.sh | sh -s -- --bash

# zsh
curl -fsSL https://raw.githubusercontent.com/rajks24/findo/main/install.sh | sh -s -- --zsh

# fish
curl -fsSL https://raw.githubusercontent.com/rajks24/findo/main/install.sh | sh -s -- --fish
```

Each flag sets up `PATH` for future sessions in the selected shell. `--zsh` also enables history capture, prompt insertion, and live aliases. Open a new terminal afterward. Omit the shell flag to install the binary with your current shell configuration. Rerun the same command to update from `main`.

From an existing checkout, run `./install.sh --zsh` or pass the flag for your shell. The same installer uses the source in your checkout, including any local changes.

### Option 2 - Homebrew

Use the same commands on macOS and Linux. Homebrew builds the current development version and installs fzf and shell completions for Bash, zsh, and fish. [Homebrew taps](https://docs.brew.sh/How-to-Create-and-Maintain-a-Tap) · [Homebrew on Linux](https://docs.brew.sh/Homebrew-on-Linux)

```sh
brew tap rajks24/findo https://github.com/rajks24/findo.git
brew install --HEAD rajks24/findo/findo
findo --help
```

Use `brew upgrade --fetch-HEAD rajks24/findo/findo` to pick up changes from `main`. Run `brew uninstall rajks24/findo/findo` to remove the Homebrew package. Your library, preferences, and backups stay in their configured locations. To enable the interactive zsh features, follow the [manual integration setup](#enable-zsh-prompt-integration-manually).

If you are switching from the source installer, use its [uninstall command](#uninstall) first so your shell resolves the Homebrew copy. The uninstall keeps your findo data.

### Option 3 - Manual install

Install Git and the [source build prerequisites](#source-build-prerequisites), then clone the public repo and build from the checkout.

```sh
git clone https://github.com/rajks24/findo.git
cd findo
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install .
```

From the checkout, run `git pull --ff-only` and repeat `go install` with the same `GOBIN` to update. With Go installed, you can also install from any directory with `GOBIN="$HOME/.local/bin" go install github.com/rajks24/findo@latest`, after creating the destination directory. [Go install documentation](https://go.dev/doc/go-get-install-deprecation)

If you set up `PATH` manually, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.zshrc` or `~/.bashrc`. In fish, use `fish_add_path "$HOME/.local/bin"`. Follow the [zsh setup](#enable-zsh-prompt-integration-manually) if you want those features after a manual install.

To check any installation, open a new terminal outside the checkout and run the following.

```sh
command -v findo
findo --help
```

### Source build prerequisites

The install script and manual install require **Go 1.23 or later**. Install **fzf** for `findo search`, `findo history`, and the interactive `findo rm` picker.

On macOS, install the following on Apple Silicon or Intel. The system zsh supports prompt integration. [Homebrew installation](https://docs.brew.sh/Installation)

```sh
brew install go fzf
```

On Linux, use your distribution’s package manager. The zsh package is optional for the standalone CLI and Workbench. [fzf installation](https://github.com/junegunn/fzf#installation) · [Fedora Go package](https://packages.fedoraproject.org/pkgs/golang/golang/)

```sh
# Debian or Ubuntu
sudo apt install golang-go fzf zsh

# Fedora
sudo dnf install golang fzf zsh
```

Check `go version`. If your distribution ships an older Go release, use the official Go installer for your architecture. [Install Go](https://go.dev/doc/install)

### Windows

Native Windows support is on the [roadmap](#roadmap). The current build uses Unix file locking. To try findo on Windows today, open a Linux distribution in WSL and follow the Linux install script or manual install instructions inside that distribution. [Install WSL](https://learn.microsoft.com/en-us/windows/wsl/install)

### Enable zsh prompt integration manually

Make sure the installed binary is on `PATH`. For a Homebrew install, use the PATH setup printed by the Homebrew installer. For a user-local install, add `$HOME/.local/bin` to `PATH` if needed.

Add this line after your alias definitions in your zsh startup file. Run it in your current zsh session to enable the integration there as well.

```zsh
eval "$(command findo init zsh)"
```

With integration loaded, selecting an entry in `findo search` puts the text at your shell prompt. In the Workbench, press **Enter** to review a command. Send it with **Enter** when **Confirm run** is off or **y** when it’s on. Press **Enter** at the shell prompt when you’re ready to execute it. [Shell integration, completions, and clipboard setup](docs/shell-setup.md)

### Uninstall

To remove a user-local installation on macOS or Linux, run:

```sh
curl -fsSL https://raw.githubusercontent.com/rajks24/findo/main/install.sh | sh -s -- --uninstall
```

From a checkout, use `./install.sh --uninstall`. Both commands remove the binary from `~/.local/bin` and the setup blocks added by the installer. Your entries, preferences, and backups remain available if you reinstall. Open a new terminal to clear any setup already loaded in the current session. For custom install paths, manually added integration, or completions, see [Remove shell setup](docs/shell-setup.md#remove-shell-setup).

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

## Roadmap

- [ ] **Stable Homebrew install.** Publish a tagged findo release, add a formula with the release archive checksum to `rajks24/homebrew-tap`, and test `brew install rajks24/tap/findo` on macOS and Linux. [Tap publishing steps](CONTRIBUTING.md#publish-the-stable-one-line-install)
- [ ] **Native Windows support.** Add Windows file locking and terminal input handling, run CLI and Workbench checks in Windows CI, and publish a Windows build with installation instructions.

## Contributing and license

See [Contributing](CONTRIBUTING.md) for development and reporting guidelines and the [Security policy](SECURITY.md) for private reports.

findo is available under the [MIT License](LICENSE).
