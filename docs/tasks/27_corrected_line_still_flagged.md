Status: done; depends on: none; a line still flagged after a decision stays open, with its new reason and Undo
Labels:

# 27: A corrected line that is still flagged stays to do

**Goal:** a to-do line greys out as decided only when its flag is settled; a correction that leaves the item flagged
says so and keeps the line open to decide.

## Done when
- A `late` finish corrected to a time still past the limit: the line stays to do, and says the time was corrected and
	why the finish is still flagged, with the corrected values.
- The same for a new number that is unknown or already has a finish, and a time still before the round's start.
- A correction that settles the flag greys the line with Undo, as today.
- Browser test: a `late` finish corrected to a time still late, then accepted, with no reload in between.

## Principle
Only an explicit Accept or Discard, or the organizer's own count, settles a flag by itself. A correction never does: the
corrected item is checked again like any other.

## Approach
- Cause: `showDecided` (`src/web/static/rounds.js`) greys the line after any decision that is not refused, and a
	decided line is kept through the live refreshes (`isKept`), so the still open flag shows only after a reload.
	Meanwhile the line offers only Undo.
- The answer to a decision (`decided`, `src/server/organizer.go`) does not say whether the item is still flagged; the
	flags computed after recording do (`contest.FlagByItem`).

- Decided: the page finds out by itself. After a decision on a flag line (`.todo-flag`) is recorded, `rounds.js` fetches
	the to-do list at once; if it still holds that line, the item is still flagged: the line takes the fresh content
	(reason, values, buttons), stays open, and shows what was done, that it is still flagged, and Undo. Else it greys as
	today. Why: this also covers a decision on the other item (discarding the earlier finish), with no change to the
	server's answer.
- The line must stay in view even if its round changed (a number with no team) while the list is filtered.
- If that fetch fails, grey the line as today.

## State
Done.

## Open questions

## Outcome
In `src/web/static/rounds.js`, a decision or an Undo on a flag line fetches the list at once. Still in it: the line takes
the fresh content, stays open with "…, but still flagged" and Undo, and keeps its place and stays shown under the filter
it was decided in, even if its round changed. Closing it keeps the notice and Undo until the reload. A list asked for
before a decision never replaces a newer one. Undo goes back one decision only. Browser tests in
`src/server/organizer_browser_test.go`; the behaviour is in `docs/design.md`.

A line already greyed stays greyed if something else flags its item again later, until a reload.
