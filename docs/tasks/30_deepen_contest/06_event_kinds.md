Status: done; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/01_item_as_it_stands, 30_deepen_contest/02_decisions_in_contest; each kind states its facts, before and after come from the chain
Labels:

# 06: What an event is about, stated once per kind

**Goal:** each kind of event states its facts once, in `contest`; the log only words them.

## Done when
- The finish or count an event is about, who made it, its note and its kind of decision are stated once per kind.
- An event of a kind that cannot be read back is refused when recorded, not at the next start.
- A finish's history carries the values before and after each correction, taken from the chain of corrections, and
  the log's list and detail pane both show those.
- A test shows the right "before → after" when the laptop clock moved back between two corrections; it fails on
  today's code, else the suspected bug is not one and this file says so.
- A judge PIN shows the organizer as its author in the log, the one made with a new contest included: the log cannot tell
  them apart.
- One test goes through every kind of event.
- The log otherwise unchanged; `./test.sh` passes.

## Approach
- Today: `payloadKinds` (`contest/events.go`), `ItemOf` and `DecisionKind` (`contest/history.go`), `factsOf` and
  `noteOf` (`server/log.go`). A kind missing from one of the last four goes unnoticed; one missing from `payloadKinds`
  is written, then stops the next start.
- `itemRun` (`server/log.go`) works out before and after in the order of its events, laptop time in the detail pane,
  whereas `docs/design.md` says values come from the chain. Found by reading, not reproduced.
- Each kind states its facts through a method of `Payload` (the report, who made it, its note, its kind of decision):
  forgetting one does not compile, whereas a table can miss a row.
- When the chain and the laptop times disagree, the lines stay in laptop-time order and each "before → after" comes from
  the chain: a correction's "before" is the value of the version it names. "102 → 103" may then stand above "101 → 102".
- The wording (`change`, `eventKind`) stays in `server`.

## State
Done.

## Open questions

## Outcome
- `contest/events.go`: `Payload` has a `Facts()` method, stated beside each kind (`events.go`, `judge.go`, `judges.go`,
  `decisions.go`, `screen_key.go`): report, round, author, note, kind of decision. `Encode` refuses a payload `Decode`
  could not give back, so `Record`, `RecordAll` and `RecordFrom` write nothing.
- `contest/history.go`: `ReportHistories(events)` gives every report's history in one pass. Each entry has its position in
  the log and, for a correction, the values before and after it, taken from the chain.
- `server/log.go`: the list and the detail pane word the same entries; `reportRun`, `noteOf` and the kinds in `factsOf`
  are gone.
- The suspected bug was real in the detail pane only: with the clock moved back it showed "81 → 2" then "2 → 18" for 81
  corrected to 18, then 2. The list followed the log's order, so it was right then, and wrong ("?") only when the lines
  of the file were not in the order they were made.
- A cancel naming a count no longer shows the count's decisions as without effect.
- Tests: every kind in `contest/events_test.go`, which fails when a listed kind is missing from it.

Differences from the sketch:
- One method giving a struct instead of one method per fact, with the round as a fifth fact. A new kind must have the
  method to compile; a fact left out of the struct is caught only by the test of every kind.
- `ReportOf`, `DecisionKind` and `ReportHistory` are gone: `Facts()` and `ReportHistories` replace them.
- A payload recorded as a pointer is refused too: it would come back as another type.
- A correction naming a version the log does not have, or itself, shows "?" where a value was guessed from the lines
  before it. So do corrections logged before versions existed (task 28), which already had no effect.

For later subtasks:
- `FinishRecorded.FinishTime()` is the time as recorded: the judge's adjusted time, else the tap.
- The wording of a kind (`change`, `log.kind.*`) is still checked by no test of every kind.
