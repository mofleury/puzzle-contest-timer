Status: todo; depends on: 03_v1_build/09_organizer_page
Labels: ready-for-agent

# 10: Log views

**Goal:** the organizer inspects the log: one item's history, one team's history, and the full log with filters and raw JSON.

## Done when
- **Item history**: every event touching one finish or count, in order, with its time, who (judge or organizer), what
  changed (before → after) and which decision is current; opened from a flag, a ranking row or the activity feed.
- **Team history**: the same for everything about one number; opened from a ranking row.
- **Full log**: every event, filterable by number, judge, round and event kind; each event viewable as raw JSON.
- HTTP tests for each view, including a decision that no longer has effect (overridden by a later one or by a cancel).

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Organizer views](../../design.md#organizer-views). Read-only views.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
