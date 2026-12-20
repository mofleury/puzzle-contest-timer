Status: done; depends on: 03_v1_build/01_skeleton; admin forms for contest, rounds and teams, CSV import, badges, round start and start correction
Labels: ready-for-agent

# 02: Contest setup

**Goal:** the organizer sets up the contest on the admin page (contest, rounds, teams by CSV import or by hand), prints badges, starts each round and corrects a start.

## Done when
- The organizer creates the contest (name, date) and rounds (name, piece total, time limit) from admin forms.
- CSV import with columns number, names, round: numbers assigned when the column is empty; a number already used in
  the contest or an unknown round is refused with a message saying which line, and nothing from that file is added.
- A form adds one team; it works after its round has started (`team_added`).
- A badge page prints one large number per team (print stylesheet).
- **Start** on a round logs the round start with the laptop time; a start correction (new time, note) is logged as
  `round_start_corrected`, and the state's start is the latest correction.
- HTTP tests cover each form, the CSV import (assigned numbers, duplicate refused), the badge page and the start
  correction; all strings come from the EN/FR translation files.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Contest model](../../design.md#contest-model), [Timing](../../design.md#timing) (round start). Plain forms: post, then redirect.

Editing or removing a team after it is added is not decided: leave it out unless it is trivial; if added, it is an
event of its own, never an edit.

## State
Built, uncommitted. `go vet ./...` and `go test -count=1 ./...` pass. Waiting for review.

## Open questions
-

## Outcome
Built, on the localhost router only (the phone routers answer 404): plain forms that POST then redirect (303) to `/`.

| Route | What it does |
| --- | --- |
| `GET /` | Admin page: contest, rounds (pieces, limit, start or Start button, corrected start and note, correction form folded), teams per round, add forms, CSV import (folded), link to badges. |
| `POST /contest` | `name`, `date` (YYYY-MM-DD): `contest_created`; refused if a contest exists. |
| `POST /rounds` | `name`, `piece_total`, `time_limit_minutes`: `round_added` with the next unused `r<n>` id. |
| `POST /teams` | `names`, `round_id`, optional `number` (else the smallest unused number from 1): `team_added`, also after the round started. |
| `POST /teams/import` | multipart field `csv`. Whole file validated first, then one `RecordAll`. |
| `POST /rounds/{id}/start`, `/rounds/{id}/start-correction` | `round_started` (a second press does nothing); `time` (HH:MM:SS or HH:MM, on the date of the current start, in its zone) and `note`: `round_start_corrected`. |
| `GET /badges` | One large number per team, by number, with print CSS (`@media print` in `style.css`). |

APIs later tasks use:
- `contest.RoundStartCorrected{RoundID, StartedAt, Note}` (kind `round_start_corrected`). `Round.StartedAt` is the latest correction by laptop time, else the `round_started` time; `Round.StartCorrected` and `Round.StartNote` tell it was corrected. A correction before the round started is ignored.
- `store.RecordAll(payloads...) ([]Event, error)`: one `eventlog.AppendAll` (one write, one sync, cut back on failure) and one rebuild; all or nothing. `contest.Appender` now also has `AppendAll`.
- Form errors: a refusal redirects to `/?error=<code>&<placeholders>`; the admin page translates `error.<code>` (codes and their placeholders in `errorPlaceholders`, `src/server/admin.go`). Add a code there and in both translation files. Handlers return `refuse(code, name, value...)`; any other error is a logged 500.
- Helpers in `server`: `findRound`, `findRoundByName` (case-insensitive), `usedNumbers`, `smallestUnused`, `sortTeams`.
- Test helpers in `src/server/admin_test.go`: `post`, `postCSV`, `assertRedirect`, `assertRefused`, `setupContest`.
- The admin template now takes `adminView` (`Contest`, `HasContest`, `Rounds`, `Error`); `src/web/web_test.go` mirrors it.

