#!/bin/sh
# Every check, then the builds. The hooks run this on a copy, and CI runs it too.
#     ./build.sh [race]
# race runs the tests under the race detector, which needs a C compiler and does not exist on
# windows/arm64. TESTING.md lists the checks that only CI runs.
set -eu
cd "$(dirname "$0")"

# A Git program started from the desktop may not have the shell's PATH.
if ! command -v go >/dev/null 2>&1; then
    PATH="$PATH:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin"
    export PATH
    command -v go >/dev/null 2>&1 || { echo "Go is not installed, or not on PATH" >&2; exit 1; }
fi

output=$(mktemp -d "${TMPDIR:-/tmp}/thyme-build.XXXXXX")
trap 'rm -rf "$output"' EXIT

for script in build.sh .githooks/*.sh .githooks/commit-msg .githooks/pre-commit .githooks/pre-push .githooks/tests/*.sh; do
    sh -n "$script"
done

unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || { echo "not formatted with gofmt:" "$unformatted" >&2; exit 1; }

# The import boundary check, the network import check and the prose scan.
go run ./tools/repocheck

# Installed for the host first: with go run, GOOS would also cross compile staticcheck itself.
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
staticcheck_binary="$(go env GOPATH)/bin/staticcheck"

# Every operating system on every host, because each run sees only the files its GOOS selects.
# Without cgo, darwin selects the stub, which must keep building.
GOOS=windows go vet ./...
GOOS=windows "$staticcheck_binary" -checks all ./...
GOOS=linux go vet ./...
GOOS=linux "$staticcheck_binary" -checks all ./...
GOOS=darwin CGO_ENABLED=0 go vet ./...
GOOS=darwin CGO_ENABLED=0 "$staticcheck_binary" -checks all ./...

if [ "${1:-}" = race ]; then
    CGO_ENABLED=1 go test -race -count=1 ./...
else
    go test -count=1 ./...
fi

# Everything, the tools included, builds for both Windows processors.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath ./...
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath ./...

# The release builds exactly as README.md gives them, checked against the size budget.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$output/thyme_amd64.exe" ./cmd/thyme
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$output/thyme_arm64.exe" ./cmd/thyme
go run ./tools/sizecheck "$output/thyme_amd64.exe" "$output/thyme_arm64.exe"

# The real macOS shell builds only on a Mac. The app bundle is left to CI, because macOS
# remembers every Thyme.app it sees and then confuses a throwaway one with the installed one.
if [ "$(uname)" = Darwin ]; then
    go vet ./...
    "$staticcheck_binary" -checks all ./...
    MACOSX_DEPLOYMENT_TARGET=13.0 go build -trimpath -ldflags "-s -w" -o "$output/thyme" ./cmd/thyme
    go run ./tools/sizecheck "$output/thyme"
fi
echo "build.sh: every check passed"
