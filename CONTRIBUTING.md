# Contributing to findo

## Develop locally

Follow the [installation instructions](README.md#install-on-macos-or-linux) for your platform. Use Go 1.23 or later. zsh is useful for testing prompt integration, and fzf is useful for testing the CLI picker.

Use a separate library for manual tests to keep your saved entries and preferences out of the test session.

```sh
mkdir -p backups/demo
export FINDO_FILE="$PWD/backups/demo/commands.toml"
export FINDO_CONFIG="$PWD/backups/demo/config.toml"
go run . add 'printf "hello\\n"' --name hello
go run . ui
```

Before opening a pull request, run these checks from the project directory.

```sh
gofmt -l .
go mod verify
go vet ./...
go test -race ./...
go build ./...
zsh -n cmd/init.zsh
```

`gofmt -l .` should produce no output. If it lists files, format the files you changed with `gofmt -w`.

For a bug report, include your OS, shell, steps using sample entries, and what you expected. Strip private commands, paths, and tokens from examples and screenshots. For a pull request, describe the user-facing change and how you verified it. Update the relevant [user guide](README.md#documentation) when behavior changes.

Use the [security policy](SECURITY.md) for potential vulnerabilities.
