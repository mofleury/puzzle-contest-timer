Status: done; depends on: 30_deepen_contest/07_open_points; the to-do list's rules are a pure module, tested alone
Labels:

# 04: The to-do list's behaviour, apart from its DOM

**Goal:** the rules of the to-do list on the Rounds page are a pure JavaScript module; `rounds.js` fetches, renders and
handles focus.

## Done when
- A module without DOM or fetch takes the list as it is and what happened (list refreshed, decided, refused as stale,
  undone, filter chosen) and gives the next list: order of the lines, state, message and Undo of each.
- A line's state is held there only, not in CSS classes, maps and a property of the element.
- Its rules are tested by importing the module in a blank page, without the server, as
  `TestJudgeReducerInTheBrowser` does.
- Browser tests through the server remain for focus, typed text and Enter.
- Enter acting with the field's own button is written once, for `rounds.js` and `log.js`.
- The server still builds the lines' HTML (`docs/design.md`, Front-end stack).
- Behaviour unchanged; `./test.sh` passes.

## Approach
- Today the state is in the classes `open` and `decided`, `decidedUnder`, `stillFlagged`, `line.undo`, `filter`, and
  `requests` with `newest`. `showFlagDecided`, `showFlagStale` and `showFlagUndone` repeat the same steps with small
  differences, in an order that matters.
- Precedents: `web/static/judge/judge.js` and `sender.js`.
- The cut: `next = reduce(list, { type: "refreshed", request, lines })`, a line being
  `{ id, round, open, decided, message, undo, decidedUnder }`. The module also holds the filter and which request is
  the newest. `rounds.js` keeps the server's HTML, the typed text, the focus and the fetches.
- One Enter rule for both pages: the button of the field's own row, else the form's primary button, else nothing. The
  Log page's fields without a button are all in forms whose only button is the primary one, so nothing changes there.
- If the result is not simpler, or needs lines rendered in JavaScript: revert it, write why in `TASK.md` (Pivots), and
  mark this subtask `dropped`. The shared Enter rule stands on its own and is kept.

## State
Done; the module was kept. The full suite passes with the to-do list's browser tests unmodified.

## Open questions

## Outcome
The module was kept: a line's state is in one object, and each rule is tested without the server.
- `web/static/todolist.js` (new): the rules. `reduce(state, event)`, `initial`, `find`, `isShown`. Any event may bring the
  list fetched after what it tells of, so one place decides which list is the newest and when lines are merged.
- `web/static/rounds.js`: fetches, one `render()` for every change, focus, typed text, a form's refusal. The classes
  `open` and `decided` are only written, for the CSS and the tests.
- `web/static/enter.js` (new): the Enter rule, for `rounds.js` and `log.js`.
- `server/todolist_browser_test.go` (new): the rules' test. No browser test was removed or lightened.

Deviations from the sketch:
- A line also carries `element`, the server's HTML for it, which the module passes along without looking into it. This
  is how "kept as it is" and "taken afresh" are said without rendering lines in JavaScript. A group carries its text
  and its lines.
- `decidedUnder` and what a decision did when its flag stayed are in the state's `decisions`, by line, not on the line:
  they outlive a line that leaves the list and comes back, as before.
- `open` is the form's name for a team with no result, which has two.
- A form's refusal stays in the form's element, like what is typed in it.

Learned:
- Merging again without a new list is wrong: an undone line would leave the page when the last list, older than the
  Undo, no longer holds it. So an event without a list changes its own line only.
- An address typed by hand for a team in a group (`#todo-team-3`) no longer opens its first form; no link leads there.
