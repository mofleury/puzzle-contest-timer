Status: done; depends on: 30_deepen_contest/07_open_points, 30_deepen_contest/02_decisions_in_contest; ToDoAt gives the lines and every count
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
Done.

## Open questions

## Outcome
- `contest/todo.go`: `ToDoAt(state, now)` gives `ToDo`, its `Lines` in order, `Total()` and `InRound(roundID)` (lines,
  flags, teams with no result). Counts are taken from the lines. Tests in `contest/todo_test.go`.
- `contest/state.go`: `Round.Stage(at)` and `Round.LimitEnd()`; `contest/flags.go` uses them for an early count and a
  flag's limit end.
- `server/rounds.go` only words the lines; it, `header.go`, `contestmenu.go` and `screen.go` work out no stage.
- `server/rounds_test.go`: order and counts are lightened to what the pages show; one test, with a chosen clock, checks
  the cards, list, header, contest menu and big screen just before and at the limit.

Choices and differences from the sketch:
- The contest menu shows no to-do count, only whether a round is running: it reads `Round.Stage`.
- The big screen had its own comparison with the limit; it turned at the same moment, so it reads `Round.Stage` too.
- A late finish keeps its own rule (elapsed time to the whole second, over the limit), which is not the round's stage.
- `LimitEnd()` is zero while the round is not started.

For later subtasks:
- `noRoundKey` ("none", the filter of the unknown numbers) stays in `server`; in `contest` their round ID is empty.
- The Rounds page works out the to-do list once for its cards and list, and the header once more with its own reading of
  the clock, as before.
