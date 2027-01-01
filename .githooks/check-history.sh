#!/bin/sh
# Checks the recorded message of every commit after BASE up to TIP.
#     sh .githooks/check-history.sh TIP [BASE]
# BASE defaults to the last commit made before the message rules were followed. Those before
# it are published, so they are left as they are. Elsewhere it is the first commit.
set -eu
hooks=$(cd "$(dirname "$0")" && pwd)
before_rules=01823cb9e7a296d501131b3958fae30871fc4b8c
if [ -n "${2:-}" ]; then
    base=$2
elif git merge-base --is-ancestor "$before_rules" "$1" 2>/dev/null; then
    base=$before_rules
else
    base=$(git rev-list --max-parents=0 "$1" | tail -1)
fi
commits=$(git rev-list --reverse "$base..$1")
for commit in $commits; do
    git log -1 --format=%B "$commit" | sh "$hooks/check-message.sh" || {
        echo "in commit $(git log -1 --format='%h %s' "$commit")" >&2
        exit 1
    }
done
