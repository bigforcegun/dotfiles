#!/bin/zsh -f
set -e
APP=$HOME/Applications/MoleWeekly.app
SCRIPT=$HOME/.dotfiles/.config/mole/mole-weekly.sh

[[ -e $APP ]] && { print "exists: $APP"; exit 1; }
mkdir -p $HOME/Applications

osacompile -o $APP <<EOF
set r to ""
try
	set r to do shell script "/bin/zsh -f " & quoted form of "$SCRIPT"
end try
if r is not "" then display notification r with title "Mole weekly"
EOF

PL=$APP/Contents/Info.plist
/usr/libexec/PlistBuddy -c "Add :CFBundleIdentifier string com.bigforcegun.mole-weekly" $PL
/usr/libexec/PlistBuddy -c "Add :LSUIElement bool true" $PL
codesign --force --deep --sign - $APP
codesign --verify --verbose $APP
print "built: $APP"
