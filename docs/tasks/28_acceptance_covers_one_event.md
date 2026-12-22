Status: done; depends on: none; corrections form a chain, an acceptance covers one version of the finish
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
- The pointer is an ID, not the time order. Why: a line left open while the finish is corrected elsewhere would
	otherwise accept a time never seen, and a laptop clock moved back would make an acceptance look older than the
	correction it accepts.
- A finish's **version** is the ID of its last correction, else its own ID; a count's is its own ID. Only corrections
	need a new ID, in their payload.
- A time or number correction stores the version it corrects, so an item's corrections, of both kinds, form one chain.
	The current values come from walking that chain, not from comparing laptop times.
- An acceptance, or its withdrawal, stores the version it is about, and counts only while that version is current.
	Between an acceptance and a withdrawal of the same version, and between discards and restores, the latest by laptop
	time still wins.
- Every accept and correct request, Undo included, sends the version its page shows. Another version than the current
	one, or none, is refused with a message, checked under the store's lock (`RecordFrom`), so a chain never forks. The
	to-do line then shows the finish as it now is. Discards and restores are about the whole item: no version.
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
Done.

## Open questions

## Outcome
Corrections carry their own `id` and the version they correct (`corrects`); acceptances and withdrawals carry the
`version` they are about. One function (`decisionsInEffect`, `src/contest/decisions.go`) decides what is in effect, for
the state and for the item's history. The pages send `version`; another one, or none, answers 422 with `stale` and logs
nothing. The to-do line then takes the finish as it now is, keeping what was typed, or greys with the message if the
finish is no longer flagged. The Log page now shows refusals: it showed none before. The rule is in `docs/design.md`.

After the laptop clock moved back, an item's history still lists its events by laptop time, so the "before" value of a
correction can be wrong there; which one is in effect is right.
