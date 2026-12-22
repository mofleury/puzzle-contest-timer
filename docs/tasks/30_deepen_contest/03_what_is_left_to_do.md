Status: active; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/02_decisions_in_contest
Labels:

# 03: What is left to do, as a contest result

**Goal:** `contest` gives the to-do lines and their counts at a chosen moment; every page reads that one result.

## Done when
- `contest.ToDoAt(state, now)` gives the ordered to-do lines (a flag, or a round's teams with no result) and
  their counts by round and in total.
- The header, the contest menu, the round cards, the list and its filters all take their counts from it.
- A round's stage and the end of its time limit are each worked out in one place: `Round.Stage(now)` and
  `Round.LimitEnd()`.
- Order, counts, and teams still to count only from the time limit on are tested in `contest` with a chosen time.
- Pages unchanged; `./test.sh` passes.

## Approach
- Today: `roundStage`, `teamsWithNoResult`, `openActions`, `roundsOpen`, `openToDo` and `newToDoView`
  (`server/rounds.go`). `newToDoView` counts its own lines, apart from `openActions.lines`.
- Start plus time limit is written in `contest/flags.go` (twice) and `server/rounds.go`; `server/screen.go` compares
  with the limit too.
- The line:

  ```go
  type ToDoLine struct {
  	RoundID  string       // empty for an unknown number
  	Flag     *Flag        // either a flag...
  	NoResult []RankedTeam // ...or the round's teams with no result
  }
  ```

- The clock comes from the server's `Now` (subtask 02).
- `docs/design.md` (Organizer views) gives the rules to keep: the order of the lines, one line per round for its teams
  with no result, counts that count lines.
- Tests to move or lighten: `TestToDoOrderAndCountsWithTeamsStillToCountAsOneLine`,
  `TestTeamsStillToCountWaitForTheTimeLimit`.

## State
Not started.

## Open questions

## Outcome
(filled when done)
