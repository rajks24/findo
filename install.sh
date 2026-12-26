#!/bin/sh
set -eu

usage() {
    printf '%s\n' 'Usage: install.sh [--bash | --zsh | --fish | --uninstall]' \
        'Build and install findo in ~/.local/bin.' \
        'Use --bash, --zsh, or --fish to add that directory to the selected shell PATH.' \
        'Use --zsh to also enable zsh integration.' \
        'Use --uninstall to remove the binary and managed shell setup while keeping your findo data.'
}

remove_shell_setup() (
    rc=$1
    if [ ! -f "$rc" ] || ! grep -Fxq '# findo setup' "$rc"; then
        exit 0
    fi

    # Edit the target of symlinked dotfiles and keep the link in place.
    while [ -L "$rc" ]; do
        target=$(readlink "$rc")
        case "$target" in
            /*) rc=$target ;;
            *) rc=$(dirname "$rc")/$target ;;
        esac
    done

    temp_rc=$(mktemp "$(dirname "$rc")/.findo-shell.XXXXXX")
    trap 'rm -f "$temp_rc"' EXIT
    trap 'exit 1' HUP INT TERM
    cp -p "$rc" "$temp_rc"
    if ! awk '
        $0 == "# findo setup" {
            if (inside) exit 1
            inside = 1
            if (blank_lines) blank_lines--
            next
        }
        $0 == "# end findo setup" {
            if (!inside) exit 1
            inside = 0
            next
        }
        !inside && $0 == "" { blank_lines++; next }
        !inside { flush_blanks(); print }
        END {
            if (inside) exit 1
            flush_blanks()
        }
        function flush_blanks() {
            while (blank_lines > 0) { print ""; blank_lines-- }
        }
    ' "$rc" > "$temp_rc"; then
        printf 'Could not remove the findo setup block from %s. Check its start and end markers.\n' "$1" >&2
        exit 1
    fi
    mv -f "$temp_rc" "$rc"
    printf 'Removed findo setup from %s\n' "$1"
)

add_shell_setup() {
    startup_file=$1
    if [ -f "$startup_file" ] && grep -Fxq '# findo setup' "$startup_file"; then
        return
    fi
    mkdir -p "$(dirname "$startup_file")"
    printf '\n# findo setup\n' >> "$startup_file"
    cat >> "$startup_file"
    printf '# end findo setup\n' >> "$startup_file"
    printf 'Enabled findo in %s\n' "$startup_file"
}

setup_bash() {
    login_rc="$HOME/.bash_profile"
    for profile in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
        if [ -f "$profile" ]; then
            login_rc=$profile
            break
        fi
    done
    for startup in "$HOME/.bashrc" "$login_rc"; do
        add_shell_setup "$startup" <<'BASH'
if [ "$(type -P findo)" != "$HOME/.local/bin/findo" ]; then
  export PATH="$HOME/.local/bin:$PATH"
fi
BASH
    done
}

setup_zsh() {
    add_shell_setup "$zsh_rc" <<'ZSH'
if [[ $(whence -p findo) != "$HOME/.local/bin/findo" ]]; then
  export PATH="$HOME/.local/bin:$PATH"
fi
if (( $+commands[findo] )); then
  eval "$(command findo init zsh)"
fi
ZSH
}

setup_fish() {
    add_shell_setup "$fish_rc" <<'FISH'
set -l findo_executable (command -s findo)
if test "$findo_executable" != "$HOME/.local/bin/findo"
    set -gx PATH "$HOME/.local/bin" $PATH
end
FISH
}

install_binary() {
    if ! command -v go >/dev/null 2>&1; then
        printf '%s\n' 'Install Go 1.23 or later to build findo.' >&2
        return 1
    fi
    mkdir -p "$bin_dir"
    case "${0##*/}" in
        install.sh)
            source_dir=$(CDPATH= cd "$(dirname "$0")" && pwd -P)
            if [ -f "$source_dir/go.mod" ] && grep -Fxq 'module github.com/rajks24/findo' "$source_dir/go.mod"; then
                (cd "$source_dir" && GOBIN="$bin_dir" go install .)
                return
            fi
            ;;
    esac
    GOBIN="$bin_dir" go install github.com/rajks24/findo@main
}

show_storage_paths() {
    if [ -x "$bin_dir/findo" ] && "$bin_dir/findo" config --paths 2>/dev/null; then
        return
    fi
    printf '%s\n' 'Standard storage locations (custom paths may differ):'
    case "${XDG_CONFIG_HOME-}" in
        /*) storage_dir="$XDG_CONFIG_HOME/findo" ;;
        *) storage_dir="$HOME/.config/findo" ;;
    esac
    printf 'Library %s\nPreferences %s\nBackups %s\n' \
        "$storage_dir/commands.toml" "$storage_dir/config.toml" "$storage_dir/backups"
}

main() {
    bin_dir="$HOME/.local/bin"
    zsh_rc="${ZDOTDIR:-"$HOME"}/.zshrc"
    fish_rc="${XDG_CONFIG_HOME:-"$HOME/.config"}/fish/config.fish"
    if [ "$#" -gt 1 ]; then
        usage >&2
        return 2
    fi
    case "${1-}" in
        ''|--bash|--zsh|--fish) ;;
        --uninstall)
            for startup in "$zsh_rc" "$fish_rc" "$HOME/.bashrc" "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
                remove_shell_setup "$startup"
            done
            show_storage_paths
            rm -f "$bin_dir/findo"
            printf '%s\n' 'Uninstalled findo. Your library, preferences, and backups are kept.' \
                'Open a new shell session to clear the loaded shell setup.'
            return
            ;;
        -h|--help) usage; return ;;
        *) usage >&2; return 2 ;;
    esac

    install_binary
    printf 'Installed %s/findo\n' "$bin_dir"
    show_storage_paths
    case "${1-}" in
        --bash) setup_bash ;;
        --zsh) setup_zsh ;;
        --fish) setup_fish ;;
        '') printf '%s\n' 'Make sure ~/.local/bin is on your PATH.'; return ;;
    esac
    printf '%s\n' 'Open a new shell session to load the setup.'
}

main "$@"
