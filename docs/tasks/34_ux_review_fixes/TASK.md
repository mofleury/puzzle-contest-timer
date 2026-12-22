Status: done; depends on: none; the UX review's problems are fixed, each covered by a test
Labels:

# 34: Fixes from the UX review

**Goal:** the problems found by the UX review of the whole app (2026-12-22) are fixed.

## Scope
- In: the judge page (subtask 1), then the organizer pages' controls (subtask 2), then the big
  screen, the log and the round cards (subtask 3). Subtask 1 is best done before
  the rehearsal (`07_rehearsal`), and all before the organizer guide (`06_organizer_guide`) describes the screens.
- Not now: what the review could not check. iPhone, Safari and Firefox; the tunnel connected or reconnecting; the judge
  page's clock warning and signed-out screen; a successful import preview; switching and deleting contests; printing.

## Pivots
- 2026-12-22: subtask 2 split in two (02 and 03), to run and review them apart.

## State
The review measured with headless Chrome, whose fallback font is probably wider than those of Windows and phones: cut
texts may be milder there. French was reviewed at the smallest sizes: 360×640 for the judge page, 1024×768 for the
organizer pages.

## Outcome
See each subtask. Left as they were: the text of the member suggestions sits at the top of its row, and in the judges'
full-window display "Fermer" overlaps the last network button when the laptop has two local addresses.
