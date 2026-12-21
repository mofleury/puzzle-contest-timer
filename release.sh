#!/bin/sh
# Packs a release: builds with build.sh, then zips each dist/ platform folder's executable with LICENSE and the
# licences of the Go code built into it and the quick start demo CSVs, into dist/release/puzzle-contest-timer-<version>-<platform>.zip.
# Usage: ./release.sh v0.1.0
set -eu

if [ $# -ne 1 ]; then
	echo "usage: $0 <version, e.g. v0.1.0>" >&2
	exit 1
fi
version="$1"
root="$(cd "$(dirname "$0")" && pwd)"
dist="$root/dist"
out="$dist/release"

if command -v go >/dev/null 2>&1; then
	go=go
elif [ -x "$HOME/.local/go/bin/go" ]; then
	go="$HOME/.local/go/bin/go"
else
	echo "Go not found: install it (docs/developer_setup.md) or put it on the PATH." >&2
	exit 1
fi

VERSION="$version" "$root/build.sh"

rm -rf "$out"
mkdir -p "$out"
notices="$out/THIRD_PARTY_NOTICES.txt"

cd "$root/src"

# The MIT and BSD licences require their notice to travel with the binaries. Only the modules compiled into the app
# count (go list -deps leaves test-only ones such as chromedp out), on every target platform, plus the Go standard
# library, which is in every executable.
modules="$(for target in windows/amd64 darwin/arm64 darwin/amd64 linux/amd64; do
	GOOS="${target%/*}" GOARCH="${target#*/}" "$go" list -deps \
		-f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' .
done | sort -u)"

notice() {
	found=false
	for file in "$2"/LICENSE* "$2"/LICENCE* "$2"/COPYING* "$2"/NOTICE* "$2"/PATENTS*; do
		[ -f "$file" ] || continue
		found=true
		printf '================================================================================\n%s (%s)\n\n' "$1" "$(basename "$file")"
		cat "$file"
		printf '\n'
	done
	if [ "$found" = false ]; then
		echo "no licence file for $1 in $2" >&2
		exit 1
	fi
}

{
	printf 'Puzzle contest timer %s is built with the following third-party software.\n\n' "$version"
	notice "Go standard library $("$go" env GOVERSION)" "$("$go" env GOROOT)"
	while read -r module dir; do
		notice "$module" "$dir"
	done <<MODULES
$modules
MODULES
} >"$notices"

for platform in windows macos-arm macos-intel linux; do
	exe="puzzle-contest-timer"
	[ "$platform" = windows ] && exe="puzzle-contest-timer.exe"
	zip="$out/puzzle-contest-timer-$version-$platform.zip"
	python3 -m zipfile -c "$zip" "$dist/$platform/$exe" "$root/LICENSE" "$notices" "$root/docs/demo"
	echo "packed $zip"
done
