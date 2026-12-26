# Load this integration after your own alias definitions.
\builtin zmodload zsh/parameter
\builtin typeset -gA _findo_managed_aliases
\builtin typeset -gA _findo_original_aliases

function _findo_alias_input {
  emulate -L zsh
  local name
  for name in "${(@ok)aliases}"; do
    if (( ${+_findo_managed_aliases[$name]} )) && [[ ${aliases[$name]} == ${_findo_managed_aliases[$name]} ]]; then
      if (( ${+_findo_original_aliases[$name]} )); then
        builtin printf '%s\0%s\0' "$name" "${_findo_original_aliases[$name]}"
      fi
    else
      builtin printf '%s\0%s\0' "$name" "${aliases[$name]}"
    fi
  done
  builtin printf '\0'
}

function _findo_history_input {
  emulate -L zsh
  local event
  for event in "${(@Onk)history}"; do
    if (( event < HISTCMD )); then
      builtin printf '%s\0' "${history[$event]}"
    fi
  done
}

function _findo_refresh_aliases {
  emulate -L zsh
  (( $+commands[findo] )) || return 0
  local name value origin complete=0
  local -A saved origins
  while IFS= read -r -d '' name; do
    if [[ -z $name ]]; then
      complete=1
      break
    fi
    IFS= read -r -d '' value || break
    IFS= read -r -d '' origin || break
    saved[$name]=$value
    origins[$name]=$origin
  done < <(command findo _aliases --with-origin)
  (( complete )) || return 1

  for name in "${(@k)_findo_managed_aliases}"; do
    if (( ${+aliases[$name]} )) && [[ ${aliases[$name]} == ${_findo_managed_aliases[$name]} ]]; then
      if (( ${+_findo_original_aliases[$name]} )); then
        builtin alias -- "$name=${_findo_original_aliases[$name]}"
      else
        builtin unalias -- "$name"
      fi
    fi
  done
  _findo_managed_aliases=()
  _findo_original_aliases=()
  for name in "${(@k)saved}"; do
    if [[ $name == findo ]] || (( ${+galiases[$name]} )); then
      continue
    fi
    if (( ${+aliases[$name]} )); then
      if [[ ${origins[$name]} != zsh-override ]]; then
        continue
      fi
      _findo_original_aliases[$name]=${aliases[$name]}
    fi
    builtin alias -- "$name=${saved[$name]}" && _findo_managed_aliases[$name]=${saved[$name]}
  done
  return 0
}

function _findo_pick {
  emulate -L zsh
  local selected
  if [[ $1 == run ]]; then
    # Capture partials on fd 3 while normal command output goes to stdout.
    {
      selected=$(FINDO_PARTIAL_PROMPT=1 command findo "$@" 3>&1 >&4 && builtin print -rn -- .) || return
    } 4>&1
  elif [[ $1 == history ]]; then
    # Keep the save confirmation and help on stdout, separate from prompt text.
    {
      selected=$(_findo_history_input | FINDO_HISTORY_INPUT=1 FINDO_HISTORY_PROMPT=1 command findo "$@" 3>&1 >&4 && builtin print -rn -- .) || return
    } 4>&1
  elif [[ $1 == ui ]]; then
    selected=$(FINDO_ZSH_PICK=1 FINDO_ALIAS_SNAPSHOT=1 command findo "$@" 3< <(_findo_alias_input) && builtin print -rn -- .) || return
  else
    selected=$(FINDO_ZSH_PICK=1 command findo "$@" && builtin print -rn -- .) || return
  fi
  reply_is_snippet=0
  REPLY=
  if [[ $selected != . ]]; then
    REPLY=${selected%$'\n.'}
    if [[ $REPLY == $'\0'* ]]; then
      reply_is_snippet=1
      REPLY=${REPLY#$'\0'}
    fi
  fi
}

function _findo_review_from_start {
  (( reply_is_snippet )) && { [[ $REPLY == *$'\n'* ]] || (( COLUMNS > 0 && ${#REPLY} >= COLUMNS )); }
}

function _findo_review_buffer_at_start {
  if [[ -n ${_findo_review_buffer-} ]]; then
    if [[ $BUFFER == "$_findo_review_buffer" ]]; then
      CURSOR=0
    fi
    unset _findo_review_buffer
  fi
}

function findo {
  emulate -L zsh
  local arg REPLY previous
  local -i reply_is_snippet
  if [[ $1 == run && -o interactive && -t 0 && -t 1 ]]; then
    _findo_pick "$@" || return
    if [[ -n $REPLY ]]; then
      builtin print -rz -- "$REPLY"
    fi
    return 0
  fi
  if [[ ( $1 == search || $1 == ui || ( $1 == history && -o interactive && -t 0 ) ) && -t 1 ]]; then
    for arg in "$@"; do
      case $arg in
        --) break ;;
        --print|--print=*|--help|-h) command findo "$@"; return ;;
      esac
    done
    local pick_status=0
    _findo_pick "$@" || pick_status=$?
    if [[ $1 == ui ]]; then
      _findo_refresh_aliases
    fi
    (( pick_status == 0 )) || return $pick_status
    if [[ -n $REPLY ]]; then
      if [[ $1 == history ]] || _findo_review_from_start; then
        typeset -g _findo_review_buffer=$REPLY
      fi
      builtin print -rz -- "$REPLY"
    fi
    return 0
  fi

  case $1 in
    aliases)
      FINDO_ALIAS_SNAPSHOT=1 command findo "$@" 3< <(_findo_alias_input)
      return
      ;;
    history)
      if [[ -o interactive && -t 0 ]]; then
        _findo_history_input | FINDO_HISTORY_INPUT=1 command findo "$@"
      else
        command findo "$@"
      fi
      return
      ;;
    import-aliases)
      _findo_alias_input | command findo "$@" || return
      ;;
    add)
      for arg in "${@:2}"; do
        case $arg in
          --) break ;;
          --last|-l|(--last|-l)=(true|True|TRUE|t|T|1)|-l[dhlnt]*)
            previous=${history[$(( HISTCMD - 1 ))]}
            break ;;
        esac
      done
      FINDO_LAST_COMMAND=$previous command findo "$@" || return
      ;;
    edit|rm|restore)
      command findo "$@" || return
      ;;
    config)
      command findo "$@" || return
      for arg in "${@:2}"; do
        case $arg in
          --) break ;;
          --library-path|--library-path=*) _findo_refresh_aliases; return ;;
        esac
      done
      return 0
      ;;
    *)
      command findo "$@"
      return
      ;;
  esac
  _findo_refresh_aliases
}

function _findo_zle_pick {
  emulate -L zsh
  local REPLY
  local -i reply_is_snippet
  zle -I
  if _findo_pick search -- "$BUFFER" && [[ -n $REPLY ]]; then
    BUFFER=$REPLY
    if _findo_review_from_start; then
      CURSOR=0
    else
      CURSOR=${#BUFFER}
    fi
  fi
  zle reset-prompt
}

if [[ -o interactive ]]; then
  zle -N findo-pick _findo_zle_pick
  autoload -Uz add-zle-hook-widget
  zle -N _findo_review_buffer_at_start
  add-zle-hook-widget line-init _findo_review_buffer_at_start
  _findo_refresh_aliases
fi
