#!/bin/sh
# Builds Thyme, puts it in Applications and restarts it.
#     sh scripts/install-macos.sh
# A build that fails leaves the installed app alone and running.
set -eu
cd "$(dirname "$0")/.."
[ "$(uname)" = Darwin ] || { echo "this installs the macOS app, so it needs a Mac" >&2; exit 1; }

app=/Applications/Thyme.app
output=$(mktemp -d "${TMPDIR:-/tmp}/thyme-install.XXXXXX")
trap 'rm -rf "$output"' EXIT

MACOSX_DEPLOYMENT_TARGET=13.0 go build -trimpath -ldflags "-s -w" -o "$output/thyme" ./cmd/thyme
# Straight into place, because macOS remembers every Thyme.app it sees and would confuse a
# temporary one with this one. macbundle swaps it in only once it is ready.
go run ./tools/macbundle "$output/thyme" "$app"
codesign --verify --strict "$app"

# Only the installed Thyme, never a copy run from elsewhere.
running() { pgrep -U "$(id -u)" -f "^$app/Contents/MacOS/Thyme" || true; }
for process in $(running); do
    kill "$process"
done
waited=0
while [ -n "$(running)" ]; do
    [ "$waited" -lt 10 ] || { echo "the new Thyme is installed, but the old one has not closed: choose Quit Thyme, then open it" >&2; exit 1; }
    sleep 1
    waited=$((waited + 1))
done
open "$app"
echo "Thyme is installed and restarted. Check that Open at Login is still ticked."
