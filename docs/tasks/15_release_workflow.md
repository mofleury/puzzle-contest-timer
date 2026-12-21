Status: todo; depends on: none
Labels:

# 15: Release workflow

**Goal:** pushing a version tag publishes a GitHub Release with a ready-to-run download per platform, so anyone
landing on the repository can get the app without Go.

## Done when
- A GitHub Actions workflow runs on a pushed `v*` tag: `./test.sh` (headless Chrome on the runner), then `./build.sh`,
  then a GitHub Release for the tag with one zip per `dist/` platform folder (Windows, macOS Apple Silicon, macOS
  Intel, Linux), named with the version and platform (`puzzle-contest-timer-v0.1.0-windows.zip`).
- Each zip holds the executable, `LICENSE` and a `THIRD_PARTY_NOTICES.txt` with the licences of the Go modules built
  into the app (MIT and BSD require their notices to travel with the binaries; chromedp is test-only).
- The executable knows its version (stamped at build time, `-ldflags "-X main.version=…"`; `dev` for a local build)
  and shows it somewhere an organizer can read it.
- The steps to cut a release (tag, push, check the release page) are in `docs/developer_setup.md`.
- A first release is published and one zip downloaded and started.

## Approach
`build.sh` stays the one build: the workflow calls it, so a release and a local build cannot drift. Binaries are
unsigned: the first start's SmartScreen and Gatekeeper warnings are for the quick start (task 16) and the organizer
guide (task 06) to explain. Repository is public, MIT licensed (2026-12-21).

## State
Not started.

## Open questions
- Where the version shows (organizer page footer, `--version`, the startup log line).
- Whether `THIRD_PARTY_NOTICES.txt` is generated in the workflow (e.g. `go-licenses`) or committed and checked by a
  test against `go.mod`.

## Outcome
(filled when done)
