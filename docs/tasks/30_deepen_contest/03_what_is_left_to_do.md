Status: todo; depends on: 30_deepen_contest/07_open_points
Labels:

# 03: What is left to do, as a contest result

**Goal:** `contest` gives the to-do lines and their counts at a chosen moment; every page reads that one result.

## Done when
- `contest` gives, for a state and a time, the ordered to-do lines (a flag, or a round's teams with no result) and
  their counts by round and in total.
- The header, the contest menu, the round cards, the list and its filters all take their counts from it.
- A round's stage and the end of its time limit are each worked out in one place, in `contest`.
- Order, counts, and teams still to count only from the time limit on are tested in `contest` with a chosen time.
- Pages unchanged; `./test.sh` passes.

## Approach
- Today: `roundStage`, `teamsWithNoResult`, `openActions`, `roundsOpen`, `openToDo` and `newToDoView`
  (`server/rounds.go`). `newToDoView` counts its own lines, apart from `openActions.lines`.
- Start plus time limit is written in `contest/flags.go` (twice) and `server/rounds.go`; `server/screen.go` compares
  with the limit too.
- `docs/design.md` (Organizer views) gives the rules to keep: the order of the lines, one line per round for its teams
  with no result, counts that count lines.
- Tests to move or lighten: `TestToDoOrderAndCountsWithTeamsStillToCountAsOneLine`,
  `TestTeamsStillToCountWaitForTheTimeLimit`.

## State
Not started.

## Open questions

## Outcome
(filled when done)
