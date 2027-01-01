# ==== PATH RESTORE: macOS сдвинула PATH в /etc/zprofile, возвращаем наверх brew и ruby ====

if [[ $HOST_OS == mac ]]; then
    eval "$($HOMEBREW_PREFIX/bin/brew shellenv)"
    source ~/.rvm/environments/default 2>/dev/null
fi


# ==== MODE: human: тема, tmux; остальным ничего ====

case $SESSION_MODE in
human)
    export THEME_OS_MODE="$(~/.local/bin/dark-notify -e </dev/null)"
    source ~/.zsh/autorun-tmux.zsh
    # [[ -s ~/.rvm/scripts/rvm ]] && source ~/.rvm/scripts/rvm
    ;;
agent|program)
    # PASS
    ;;
esac
