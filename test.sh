#!/bin/sh
# Checks the formatting, vets and tests the Go module. Arguments go to go test, package paths relative to src/ and starting with ./ (default ./...).
# Example: ./test.sh ./server/ -run TestJudge -count=1
set -eu

root="$(cd "$(dirname "$0")" && pwd)"

if command -v go >/dev/null 2>&1; then
	go=go
elif [ -x "$HOME/.local/go/bin/go" ]; then
	go="$HOME/.local/go/bin/go"
else
	echo "Go not found: install it (docs/developer_setup.md) or put it on the PATH." >&2
	exit 1
fi

if [ -z "${CHROME_PATH:-}" ] && [ -x "$HOME/.local/chrome/chrome" ]; then
	export CHROME_PATH="$HOME/.local/chrome/chrome"
fi

cd "$root/src"

packages_given=false
for arg in "$@"; do
	case "$arg" in ./*) packages_given=true ;; esac
done
if [ "$packages_given" = false ]; then
	set -- "$@" ./...
fi

unformatted="$("$(dirname "$(command -v "$go")")/gofmt" -l .)"
if [ -n "$unformatted" ]; then
	echo "Not gofmt-formatted (run gofmt -w on them, from src/):" >&2
	echo "$unformatted" >&2
	exit 1
fi

"$go" vet ./...
"$go" test "$@"
