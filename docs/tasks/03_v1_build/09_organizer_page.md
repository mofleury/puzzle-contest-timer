Status: todo; depends on: 03_v1_build/04_flags_and_decisions, 03_v1_build/05_judge_signin_and_batch_api
Labels: ready-for-agent

# 09: Organizer page: flags, activity, judges, export

**Goal:** the organizer sees and resolves flags, adds finishes and counts by hand, follows incoming items and judges live, and exports each round as CSV.

## Done when
- A flag list per round, the number of open flags in the page header; each flag shows the item, the reason, the judge,
  the time and the action buttons of its kind (discard, restore, correct the number or time, accept, add the team, add
  a count); each action logs its decision with an optional note, and the flag clears.
- Forms to add a finish and a count by hand (`finish_added`, `count_added`).
- Recent activity: each finish and count with its time and arrival time, marked "arrived late (+12 min)" beyond 30 s.
- Judges panel: name, sign-in time, last message time, latest clock gap (red beyond 1 s), number of items, sign out.
- Organizer views show the judge tap time next to any adjusted or corrected time.
- Live parts refresh every 2 s through the shared fragment script.
- CSV export per round, never blocked: it warns about open flags and marks flagged rows in a column.
- HTTP tests for each action and the export; a rebuild test for the CSV content.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Organizer views](../../design.md#organizer-views), [Flags](../../design.md#flags).

The item, team and full log views are in Log views; leave the links to them for that task.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
