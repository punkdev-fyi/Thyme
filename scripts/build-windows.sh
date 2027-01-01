#!/bin/sh
# Builds the release programs for Windows into FOLDER and checks their size.
#     sh scripts/build-windows.sh FOLDER
set -eu
[ $# -eq 1 ] && [ -d "$1" ] || { echo "name the folder to build into" >&2; exit 1; }
folder=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$folder/thyme_amd64.exe" ./cmd/thyme
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$folder/thyme_arm64.exe" ./cmd/thyme
go run ./tools/sizecheck "$folder/thyme_amd64.exe" "$folder/thyme_arm64.exe"
