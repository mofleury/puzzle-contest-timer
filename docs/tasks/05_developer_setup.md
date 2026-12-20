Status: done; depends on: 04_move_sources_to_src; docs/developer_setup.md, plus build.sh and test.sh that need no Go on the PATH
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
Done.

## Open questions
-

## Outcome
- `docs/developer_setup.md`, linked from `CLAUDE.md`: Go (no-root `~/.local/go` or `/usr/local/go`), headless Chrome
  (installed Chrome, or `chrome-headless-shell` with the libraries from apt, or extracted from their .deb packages with a
  launcher), `CHROME_PATH`, building, running (`data/` and `config.json` next to the executable, `go build` not
  `go run`, `-dev` from `src/`), what the tests need and never touch, cross-compiling, macOS notes.
- `build.sh` (all four executables into `dist/`, replacing only the executables so an app run from there keeps its
  data) and `test.sh` (vet, then `go test`, arguments passed through, `./...` when no package is given) at the root;
  both find Go on the `PATH` or in `~/.local/go`, `test.sh` defaults `CHROME_PATH` to `~/.local/chrome/chrome`.
  `/dist/` is ignored by git.
- Checked against this machine's setup (Ubuntu 26.04 WSL, where the sound library is `libasound2t64`); closed without
  a run on a clean WSL, at the user's call.
