#!/usr/bin/env bash
# Builds the game for Windows from WSL and installs it where Windows runs it
# natively (WebView2; much faster than the WSL GUI):
#   C:\Users\<you>\CyclingSim\cycling-sim.exe   (+ data\, the committed data files)
#   %AppData%\CyclingSim\cycling_sim.db          (copied from WSL only if absent:
#                                                 a rebuild never touches your save)
# Usage (repo root): scripts/install-windows.sh [windows-user]   (default: $USER)
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
export PATH=$HOME/go_install/go/bin:$HOME/go/bin:$PATH
WIN_USER=${1:-$USER}
WIN_HOME=/mnt/c/Users/$WIN_USER
[ -d "$WIN_HOME" ] || { echo "no Windows user folder $WIN_HOME (pass the Windows user name)"; exit 1; }
DEST=$WIN_HOME/CyclingSim
APPDATA=$WIN_HOME/AppData/Roaming/CyclingSim

wails build -platform windows/amd64 -clean
mkdir -p "$DEST/data" "$APPDATA"
cp build/bin/cycling-sim.exe "$DEST/"
git ls-files data | while read -r f; do mkdir -p "$DEST/$(dirname "$f")"; cp "$f" "$DEST/$f"; done

SRC_DB=${CYCLING_SIM_DB:-$HOME/.config/CyclingSim/cycling_sim.db}
if [ -e "$APPDATA/cycling_sim.db" ]; then
  echo "Kept the Windows database ($APPDATA/cycling_sim.db)."
elif [ -e "$SRC_DB" ]; then
  sqlite3 "$SRC_DB" ".backup '$APPDATA/cycling_sim.db'"
  echo "Copied the WSL database to $APPDATA/cycling_sim.db."
fi
echo "Installed: C:\\Users\\$WIN_USER\\CyclingSim\\cycling-sim.exe (double-click it)"
