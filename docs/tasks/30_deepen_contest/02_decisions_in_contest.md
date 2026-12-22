Status: done; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/01_item_as_it_stands; Store.Decide checks and records; typed times land on the right day
Labels:

# 02: Deciding on a finish or count, inside contest

**Goal:** `contest` takes an organizer's decision, then refuses it or records it and gives what undoes it.

## Done when
- These rules are in `contest`: only a finish has a number or time to correct, a decision about another version than
  the current one is refused, a correction makes the new version's ID, and what undoes each decision.
- The handlers of `organizer.go` only read the form, call `contest`, and word the answer in JSON or as a redirect.
- The stale check still runs under the store's lock.
- The rules are tested in `contest`, concurrent decisions included; HTTP tests remain for the forms and answers.
- The day of a typed time follows `DESIGN.md` (The day of a typed time), as one function of `contest` for the laptop and
  one for the judge page. Tests cover, for each line of its table, a time across midnight, and a finish from a phone
  set to a wrong date.
- `server` gets its clock as a required `Now` function and calls `time.Now` nowhere; the tests of its pages can choose
  the time.
- `roundView` and `newRoundView` (`admin.go`), which nothing uses, are gone, and the comments of `doCorrectStart` and
  `timeOfDayOn` no longer say the time is read in the start's zone.
- Visible changes, in English and French:
  - the confirmation of a time corrected or a finish added gives the time and the elapsed time, "Time corrected:
    00:10:00 (2:10:00)"; no elapsed time when the round has not started or the number is of no team;
  - the Rounds tab warns, without refusing, when a time limit is over 24 hours: corrected times may then fall on the
    wrong day.
- `docs/design.md` (Timing) states the rule of the day and its limit.
- `./test.sh` passes.

## Approach
- Today it is all in `doDecide`, `aboutVersion` and `exactOrTimeOfDay` (`server/organizer.go`); `Store.Record` logs a
  stale correction without complaint. `docs/design.md` (Event log and flags) states the version rule.
- Refusals: `contest.Refusal` exists, and `server` already words refusals from their code.
- The shape:

  ```go
  decided, err := store.Decide(reportID, contest.Decision{
  	Action: contest.CorrectTime, Version: version, TimeOfDay: typed, Note: note,
  })
  ```

  `decided.Undo` is itself a `Decision`, holding the exact time, or nil. The Store checks and records under one lock and
  makes the IDs. `AddFinish`, `AddCount` and `CorrectStart` are Store operations of the same kind; correcting a start
  still has no Undo.
- `Store.Record` stays for the other events and for tests; it does not check decisions.
- The judge page's rule is `parseTimeOfDay` (`web/static/judge/app.js`).
- Tests to move: most of `server/decisions_test.go`, and the table
  `TestFlagActionsLogTheirDecisionWithTheNoteAndClearTheFlag`.

## State
Done.

## Open questions

## Outcome
- `contest/decide.go`: `Store.Decide`, `AddFinish`, `AddCount`, `CorrectStart`, with `Action`, `Decision`, `Decided`. All
  check and record under the Store's lock. `contest/timeofday.go`: the day of a typed time (`closestTimeOfDay`,
  `finishReference`) and `LongestSureTimeLimit`. Tests beside them; `server` keeps those of forms, wording and pages.
- `server/organizer.go` and `doCorrectStart` only read forms and word answers. `parseTimeOfDay` (`judge/app.js`) has the
  same rule of the day.
- `server.Deps.Now` is required; `apptest.NewDepsAt(t, now)` gives the pages and the contest log a chosen clock.
- The warning over 24 h is in Setup, tab "Contest and rounds" (`setup.html`, `setup.js`).
- `docs/design.md` (Timing) has the rule and its limit.

Choices and differences from the sketch:
- `Decision` has both `TimeOfDay` (typed) and `Time` (exact, sent back by an Undo; wins when set).
- `Decided` gives the report as it now stands, `Elapsed` with `HasElapsed`, and `Undo`. The report's ID, needed to send
  the Undo, is in `Decided.Report`.
- The confirmation gives no elapsed time either for a finish before its round's start: it would read 0:00:00.
- At equal distance (12 h) the reference's own day is taken.
- The judge page's cache name (`judge-v1`) is not bumped: it never was for a change of these files, since the service
  worker asks the laptop first and replaces what it cached.

For later subtasks:
- `State.round(id)` and `State.roundOfNumber(number)` are private in `contest/state.go`; `server` still has `findRound`.
- `contest.RefusedStale` replaces the server's `reportStale`.
- `CorrectStart` gives only an error.
