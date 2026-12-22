Status: todo; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/01_item_as_it_stands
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
- A new judge PIN shows the organizer as its author in the log.
- One test goes through every kind of event.
- The log otherwise unchanged; `./test.sh` passes.

## Approach
- Today: `payloadKinds` (`contest/events.go`), `ItemOf` and `DecisionKind` (`contest/history.go`), `factsOf` and
  `noteOf` (`server/log.go`). A kind missing from one of the last four goes unnoticed; one missing from `payloadKinds`
  is written, then stops the next start.
- `itemRun` (`server/log.go`) works out before and after in the order of its events, laptop time in the detail pane,
  whereas `docs/design.md` says values come from the chain. Found by reading, not reproduced.
- The wording (`change`, `eventKind`) stays in `server`.

## State
Not started.

## Open questions

## Outcome
(filled when done)
