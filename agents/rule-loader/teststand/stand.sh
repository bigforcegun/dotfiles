#!/usr/bin/env bash
# rule-loader test stand.
#
# Builds a throwaway world in $STAND (default /tmp/rule-loader-stand):
#   repos/game          git repo, origin git@github.com:demo/game.git
#   worktrees/game-wt   worktree of game
#   repos/other         git repo without remote
#   plain               not a repository
# and replays Claude Code / Codex hook events through `rule-loader simulate`
# against the sample store in teststand/store (not your real rules).
#
#   bash teststand/stand.sh            full scenario with explanations
#   QUIET=1 bash teststand/stand.sh    hook stdout only
#   STORE=real bash teststand/stand.sh use ~/.dotfiles/agents/rule-loader instead
set -euo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
STAND=${STAND:-/tmp/rule-loader-stand}
BIN=${BIN:-$(command -v rule-loader || echo "$HOME/go/bin/rule-loader")}
case "$(basename "$STAND")" in
  rule-loader-stand*) ;;
  *) echo "refusing to use STAND=$STAND (basename must start with rule-loader-stand)" >&2; exit 1 ;;
esac
[ -x "$BIN" ] || { echo "rule-loader binary not found; run: go install ./cmd/rule-loader" >&2; exit 1; }

rm -rf -- "$STAND"
mkdir -p "$STAND"/{repos/game/src,repos/other,plain,state}
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
g() { git -C "$1" "${@:2}" >/dev/null 2>&1; }
g "$STAND/repos/game" init -b main
echo 'extends Node' > "$STAND/repos/game/src/player.gd"
g "$STAND/repos/game" add .
g "$STAND/repos/game" -c user.email=s@s -c user.name=stand commit -m init
g "$STAND/repos/game" remote add origin git@github.com:demo/game.git
g "$STAND/repos/game" worktree add -b feature "$STAND/worktrees/game-wt"
g "$STAND/repos/other" init -b main

if [ "${STORE:-}" = real ]; then
  HOME_ARG=()
else
  cp -R "$HERE/store" "$STAND/store"
  HOME_ARG=(--home "$STAND/store")
fi
QUIET_ARG=()
[ "${QUIET:-}" = 1 ] && QUIET_ARG=(--quiet)

GAME=$STAND/repos/game WT=$STAND/worktrees/game-wt OTHER=$STAND/repos/other PLAIN=$STAND/plain
sim() { "$BIN" simulate --state "$STAND/state" "${HOME_ARG[@]}" "${QUIET_ARG[@]}" "$@"; echo; }
step() { printf '\n\033[1m##### %s\033[0m\n' "$*"; }

step "1. Claude starts in the game repo: global + repo-enabled semble; broken opt-in stays out"
sim --harness claude --event session-start --cwd "$GAME" --session c1
step "2. Claude starts in a worktree of the same repo: same rules"
sim --harness claude --event session-start --cwd "$WT" --session c2
step "3. Codex starts in another repo and in a non-repo dir: global only"
sim --harness codex --event session-start --cwd "$OTHER" --session x1 --quiet
sim --harness codex --event session-start --cwd "$PLAIN" --session x2 --quiet
step "4. Claude prompt with a Cyrillic keyword (prefix match): testing rule"
sim --harness claude --event prompt --cwd "$GAME" --session c1 --prompt "Напиши тесты для игрока"
step "5. Claude reads a .gd file: glob rule; the second read injects nothing"
sim --harness claude --event tool --cwd "$GAME" --session c1 --file src/player.gd
sim --harness claude --event tool --cwd "$GAME" --session c1 --file src/player.gd --quiet
step "6. Claude subagent starts: it gets its own copy of the static rules"
sim --harness claude --event subagent-start --cwd "$GAME" --session c1 --agent-id sub1 --agent-type Explore
step "7. Codex edits a .gd file in the worktree via apply_patch: glob rule"
sim --harness codex --event session-start --cwd "$WT" --session x3 --quiet
sim --harness codex --event tool --cwd "$WT" --session x3 --file src/player.gd
step "8. Codex PostCompact resets (prints nothing); the next prompt re-sends static rules"
sim --harness codex --event compact --cwd "$WT" --session x3
sim --harness codex --event prompt --cwd "$WT" --session x3 --prompt "continue" --quiet
step "9. Claude SessionStart after compaction re-sends static rules"
sim --harness claude --event session-start --cwd "$GAME" --session c1 --source compact --quiet

echo "stand: $STAND (state in $STAND/state)"
