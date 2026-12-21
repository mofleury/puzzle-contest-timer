#!/bin/sh
# Builds the app for every target laptop into dist/, one folder per platform.
# Only the executables are replaced: an app run from dist/ keeps its data/ and config.json across rebuilds.
# The executables show VERSION (a release tag such as v0.1.0), dev when it is unset.
set -eu

root="$(cd "$(dirname "$0")" && pwd)"
dist="$root/dist"
version="${VERSION:-dev}"

if command -v go >/dev/null 2>&1; then
	go=go
elif [ -x "$HOME/.local/go/bin/go" ]; then
	go="$HOME/.local/go/bin/go"
else
	echo "Go not found: install it (docs/developer_setup.md) or put it on the PATH." >&2
	exit 1
fi

cd "$root/src"

build() {
	echo "building $1 ($2/$3), version $version"
	GOOS="$2" GOARCH="$3" CGO_ENABLED=0 "$go" build -trimpath -ldflags "-X main.version=$version" -o "$dist/$1/$4" .
}

build windows windows amd64 puzzle-contest-timer.exe
build macos-arm darwin arm64 puzzle-contest-timer
build macos-intel darwin amd64 puzzle-contest-timer
build linux linux amd64 puzzle-contest-timer

echo "done: $dist"
