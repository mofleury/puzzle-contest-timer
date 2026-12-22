Status: todo; depends on: none
Labels:

# 28: An acceptance covers only the event it points to

**Goal:** an acceptance settles the finish as it was when accepted; a later correction of its time or number is checked
again, and flagged again if it is still wrong.

## Done when
- A late finish accepted, then its time corrected to one still late: flagged `late`, out of the ranking until accepted
	again.
- An Accept from a page showing an older version of the finish does not settle the newer one, and the page says so.
- A late finish accepted, then its number corrected: flagged again under the new team if late for it.
- Accept, correct, then undo the correction: flagged again; the organizer accepts again.
- Correcting the round's start leaves its acceptances in effect.
- The item's history shows the replaced acceptance as having no effect.
- `docs/design.md` states the rule.

## Decisions
- An accept or correct event points to the event it accepts or corrects: the judge's or organizer's original, or the
	latest correction. A newer correction is another event, which the acceptance does not reach.
- The pointer is an event ID, given to every event or at least to corrections, not the time order. Why: a line left open
	while the finish is corrected elsewhere would otherwise accept a time never seen, and a laptop clock moved back
	would make an acceptance look older than the correction it accepts. So the page sends the ID of the event it shows.
- Logs already written need not be readable: no one has used the app yet.
- No comparison of values, so no exception for an undone correction: one simple rule over one click saved.
- A start correction does not touch the finish, so nothing special is done for it. If that ever takes extra code or
	corner cases, drop it: accepting again is fine.

## Approach
- Today decisions name the finish or count (`finish_id`, `item_id`), and `Accepted` applies whatever the item's later
	corrections (`src/contest/decisions.go`, `accepted` in `src/contest/flags.go`).
- Events have no ID of their own (`src/contest/events.go`): only finishes and counts do, not corrections.
- `ItemHistory` (`src/contest/history.go`) repeats the latest-wins rule and has to follow.

## State
Not started. Reproduced: a finish accepted at 1:40, corrected to 1:35 (limit 1:30), then moved to another team, stays
accepted with no flag throughout.

## Open questions

## Outcome
(filled when done)
