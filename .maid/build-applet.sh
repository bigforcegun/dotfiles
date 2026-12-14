#!/bin/zsh -f
# One-time build of ~/Applications/Maid.app, the wrapper that gets Full Disk Access.
# WARNING: rebuilding changes the signature → FDA must be granted again
# (System Settings → Privacy & Security → Full Disk Access → "+" → Maid).
# Change behaviour in maid-run.sh, not here.
set -e
APP=$HOME/Applications/Maid.app
SCRIPT=$HOME/.dotfiles/.maid/maid-run.sh

[[ -e $APP ]] && { print "exists: $APP (remove it by hand if a rebuild is really needed)"; exit 1; }
mkdir -p $HOME/Applications

# The applet waits for the script (FDA is inherited while it lives) and never shows dialogs.
# A failed run surfaces its stderr as a notification; a clean run is silent.
osacompile -o $APP <<EOF
set r to ""
try
	do shell script "/bin/zsh -f " & quoted form of "$SCRIPT"
on error errMsg
	set r to errMsg
end try
if r is not "" then display notification r with title "Maid"
EOF

PL=$APP/Contents/Info.plist
# osacompile may omit CFBundleIdentifier: drop whatever is there, then add ours.
/usr/libexec/PlistBuddy -c "Delete :CFBundleIdentifier" $PL 2>/dev/null || true
/usr/libexec/PlistBuddy -c "Add :CFBundleIdentifier string com.bigforcegun.maid" $PL
/usr/libexec/PlistBuddy -c "Add :LSUIElement bool true" $PL   # no Dock icon
codesign --force --deep --sign - $APP
codesign --verify --verbose $APP
print "built: $APP"
