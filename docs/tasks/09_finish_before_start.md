Status: done; depends on: none; a finish before its round's start is flagged beforeStart, out of the ranking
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
Done.

## Outcome
- `src/contest/flags.go`: flag `beforeStart` on every finish whose time is before its started round's start. Provisional
  rule (the organizer, 2026-12-21): out of the ranking, like an unaccepted late finish; the team's counts then count
  as for a non-finisher. The dup and late checks look only at the team's finishes after the start, so a real finish
  after an early tap counts with no misleading dup flag. `Flag.Start` carries the round's start.
- Organizer's to-do line (`src/web/templates/rounds.html`, `src/server/rounds.go`): "Finished before the start
  ({start}): the time or the start is wrong.", with Correct the time, Discard, and a link "Correct the round's start"
  that opens the round's ranking panel with its start correction unfolded (`data-open-details` in
  `src/web/static/rounds.js`). No Accept: accepting a finish before the start means nothing.
- Judge API sends `start` in a flag; the judge's list words it "Before {round}'s start ({time})."
- `docs/design.md` unchanged: no principle changed.
