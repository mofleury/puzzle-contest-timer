Status: todo; depends on: 03_v1_build/03_rebuild_and_ranking
Labels: ready-for-agent

# 04: Flags and organizer decisions

**Goal:** the rebuild computes the six flags with their provisional rules and applies every organizer decision, latest wins.

## Done when
Rebuild tests:
- Each of the six flags (`dup`, `unknown`, `late`, `counted`, `hasFinish`, `early`) is raised by the facts it describes
  and ranks the item by its provisional rule; a count next to a late finish that is not accepted is not flagged.
- Each decision event acts as described and clears the flag it resolves: `finish_discarded`, `count_discarded`,
  `finish_restored`, `count_restored`, `finish_number_corrected`, `finish_time_corrected`, `item_accepted`,
  `finish_added`, `count_added`.
- An accepted late finish ranks after every finisher within the limit, and any count for the team is ignored.
- Latest wins per kind of decision on an item, by laptop time, whatever the order of the events in the log.
- A judge's cancel removes the finish whatever was decided about it before.
- Flags clear when the facts change: a start correction brings a late finish within the limit; `team_added` makes an
  unknown number known. A number correction onto a team that already finished raises `dup`.
- The state exposes, per item, its flag code and the values a judge's phone needs to word it (for example the number,
  the other judge and the time for `dup`).

## Approach
Read `CODING_CONVENTIONS.md` first.

Design: [Event log and flags](../../design.md#event-log-and-flags), especially the flag table and the ordering rules.

Flags are computed on every rebuild, never stored. Each decision carries the ID of the item it acts on, the laptop
time and an optional note.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
