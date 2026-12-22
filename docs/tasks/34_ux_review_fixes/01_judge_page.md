Status: done; depends on: none; every tap lands, the keypad stays still, the reason shows above it
Labels:

# 01: Judge page: no lost tap, nothing moves

**Goal:** every tap on the judge page lands where the judge aimed, and what they need to read is visible.

## Done when
At 360×640 in French, each shown by a browser test:
- Digits typed right after a confirm are all taken while the "recorded" message shows, and it hides no key.
- The first tap on **Supprimer** in a scrolled "Ma liste" leaves the list where it was, the button under the finger; so
  does any other redraw of the same screen.
- When the confirm key says "Valider quand même", the reason can be read without scrolling, on the number and count
  screens, with and without the "Ordinateur injoignable" line.
- The keys keep their place and size while typing, on both fields of the count screen, whatever the confirm key says
  ("Valider quand même", "Enregistrer"), and when "Ordinateur injoignable" appears.
- With something not sent, the clock shows whole and the header keeps its height.

And `./test.sh` passes.

## Approach
- Message: `.toast` in `src/web/static/judge/judge.css` is fixed 80 px from the bottom, over the keypad's lower rows, for
  2.5 s. Let taps through and move it off the keypad. Measured: 210 typed right after a confirm gave 21.
- Scroll: `render` in `src/web/static/judge/app.js` replaces the whole page, so `.main` goes back to the top (341 px in
  the review). Keep its scroll when the screen is the same; a change of screen starts at the top.
- Keypad: on the count screen its top goes 331, 325, 319 px as the two fields fill, a `.display` being taller with its
  hint than with digits. `#app:has(.issues)` shrinks the keys, which raises the bottom row by about 40 px. The columns
  follow the confirm key's text, and its three lines overflow it. Decided: the keys always have today's shorter size
  (about 44 px high), so the line can appear without moving them.
- Reason: a short one in the fixed-height line above the keypad, where an unknown number shows only "?". It replaces the
  "?" or the small line under the team name; the full warnings stay below the keypad. With several reasons, one shows,
  the first of: unknown number, already finished, already counted, round not started, time limit not reached.
- Header: the "1 non envoyé · Envoyer" pill covers the clock's seconds. Decided: "1 non envoyé ↻",
  "2 non envoyés ↻" ("1 not sent ↻"), so the words of the judge card, the rehearsal and "Ma liste" stay valid.
- `UX_GUIDELINES.md`, "What the thumb aims at never moves", becomes: a line above the keypad has a fixed height and may
  give a short reason; full warnings go below.
- The judge card's draft, on the prototype branch, is left alone: `07_rehearsal` revises it.

## State
Done. The user confirmed the wording of the short reasons.

## Open questions
None.

## Outcome
- The message sits over the tabs for its 2.5 s, and taps go through it.
- A redraw of the same screen keeps its scroll, corrected so that the buttons under the finger stay there when a line
  above comes or goes (`renderInPlace` in `app.js`).
- Keys are 44 px high and equal in width, the confirm key's text 14 px instead of 17 so that "Valider quand même" takes
  two lines. The short reason shows above the keypad; while fixing a finish too, though the key says "Enregistrer".
- The pill reads "1 non envoyé ↻". `07_rehearsal` updated with it.
- Left as is: at 360×640 with two issue lines (clock off and laptop unreachable), the footer covers the lower 15 px of
  the number screen's last row of keys.
- Tests: `src/server/judgepage_layout_browser_test.go`.
