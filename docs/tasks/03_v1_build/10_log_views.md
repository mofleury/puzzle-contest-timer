Status: done; depends on: 03_v1_build/09_organizer_page; item history, team history and the filterable full log with raw JSON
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
Done: the three views, their tests and the translations are in; `go vet` and the full suite pass.

## Open questions
-

## Outcome
Three read-only pages on the localhost router, plain page loads: `/history/item/{id}`, `/history/team/{number}` and `/log` (a "Log" link was added to the Live page's nav). Code: `src/server/history.go`, `src/web/templates/history.html`, `src/contest/history.go` (`ItemOf`, `DecisionKind`, `ItemHistory`: the events about an item by laptop time, with the decision in effect per kind; none after a judge's cancel). No change to event shapes or existing APIs.
- Item history: time, who, what, what changed (number 81 -> 18, time before -> after, discarded, restored, accepted, cancelled), note and a "current" / "no effect" mark on decisions.
- Team history: the team's `team_added` and its round's start and corrections, then one group per item (original or current number is the team's), items in time order, each linking to its item history.
- Full log: every event in log order; filters number, judge, round and kind (GET form, combinable); a raw JSON toggle per row; a link to the item history when the event targets an item.
- Tests: `src/server/history_test.go` (each view, an overridden decision, a decision made moot by a cancel, number correction before -> after, team picking up a moved item, each filter alone and combined, raw JSON, FR, 404 on the phone routers) and `src/contest/history_test.go`. Choices are in DECISIONS_FOR_REVIEW.md.
