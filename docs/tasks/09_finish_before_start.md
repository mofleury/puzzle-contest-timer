Status: todo; depends on: none
Labels:

# 09: Finish before the start

**Goal:** a finish whose time is before its round's start is flagged for the organizer instead of counting as 0:00:00.

## Done when
- A finish timed before its round's start is flagged, worded on the organizer views and the judge's list, with the
  organizer's actions settled with them (correct the time, correct the start, discard).
- The new flag and its provisional rule are in `src/contest/flags.go` (and `ranking.go`); `docs/design.md` (Flags)
  lists no flag codes and changes only if the flag changes a principle.
- `./test.sh` passes.

## Approach
Found in the organizer rework's UX review (task 08, done): on Duos, team 6's finish tapped 5 minutes before the round's start showed
0:00:00, ranked first, with no flag. It happens when the start is pressed late or corrected later, or with a judge's
clock off. Read the flag rules in `src/contest` first.

## State
Not started.

## Open questions
- What is its provisional rule until decided: counts as 0:00:00, or out of the ranking like a late finish?

## Outcome
(filled when done)
