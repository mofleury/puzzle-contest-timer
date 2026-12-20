# Decisions for review

Decisions taken while the user was away during the v1 build, for the user to review. Each line: the date, the task,
the decision, why. Once reviewed, a kept decision moves to `docs/design.md` (if it is design) or stays in its task's
Outcome, and its line is deleted here.

- 2026-12-20, setup: Go 1.27.5 installed user-locally in `~/.local/go` (no sudo, `PATH` not changed); commands call
  `~/.local/go/bin/go`. Why: Go was not installed in WSL. Add it to your `PATH` if you want it in your shell.
- 2026-12-20, setup: each build task is committed on `master` once reviewed and its tests pass, one commit per task, so
  each can be reviewed or reverted alone. Why: you are away and the next tasks build on the previous ones.
- 2026-12-20, 05: Judge sign-in and batch API depends on Flags and organizer decisions (not only Rebuild and ranking),
  since the batch reply carries flags. The Skeleton defines the setup event kinds so Contest setup and Rebuild and
  ranking can run in parallel.
- 2026-12-20, 01: Go module path `github.com/mofleury/puzzle-contest-timer`, from the git remote.
