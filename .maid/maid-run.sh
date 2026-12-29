#!/bin/zsh -f
# maid-run — hourly Maid pass over ~/Downloads.
#
# Chain: launchd (com.bigforcegun.maid, hourly + RunAtLoad)
#   → bin/applet-launch (retries an applet stuck on its startup screen)
#   → ~/Applications/Maid.app (applet with Full Disk Access; ~/.Trash needs FDA)
#   → this script (inherits FDA while the applet waits)
#   → maid clean with ~/.maid/rules.rb.
# Actions log: ~/.maid/maid.log. Failures: ~/Library/Logs/maid/maid.err.
# The applet turns stderr of a failed run into a notification; a clean run stays silent.
#
# Editing this file does NOT require re-granting FDA. Rebuilding the applet does.

emulate -L zsh
setopt pipefail no_unset

LOGS=$HOME/Library/Logs/maid
mkdir -p $LOGS

# Without FDA the run would half-work (Downloads readable, Trash not): refuse loudly.
if ! probe=$({ ls $HOME/.Trash && ls $HOME/Downloads; } 2>&1 >/dev/null); then
  print "$(date '+%F %T') no Full Disk Access: ${probe//$'\n'/ | }" >>$LOGS/maid.err
  print -u2 "no Full Disk Access for Maid.app"
  exit 1
fi

if ! $HOME/.rvm/wrappers/maid/maid clean --force --silent --rules $HOME/.maid/rules.rb 2>>$LOGS/maid.err; then
  print -u2 "run failed, see ~/Library/Logs/maid/maid.err"
  exit 1
fi
