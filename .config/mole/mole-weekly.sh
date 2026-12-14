#!/bin/zsh -f
emulate -L zsh
setopt pipefail no_unset

STATE=$HOME/.local/state/mole-weekly
LOGS=$HOME/Library/Logs/mole-weekly
mkdir -p $STATE $LOGS

BASELINE=$STATE/categories.txt
STAMP=$STATE/last-success
MIN_AGE=$(( 6 * 86400 ))

categories() {
  sed 's/\x1b\[[0-9;]*[a-zA-Z]//g' | sed -n 's/^  ○ \(.*\)$/\1/p' |
    sed 's/ · .*//; s/, .*//' | sort -u
}

if [[ ${1:-} == --accept ]]; then
  eval "$(/opt/homebrew/bin/brew shellenv zsh)"
  mo clean --dry-run </dev/null 2>&1 | categories >| $BASELINE
  print "baseline updated: $(wc -l < $BASELINE | tr -d ' ') categories"
  exit 0
fi

LOG=$LOGS/$(date +%Y-%m-%d_%H%M).log
exec 3>&1 >>$LOG 2>&1
say() { print -u3 -- "$1"; print -- "== $1"; }

print "== start $(date)"

if head -c1 "$HOME/Library/Application Support/com.apple.TCC/TCC.db" >/dev/null 2>&1; then
  FDA=yes
else
  FDA=no
fi
print "FDA=$FDA"
if [[ -e $STATE/probe-only ]]; then
  rm -f $STATE/probe-only
  say "FDA probe: $FDA"
  exit 0
fi

if [[ -e $STATE/force ]]; then
  rm -f $STATE/force
elif [[ -e $STAMP ]] && (( $(date +%s) - $(stat -f %m $STAMP) < MIN_AGE )); then
  print "skip: last success $(stat -f %Sm $STAMP)"
  exit 0
fi

eval "$(/opt/homebrew/bin/brew shellenv zsh)"
for t in mo uv pnpm bun go npm pip3; do
  command -v $t >/dev/null || { say "Mole weekly: нет $t в PATH — прогон отменён"; exit 0; }
done

mo clean --dry-run </dev/null >| $STATE/dry-run.txt 2>&1
categories < $STATE/dry-run.txt >| $STATE/categories.new
if [[ ! -s $BASELINE ]]; then
  say "Mole weekly: нет baseline категорий — запусти mole-weekly.sh --accept"
  exit 0
fi
NEW=$(comm -13 $BASELINE $STATE/categories.new)
if [[ -n $NEW ]]; then
  print "new categories:\n$NEW"
  say "Mole weekly: новые категории ($(print -r -- $NEW | paste -sd, -)) — прогон отменён. Проверь и запусти mole-weekly.sh --accept"
  exit 0
fi

mo clean </dev/null >| $STATE/last-run.txt 2>&1
rc=$?
cat $STATE/last-run.txt
removed=$(sed 's/\x1b\[[0-9;]*[a-zA-Z]//g' $STATE/last-run.txt | sed -n 's/^Removed: //p' | tail -1)
if (( rc == 0 )); then
  touch $STAMP
  say "Mole weekly: удалено ${removed:-?}${${FDA:#yes}:+ (без FDA!)}"
else
  say "Mole weekly: mo clean rc=$rc, см. $LOG"
fi
