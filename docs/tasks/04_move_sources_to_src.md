Status: todo; depends on: none
Labels:

# 04: Move the sources to src/

**Goal:** the Go sources live in `src/`, so the repository root holds only the docs and project files.

## Done when
- `go.mod`, `main.go` and every package (`config`, `contest`, `eventlog`, `internal`, `server`, `tunnel`, `web`) are in
  `src/`, moved with `git mv` so their history follows.
- The module path is unchanged (`github.com/mofleury/puzzle-contest-timer`), so no import changes.
- `go vet ./...` and the full test suite (with `CHROME_PATH`) pass from `src/`.
- `-dev`, which reads `./web` from the working directory, still works when run from `src/`, and wherever it is
  documented says so.
- `.gitignore` entries for the build output, `data/` and `config.json` still match.
- `CLAUDE.md`, `docs/design.md` and the task files that name source paths are updated.

## Approach
`go.mod` goes into `src/` (the module root is `src/`), rather than keeping it at the root and importing
`.../src/contest`: import paths stay clean and Go tools run from `src/`. Do it between tasks, with nothing in flight on
other branches or worktrees, in one commit.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
