Status: todo; depends on: none
Labels:

# 24: Adjust a finish anytime

**Goal:** the organizer can correct a finish (its time, its number, or discard it) at any moment, not only while it is
flagged and in the to-do list.

## Done when
- From the log (journal in French), a selected finish, or a finish in a selected team's detail, offers its corrections:
	time, number, discard (and restore once discarded).
- A correction made there is recorded as a correction like the to-do list's, shows in the item's history, and the
	ranking follows.
- Works for a finish that was never flagged and for one whose flag was already decided.
- Both languages, and browser tests covering a correction of an unflagged finish from the log.

## Approach
- Today: corrections are offered only in the rounds view's to-do list, for flagged items; once decided, the line
	leaves the list. Following the links (a team's number, a ranking line) leads to the log (`src/web/templates/log.html`,
	`.log-detail`), which shows the item's history and only a restore button.
- The server side may already be enough: `src/server/organizer.go` (the item decision handler) takes `correct-time`,
	`correct-number`, `discard` and `restore` for any finish by ID, with an undo; check it does not require a flag.
- Counts: whether to offer the same for a count (discard, a new count) is to settle while prototyping.
- Where the controls go and how they look is not settled: **prototype first** (the `prototype` skill), the log's detail
	pane being the first candidate, then follow `UX_GUIDELINES.md`.

## State
Not started; needs a UI prototype before building.

## Open questions
- Is the log's detail pane the right place, or should the ranking or the team also offer it?
- Same for counts?

## Outcome
(filled when done)
