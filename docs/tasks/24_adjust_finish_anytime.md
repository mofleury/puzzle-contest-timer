Status: todo; depends on: none
Labels:

# 24: Adjust a finish anytime

**Goal:** the organizer can correct a finish or a count at any moment, not only while it is flagged and in the to-do
list, and add one for a team that has none, from the log (journal in French).

## Done when
- In the log's detail pane, the selected item and each item of the team section have a fold, "Correct this finish…"
	or "Correct this count…", with the item's current state beside it (number and finish time, discarded, or cancelled
	by its judge; a cancelled one has no controls). Open, it offers what the to-do list offers: for a finish the time
	and the number, for a count a count of your own, and discard, or restore once discarded, with a note.
- A team without a result (no finish or count that counts) gets two folds under its result line: "Add a finish…" and
	"Add a count…". A team with a result gets none: its fix is a correction of its item.
- A number typed in the log's Number filter shows that team in the detail pane (over the team a link marked); typing
	lets go of the event selected before. Several teams can thus be filled in a row without going back to the ranking.
- A correction or an addition made there is recorded as the to-do list's are, shows in the item's history, the
	ranking follows, and the page comes back as it was (filters, selection).
- Works for a finish that was never flagged and for one whose flag was already decided.
- Both languages; the French layout fits at the smallest supported screen.
- Browser tests: a correction of an unflagged finish from the log, and a finish added for a team with no events
	reached by typing its number.

## Approach
- Prototype: branch `prototype/24-adjust-finish`, commit `c9bada7` (variants A to D, a seed contest, how to run it).
	Variant **B** won. Rejected: corrections in the ranking (a discarded finish has no row to restore it from, a
	flagged one may have none, the panel is too narrow for the fields); an open panel on the selected item only (the
	team's other items need a detour); buttons opening dialogs (a modal for each fix).
- The server needs nothing new for the corrections: `src/server/organizer.go` (`doDecide`) takes `correct-time`,
	`correct-number`, `discard` and `restore` for any finish or count by ID, flagged or not. `/add/finish` and
	`/add/count` must redirect to their `back` field (today `/`), as `/items/...` already does.
- Rewrite rather than copy the prototype: it hardcodes a shared Enter-key fix, duplicates the controls in
	`rounds.html`, and carries the `HasResult` and `Back` fields on `logTeamView` without tests.
- Wording: the prototype's `p24.*` texts are drafts; propose options (`UX_GUIDELINES.md`).

## State
Prototype done and decided (above); building not started.

## Open questions
- The list's empty text with a team filtered ("No event matches. Clear the filters…") misleads when the team simply has
	no events yet: say so instead, e.g. "No event for team 7 yet".
- The Number filter searches only the current tab's round: a number of another round shows the team in the pane but
	an empty list. Jump to the team's round tab?

## Outcome
(filled when done)
