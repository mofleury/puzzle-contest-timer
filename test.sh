#!/bin/sh
# Checks the formatting, vets and tests the Go module: the Go-only tests first (go test -short), then, if they pass,
# the browser tests (the tests of the *_browser_test.go files, which skip themselves under -short).
# Arguments go to go test, package paths relative to src/ and starting with ./ (default ./...). With -short, only the
# Go-only tests run.
# Examples: ./test.sh -count=1; ./test.sh -short; ./test.sh ./server/ -run TestJudge -count=1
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
short=false
run_given=false
for arg in "$@"; do
	case "$arg" in
	./*) packages_given=true ;;
	-short | -short=true) short=true ;;
	-run | -run=*) run_given=true ;;
	esac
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

if [ "$short" = true ]; then
	"$go" test "$@"
	exit
fi

"$go" test -short "$@"

browser_tests="$(find . -name '*_browser_test.go' -exec sed -n 's/^func \(Test[A-Za-z0-9_]*\)(.*/\1/p' {} + | paste -sd '|' -)"
if [ -z "$browser_tests" ]; then
	exit
fi
echo "Go-only tests passed; now the browser tests."
if [ "$run_given" = true ]; then
	"$go" test "$@"
else
	"$go" test -run "^($browser_tests)\$" "$@"
fi
