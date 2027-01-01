# ==== MODE: agent и program дальше не идут ====

case $SESSION_MODE in
agent|program)
    unset HISTFILE
    SAVEHIST=0
    return
    ;;
esac


# ==== HISTORY: закрепляем историю после /etc/zshrc ====

# Own history file: /etc/zshrc hardcodes HISTFILE=~/.zsh_history & SAVEHIST=1000,
# so any shell that skips this .zshrc trims ~/.zsh_history (decoy). Our real
# history lives here and is re-pinned AFTER /etc/zshrc ran, so it stays safe.
# Keep HISTFILE process-local: a child zsh with incomplete startup must not
# inherit the real file while using a different SAVEHIST.
HISTFILE=~/.zsh_history_bfpc
typeset +x HISTFILE
HISTSIZE=1000000000
SAVEHIST=1000000000
setopt EXTENDED_HISTORY


# ==== PLUGINS: промпт, prezto, плагины, дополнение ====

# FIXME: fuck fuck fuck
# https://stackoverflow.com/questions/25614613/how-to-disable-zsh-substitution-autocomplete-with-url-and-backslashes
# https://github.com/ohmyzsh/ohmyzsh/issues/5499
DISABLE_MAGIC_FUNCTIONS=true

autoload -Uz add-zsh-hook

include () {
    [[ -f "$1" ]] && source "$1"
}

source ~/.zsh/prompt.zsh

# TODO: разобраться с комбинацией prezto+antibody - что настраиваешь сам, что через презто, когда надобно инклудить файлы
zstyle ':antidote:compatibility-mode' 'antibody'
source $HOMEBREW_PREFIX/opt/antidote/share/antidote/antidote.zsh
source ~/.zsh/prezto.zsh
source ~/.zsh/zsh-notify.zsh
source ~/.zsh/antibody.zsh
source ~/.zsh/completions.zsh
source ~/.zsh/environment.zsh


# ==== USER: клавиши, алиасы, fzf, ssh ====

source ~/.zsh/keybindings.zsh
source ~/.zsh/aliases/aliases.zsh
source ~/.zsh/aliases/git.zsh
source ~/.zsh/aliases/kube.zsh
source ~/.zsh/fuzzy.zsh
source ~/.zsh/ssh.zsh
