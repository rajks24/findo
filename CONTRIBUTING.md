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

GitHub Actions runs one Ubuntu job with Go 1.23 on pushes to `main` and pull requests. Tags starting with `v` and manual CI runs also check the latest stable Go on Ubuntu and macOS. To run those checks before tagging, open **Actions → CI → Run workflow** and choose the branch.

For a bug report, include your OS, shell, steps using sample entries, and what you expected. Strip private commands, paths, and tokens from examples and screenshots. For a pull request, describe the user-facing change and how you verified it. Update the relevant [user guide](README.md#documentation) when behavior changes.

Use the [security policy](SECURITY.md) for potential vulnerabilities.

## Maintain the Homebrew formula

The [findo formula](Formula/findo.rb) is the source for the development build and the starting point for the stable package. This repository is named `findo`, so using it directly as a tap requires the explicit URL shown in the README. [Homebrew tap naming](https://docs.brew.sh/How-to-Create-and-Maintain-a-Tap)

### Publish the stable one-line install

1. Push a release tag such as `v0.1.0` to the public `rajks24/findo` repository.
2. Create a public repository named `rajks24/homebrew-tap` and copy `Formula/findo.rb` into its `Formula/` directory.
3. In the tap copy, add the tagged source archive’s `url` and its actual `sha256`. Keep the `head` entry to support builds from `main`. [Homebrew formula cookbook](https://docs.brew.sh/Formula-Cookbook)
4. Push the tap formula, then verify the install and formula test on macOS and Linux before updating the user-facing install command.

```sh
brew install rajks24/tap/findo
brew test rajks24/tap/findo
```

Homebrew expands `rajks24/tap` to the GitHub repository `rajks24/homebrew-tap` and looks up the `findo` formula there. [Homebrew tap naming conventions](https://docs.brew.sh/Taps#repository-naming-conventions)
