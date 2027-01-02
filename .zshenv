# ==== SESSION: кто запустил шелл: human / agent / program ====

session_detect() {
    typeset -g SESSION_MODE=human SESSION_AGENT= SESSION_PROGRAM= SESSION_LAUNCHER=standalone

    if [[ -n $TMUX && -o interactive && -t 0 ]]; then
        return
    fi

    if [[ -n $CLAUDECODE ]]; then
        SESSION_AGENT=claude
    elif [[ -n $CODEX_THREAD_ID || -n $CODEX_CI ]]; then
        SESSION_AGENT=codex
    elif [[ -n $OPENCODE ]]; then
        SESSION_AGENT=opencode
    elif [[ -n $ANTIGRAVITY_AGENT ]]; then
        SESSION_AGENT=antigravity
    elif [[ -n $AI_AGENT || -n $PASEO_AGENT_ID ]]; then
        SESSION_AGENT=other
    elif [[ -n $VSCODE_RESOLVING_ENVIRONMENT ]]; then
        SESSION_PROGRAM=vscode
    elif [[ -n $MCPPROXY_DAEMON ]]; then
        SESSION_PROGRAM=mcpproxy
    fi

    if [[ -n $SESSION_AGENT ]]; then
        SESSION_MODE=agent
    elif [[ -n $SESSION_PROGRAM ]]; then
        SESSION_MODE=program
    fi

    if [[ -n $PASEO_AGENT_ID ]]; then
        SESSION_LAUNCHER=paseo
    fi
}

session_is_human() { [[ $SESSION_MODE == human ]] }
session_is_agent() { [[ $SESSION_MODE == agent && ( -z $1 || $SESSION_AGENT == "$1" ) ]] }
session_is_program() { [[ $SESSION_MODE == program && ( -z $1 || $SESSION_PROGRAM == "$1" ) ]] }
session_is_paseo() { [[ $SESSION_LAUNCHER == paseo ]] }

session_describe() {
    print -r -- "mode=$SESSION_MODE agent=${SESSION_AGENT:--} program=${SESSION_PROGRAM:--} launcher=$SESSION_LAUNCHER login=$options[login] interactive=$options[interactive]"
}

session_detect


# ==== HOST: где запустили: mac / linux ====

if [[ -z ${HOST_TYPE+x} ]]; then
    HOST_TYPE=unknown
    [[ -f ~/.hosttype ]] && HOST_TYPE=$(<~/.hosttype)
fi

if [[ -z ${HOST_OS+x} ]]; then
    case $OSTYPE in
    darwin*) HOST_OS=mac ;;
    linux*) HOST_OS=linux ;;
    *) HOST_OS=UNKNOWN ;;
    esac
fi

export HOST_OS HOST_TYPE


# ==== VARS: переменные по темам ====

# terminal
export TERMINAL=alacritty
export WINIT_HIDPI_FACTOR=1
export WORDCHARS='*?_.[]~&!#$%^(){}<>'

# tools
export DIFFPROG='nvim -d'
export RIPGREP_CONFIG_PATH="$HOME/.config/ripgrep/config"
export PASSWORD_STORE_CHARACTER_SET='a-zA-Z0-9~!@#$%^&*()-_=+[]{};:,.<>?'
export PASSWORD_STORE_GENERATED_LENGTH=40

# go
export GOPROXY=https://proxy.golang.org,direct
export GOPRIVATE=github.com/KosyanMedia
case $HOST_OS in
mac) export GOPATH="$HOME/go" ;;
linux) export GOPATH="$HOME/.go" ;;
esac

# python
if [[ $HOST_OS == mac ]]; then
    export UV_PYTHON=3.13
fi

# node
export NVM_DIR="$HOME/.nvm"

# ruby
export rvm_silence_path_mismatch_check_flag=1
source ~/.rvm/environments/default 2>/dev/null

# android
export ANDROID_SDK_ROOT="$HOME/.android/sdk"

# homebrew
if [[ $HOST_OS == mac ]]; then
    export HOMEBREW_PREFIX=/opt/homebrew
fi

# endless-library
export ELD_ROOT="$HOME/Projects/llm-workspace/endless-library"

# opencode
export OPENCODE_DISABLE_EXTERNAL_SKILLS=1
export OPENCODE_DISABLE_CLAUDE_CODE=1

# antigravity
export AGY_CLI_AUTO_COMPACT_OVERRIDE=230K

# oh-my-pi
export PI_CONFIG_FILES="$HOME/.dotfiles/.config/omp/omp_hack.yml"

# ssh-agent
if [[ $HOST_OS == linux && -z $SSH_AUTH_SOCK ]]; then
    export SSH_AUTH_SOCK="$XDG_RUNTIME_DIR/ssh-agent.socket"
fi

# backups
if [[ $HOST_OS == linux ]]; then
    export BUP_DIR="$HOME/encfs/private/backups/bup/"
fi


# ==== PATH: общий список, потом хост поверх ====

# keep PATH entries unique (nested shells re-prepend below, this dedups)
typeset -U path PATH

# common
path=(
    $HOME/.local/bin
    $GOPATH/bin
    ${KREW_ROOT:-$HOME/.krew}/bin
    $HOME/.cargo/bin
    $HOME/.node_modules/bin
    $HOME/bin
    $path
    $HOME/.rvm/bin
    $HOME/Opt/ring/bin
)

# host
case $HOST_OS in
mac)
    path=(
        # brew rustup is keg-only: cargo/rustc proxies live here, not in ~/.cargo/bin
        $HOMEBREW_PREFIX/opt/rustup/bin
        $HOMEBREW_PREFIX/opt/go/bin
        $HOMEBREW_PREFIX/bin
        $HOMEBREW_PREFIX/sbin
        $path
        /usr/local/bin
        /Applications/Obsidian.app/Contents/MacOS
    )
    ;;
linux)
    path=(
        $path
        /usr/local/go/bin
    )
    ;;
esac

export PATH
export MANI_CONFIG="$HOME/.config/mani/mani.yaml"


# ==== HISTORY: где живёт история ====

export SHELL_SESSIONS_DISABLE=1
export SHELL_SESSION_HISTORY=0

# Never export the real history path. A partially initialized child zsh can
# otherwise inherit it with a small/default SAVEHIST and rewrite this file.
HISTFILE="$HOME/.zsh_history_bfpc"
typeset +x HISTFILE
HISTSIZE=1000000000
SAVEHIST=1000000000


# ==== MODE: что разное у human / agent / program ====

case $SESSION_MODE in
human)
    export EDITOR=nvim VISUAL=nvim
    [[ -z ${TERM_SESSION_ID+x} ]] && TERM_SESSION_ID=$(uuidgen)
    ;;
agent)
    export EDITOR=true VISUAL=true GIT_EDITOR=true
    export PAGER=cat GIT_PAGER=cat
    setopt NO_NOMATCH
    if [[ -n ${ZSH_EXECUTION_STRING+x} ]]; then
        setopt SH_WORD_SPLIT
    fi
    ;;
program)
    export EDITOR=nvim VISUAL=nvim
    ;;
esac
