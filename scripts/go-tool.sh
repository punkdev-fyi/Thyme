#!/bin/sh
# Installs a Go program at a fixed version and prints where it is.
#     sh scripts/go-tool.sh PACKAGE@VERSION
# It is built for this machine first, because go run with GOOS set would cross compile the
# tool itself. GOBIN, which mise may set, is where Go puts it when it is set.
set -eu
go install "$1"
folder=$(go env GOBIN)
[ -n "$folder" ] || folder=$(go env GOPATH)/bin
package=${1%@*}
printf '%s\n' "$folder/${package##*/}"
