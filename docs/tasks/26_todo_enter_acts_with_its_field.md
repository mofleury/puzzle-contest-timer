Status: todo; depends on: none
Labels:

# 26: Enter in a to-do panel's field acts with that field's button

**Goal:** pressing Enter in a field of a to-do line's panel does what the button beside the field does, never the
panel's first button.

## Done when
- On a `late` flag, a time typed then Enter corrects the time; the finish is not accepted.
- The same for each field with its own button (new number, new time, pieces): Enter acts with that button.
- Enter in the note keeps doing the panel's main action, as today.
- Browser test: a `late` flag, a time typed, Enter, the time corrected and not accepted.

## Consequence
- A finish arrives after the time limit and is flagged `late`. The organizer opens the line, types the right time in
	the new time field and presses Enter, which feels natural. The finish is accepted with its old time instead: the
	team keeps a late finish, ranked on the wrong time. Nothing looks wrong: the line greys out as decided, as after a
	correction. Undo stays offered until the next reload, and the log shows the acceptance, but only if the organizer
	looks.
- In the other panels (first button by flag):
	- `dup`, `unknown` (finish): Enter in the new number corrects the number, right by chance; Enter in the note
		corrects it with an empty number.
	- `beforeStart`: Enter in the note corrects the time to the value already in the field.
	- `counted`: Enter in the note adds a count with no pieces.
	- `hasFinish` and count flags with no field: Enter in the note discards the item; likely meant, the form's own action.

## Approach
- Cause: Enter submits a form with its first submit button, whatever the field (HTML implicit submission), and
	`rounds.js` sends `event.submitter`. On a `late` flag (`src/web/templates/rounds.html`, the `data-decide` form)
	the first button is Accept, so Enter in the new time accepts the finish with its old time.
- The log's folds had the same problem: `src/web/static/log.js` sends such a submission again with the button of the
	field's own row (`.fold-row`), from the submit event. The to-do panel's rows are `.todo-field`. Share the fix or
	repeat it, whichever keeps each page's script standing alone (`CODING_CONVENTIONS.md`, Components).
- `rounds.js` posts with `fetch` rather than a page load: the submitter has to be right before `submit()` builds the
	request.

## State
Not started. Found from task 24's lesson; the organizer recalls a corrected time seemingly ignored, then Enter seemingly
accepted, which fits.

## Open questions
- The "seemingly ignored" part may be a second thing: a time corrected to one still past the time limit keeps the
	`late` flag (`src/contest/flags.go`), so the line comes back after the reload. Check whether the panel says so;
	if not, say it (a new task if it grows).

## Outcome
(filled when done)
