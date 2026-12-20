Status: todo; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame
Labels:

# 04: Log view

**Goal:** the Journal for investigating: a tab per round, a list with a detail panel (`DESIGN.md`, The log is a list
with a detail panel, a tab per round).

## Done when
- A tab per round plus one for what has no round; each lists its events newest first, the sender in a column of its
  own, rows one line high, filters (number, sender, kind) applied at once (L12, L10).
- Tapping an event shows beside the list the history of its finish or count and its team, columns lined up (L13), with
  Restore where the feed had it.
- A number tapped anywhere (to-do line, ranking, log) opens its round's tab with that team's events marked, and a way
  back.
- The activity feed of Live and the item and team history pages are folded in; one title per page.
- `./test.sh` passes, with chromedp tests of a tab, a filter, and the detail panel.

## Approach
An event's tab is its round, or that of its item's current number (a finish for 42 corrected to 24 is Solo's),
derived when the log is read (`DESIGN.md`, One setup file and one event log).

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
