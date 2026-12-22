Status: todo; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/01_item_as_it_stands
Labels:

# 02: Deciding on a finish or count, inside contest

**Goal:** `contest` takes an organizer's decision, then refuses it or records it and gives what undoes it.

## Done when
- These rules are in `contest`: only a finish has a number or time to correct, a decision about another version than
  the current one is refused, a correction makes the new version's ID, and what undoes each decision.
- The handlers of `organizer.go` only read the form, call `contest`, and word the answer in JSON or as a redirect.
- The stale check still runs under the store's lock.
- The rules are tested in `contest`, concurrent decisions included; HTTP tests remain for the forms and answers.
- The day a typed time falls on is one rule, in one place, as decided below.
- `roundView` and `newRoundView` (`admin.go`), which nothing uses, are gone, and the comments of `doCorrectStart` and
  `timeOfDayOn` no longer say the time is read in the start's zone.
- `./test.sh` passes.

## Approach
- Today it is all in `doDecide`, `aboutVersion` and `exactOrTimeOfDay` (`server/organizer.go`); `Store.Record` logs a
  stale correction without complaint. `docs/design.md` (Event log and flags) states the version rule.
- Refusals: `contest.Refusal` exists, and `server` already words refusals from their code.
- Tests to move: most of `server/decisions_test.go`, and the table
  `TestFlagActionsLogTheirDecisionWithTheNoteAndClearTheFlag`.

## State
Not started.

## Open questions
- For the user: on which day is the time of a finish added by hand? Today it is the current day, so a finish added the
  day after its round is a day late, and `TestAddByHandLogsAFinishAndACountWithServerMadeIDs` expects that. A corrected
  time uses the finish's own date. Proposal: the date of the round's start; the current day if the number is of no team
  or the round has not started.

## Outcome
(filled when done)
