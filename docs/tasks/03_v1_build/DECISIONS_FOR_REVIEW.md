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
- 2026-12-20, setup: headless Chrome for the chromedp tests: Chrome for Testing's `chrome-headless-shell` 159 in
  `~/.local/chrome`, with the three missing system libraries (libnspr4, libnss3, libasound2) extracted there from
  their .deb packages (no root). Launcher: `~/.local/chrome/chrome`. Chromedp tests find Chrome through the
  `CHROME_PATH` environment variable, else chromedp's default lookup, and fail with a clear message when none is
  found (never skip silently, so missing browser coverage shows). Why: no Chrome in WSL, no sudo.
- 2026-12-20, 01: the localhost and local network routers share one socket on `:8080`; `server.LocalPort` picks the
  router by the address the connection came in on (loopback: localhost router). Why: binding `127.0.0.1:8080` and
  `0.0.0.0:8080` together fails on Linux, and binding each network address misses a Wi-Fi joined after the start.
- 2026-12-20, 01: event log format: `data/events.jsonl`, one line `{"at": laptop time, "kind": "team_added", "data":
  {...}}` per event. The rebuild sorts by `at`; events with the same `at` keep their log order. Why: simple, readable,
  and the order follows the laptop time as the design asks.
- 2026-12-20, 01: on open, a last line without its newline (a write cut short by a crash, never acknowledged) is
  dropped and cut from the file. Why: restarting must always be safe.
- 2026-12-20, 01: a sixth, test-only package `internal/testlog` gives tests a logger that fails the test on an error
  record. Why: "a test that logs an error fails" across every package's tests.
- 2026-12-20, 01: page language: `?lang=` (kept in a cookie), else the cookie, else the browser's Accept-Language,
  else the page's default (English for laptop pages). Why: the simplest way to offer both languages on every page.
- 2026-12-20, 01: a round is identified by a `round_id` string chosen by whoever records `round_added`; a team's number
  is an int; the round start is the `round_started` event's laptop time, and a second Start is ignored. Why: the
  docs do not say; a repeated press must not move the clock.
- 2026-12-20, 03: a finish or count is matched to a team by its number alone; with several live finishes for one number the earliest counts, with several counts the latest by counted_at (ties: greater ID). Why: clean input is assumed; flags come in task 04.
- 2026-12-20, 03: elapsed of a round not started is 0 and a finish before the start counts as 0. Why: simplest total function; the UI will not rank an unstarted round.
- 2026-12-20, 03: ties inside a rank group are listed by team number. Why: deterministic order.
- 2026-12-20, 02: a start correction replaces `Round.StartedAt` and sets `StartCorrected`/`StartNote`; the original start stays only in the log. Why: the state needs one start; views that show the original can read the events later.
- 2026-12-20, 02: the correction note is optional, and a correction needs a started round. Why: a mandatory note would block the organizer in a hurry.
- 2026-12-20, 02: round names must be unique (case-insensitive); the contest can be created once; numbers must be whole numbers above 0. Why: the CSV matches rounds by name and the number tells the round.
- 2026-12-20, 02: the CSV file is uploaded as multipart (field `csv`), a UTF-8 BOM is accepted, header names are case-insensitive and columns may be in any order, blank lines are skipped, names are required. Why: Excel writes a BOM; simplest robust reading.
- 2026-12-20, 02: no edit or removal of teams or rounds. Why: not decided; the task says to leave it out.
