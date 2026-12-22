Status: done; depends on: none; corrections and additions in folds of the log's detail panel, the Number filter shows the team typed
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
Done.

## Open questions
- The Number filter searching only the open round tab: task 25 (`25_log_number_any_round`).

## Outcome
- `src/server/log.go`: `itemFix` and `newItemFix` give each finish or count of the detail panel (selected item and the
	team's items) a fold with its current state; `logTeamView.CanAdd` offers "Add a finish…" and "Add a count…" to a
	known team without a result; a number typed in the filter chooses the team shown; `EmptyTeam` says "No event for
	team N yet." when the team filtered has none. The old restore button became part of the fold.
- A finish its judge cancelled shows its state but no controls (a restore or correction would change nothing); before,
	it offered Restore when also discarded.
- `src/server/organizer.go`: `/add/finish` and `/add/count` go back to their `back` field, like `/items/...`.
- `src/web/templates/log.html` (`item_fix`, `team_add`), `src/web/static/log.js`, styles `.log-fold`, `.fold-panel`,
	`.fold-row`; texts `log.correct_*`, `log.state_*`, `log.add_*`, `log.empty_team` in both languages.
- Learned: a form with several actions submits with its first button on Enter, whatever the field. `log.js` sends such
	a submission again with the button of the field's own row, from the submit event (a test browser's Enter arrives as
	two events, and a form ignores `requestSubmit` while it handles a submission, hence the deferred call). The to-do
	list's panels have the same first-button behaviour.
- Tests: `log_test.go` (corrections flagged or not, add folds only without a result, the typed number), `organizer_test.go`
	(add forms go back), `log_browser_test.go` (an unflagged finish corrected from the log, including Enter in the number
	field; a finish added for a team reached by typing its number).
