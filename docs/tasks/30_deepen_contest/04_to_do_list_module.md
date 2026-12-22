Status: active; depends on: 30_deepen_contest/07_open_points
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
Not started.

## Open questions

## Outcome
(filled when done)
