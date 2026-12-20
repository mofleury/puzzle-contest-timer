Status: todo; depends on: 04_move_sources_to_src
Labels:

# 05: Developer setup document

**Goal:** a document that takes a developer from a fresh machine to building the app and passing every test.

## Done when
- A `docs/developer_setup.md` (linked from `CLAUDE.md`) covers, for WSL/Linux at least, macOS if cheap:
  - installing Go (the version in `go.mod`) and putting it on the `PATH`;
  - headless Chrome for the chromedp tests: a regular Chrome or Chromium, or Chrome for Testing's
    `chrome-headless-shell`, and on WSL without root the missing libraries (libnspr4, libnss3, libasound2) extracted
    from their .deb packages next to it with a launcher script; `CHROME_PATH`;
  - building, running (`-dev`, the data folder and `config.json` next to the executable), testing, cross-compiling
    for Windows and macOS;
  - what the tests need and never touch (temporary folders, no ngrok).
- Someone following it on a clean WSL gets `go test ./...` green.

## Approach
Start from what was done on 2026-12-20 (see `docs/tasks/03_v1_build/DECISIONS_FOR_REVIEW.md`, setup lines): Go in
`~/.local/go`, `chrome-headless-shell` 159 in `~/.local/chrome` with the launcher `~/.local/chrome/chrome`. Prefer the
plain way (package manager, sudo) when available, the no-root way as a fallback.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
