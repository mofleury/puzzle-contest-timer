Status: done; depends on: 03_v1_build/01_skeleton; judge finish, cancel and count events stored by ID, ranking computed after the rebuild, independent of arrival order
Labels: ready-for-agent

# 03: Rebuild and ranking

**Goal:** the `contest` rebuild turns judge finishes, cancels and counts into each round's ranking, the same whatever order the messages arrived in.

## Done when
Rebuild tests (plain Go, events in, state out):
- The judge message events (finish, cancel, count) as the batch endpoint will log them; a cancel removes its finish.
- Finish time: the judge's adjusted time if any, else the judge tap time (organizer corrections come in Flags and
  organizer decisions). Elapsed time from the round's start.
- Ranking: finishers by time, fastest first, then non-finishers by pieces placed, highest first; pieces placed derived
  from pieces remaining and the round's piece total; equal values share a rank (1, 2, 2, 4); teams with neither a time
  nor a count listed last, unranked; times to the second.
- Shuffled orders of the same judge messages give the same ranking.

## Approach
Read `CODING_CONVENTIONS.md` first.

Design: [Contest model](../../design.md#contest-model) (ranking, counts), [Timing](../../design.md#timing),
[Rebuilding the state](../../design.md#rebuilding-the-state), [Messages and sending](../../design.md#messages-and-sending) (message fields).

Pure code, no files and no HTTP. Conflicting items (a number finished twice, a count for a team with a finish, a late
finish) are handled by Flags and organizer decisions; here, assume clean input, but keep the state shaped so the flags
can be computed over it.

## State
Built, uncommitted. `go vet ./...` and `go test -count=1 ./...` pass. Waiting for review.

## Open questions
-

## Outcome
Built in `src/contest/judge.go` and `src/contest/ranking.go`, tests in `src/contest/ranking_test.go`.

- Event kinds `finish_recorded` (finish_id, number, tap_time, adjusted_time optional, clock_gap_ms, judge),
  `finish_cancelled` (id, finish_id, judge), `count_recorded` (id, number, pieces, mode `placed`|`remaining`, judge,
  counted_at). Their `apply` only stores into `State.Finishes` (by finish_id), `State.Cancels` (by finish_id) and
  `State.Counts` (by id), so the rebuild's laptop-time order does not matter to them. The maps are nil until used.
- Derived, computed over the whole state: `LiveFinishes(state) []Finish` (not cancelled, by `Finish.Time()` then
  finish ID), `Finish.Time()` (adjusted else tap), `Elapsed(round, finish)` (from `round.Start()`, truncated to the
  second, never negative, 0 if not started), `Count.PiecesPlaced(pieceTotal)`.
- `Ranking(state, roundID) []RankedTeam` with `RankedTeam{Rank, Number, Names, Finished, Elapsed, Counted,
  PiecesPlaced, FinishID, CountID}`: finishers, then counted non-finishers, then unranked (rank 0, by number);
  ranks 1, 2, 2, 4. Tasks 04 (flags) read `State.Finishes/Cancels/Counts` directly; the row's FinishID/CountID say
  which item was used. Task 02's start correction plugs into `Round.Start()`.
- Teams are matched to messages by number alone (a message carries no round).
