#!/bin/sh
set -eu

usage() {
    printf '%s\n' 'Usage: ./install.sh [--zsh | --uninstall]' \
        'Build and install findo in ~/.local/bin. Use --zsh to enable integration in your zsh startup file.' \
        'Use --uninstall to remove the binary and the managed zsh setup while keeping your findo data.'
}

remove_zsh_setup() (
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

    temp_rc=$(mktemp "$(dirname "$rc")/.findo-zshrc.XXXXXX")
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

bin_dir="$HOME/.local/bin"
zsh_dir=${ZDOTDIR:-"$HOME"}
zsh_rc="$zsh_dir/.zshrc"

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

enable_zsh=false
if [ "$#" -gt 1 ]; then
    usage >&2
    exit 2
fi
case "${1-}" in
    '') ;;
    --zsh) enable_zsh=true ;;
    --uninstall)
        remove_zsh_setup "$zsh_rc"
        show_storage_paths
        rm -f "$bin_dir/findo"
        printf '%s\n' 'Uninstalled findo. Your library, preferences, and backups are kept.' \
            'Open a new shell session to clear the loaded zsh integration.'
        exit 0
        ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
esac

if ! command -v go >/dev/null 2>&1; then
    printf '%s\n' 'Install Go 1.23 or later to build findo.' >&2
    exit 1
fi

source_dir=$(CDPATH= cd "$(dirname "$0")" && pwd -P)
mkdir -p "$bin_dir"
(cd "$source_dir" && GOBIN="$bin_dir" go install .)
printf 'Installed %s/findo\n' "$bin_dir"
show_storage_paths

if [ "$enable_zsh" = true ]; then
    mkdir -p "$zsh_dir"
    marker='# findo setup'
    if [ ! -f "$zsh_rc" ] || ! grep -Fxq "$marker" "$zsh_rc"; then
        cat >> "$zsh_rc" <<'ZSH'

# findo setup
if [[ $(whence -p findo) != "$HOME/.local/bin/findo" ]]; then
  export PATH="$HOME/.local/bin:$PATH"
fi
if (( $+commands[findo] )); then
  eval "$(command findo init zsh)"
fi
# end findo setup
ZSH
        printf 'Enabled findo in %s\n' "$zsh_rc"
    fi
    printf '%s\n' 'Open a new zsh session to load the integration.'
fi

case ":$PATH:" in
    *":$bin_dir:"*) ;;
    *) printf '%s\n' 'For this shell, run: export PATH="$HOME/.local/bin:$PATH"' ;;
esac
