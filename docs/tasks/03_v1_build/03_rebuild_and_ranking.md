Status: todo; depends on: 03_v1_build/01_skeleton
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
Not started.

## Open questions
-

## Outcome
(filled when done)
