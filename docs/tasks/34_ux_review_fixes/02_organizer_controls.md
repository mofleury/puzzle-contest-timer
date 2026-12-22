Status: done; depends on: none; one button look, tile colours, whole to-do count, Save always in reach
Labels:

# 02: Organizer controls: header, tiles, buttons, Save

**Goal:** the organizer reads every status and reaches every main action at 1024×768 in French, and controls look the
same on every page.

## Done when
- The header's to-do count shows whole with two digits, and the contest name has more room.
- On Judges and devices, the tiles show their state's colour, and the contest button looks as on the other pages, with
  its ▾.
- "Enregistrer l'équipe" is in reach without scrolling the page.
- Buttons, and links that look like buttons, have one look on Rounds, Judges, Log and Setup, dialogs included, their text
  centred.

A browser test covers what a style rule can silently break again (tile colours, contest button, to-do count, Save in
reach); `./test.sh` passes.

## Approach
In `src/web/static/style.css` unless said otherwise.
- Header: `.app-header` and `.app-status` have fixed columns, and the tunnel's is wider than "Sans tunnel" needs. Keep the
  slots' sizes fixed (`docs/design.md`, Organizer views), and check the longest tunnel text, "Tunnel : reconnexion".
- Tiles: `.panel`, further down, overrides the `border-top` of `.tile`. Contest button: `.judges-view button` overrides
  `.contest-button`.
- Buttons: the look is written once for `.rounds-view` and once for `.judges-view`, and Setup and Log have neither. One
  shared rule replaces both. `a.button` text sits too high there: its box is 2.75rem high with `line-height: normal`.
- Buttons with a look of their own on purpose keep it: the contest menu, the to-do filters, link buttons, the network
  colours, chips and suggestions.

## State
Done.

## Open questions
None.

## Outcome
- Header at 1024 px: the slots are 5.75, 9 and 6.9rem (they were 5.25, 9.5 and 7), the gaps and the views' padding a
  little smaller; the contest name went from 96 to about 135 px. Three digits of to-do would be cut.
- One rule for `button` and `a.button`, near the top of `style.css`, with `primary`, `danger` and `:disabled` beside it.
  It weighs as little as an element's rule, so a class alone gives a button its own look: no page prefix needed.
- `.panel` weighs nothing for the same reason. The tiles' `margin: 0` now counts too: the judges panel is closer by 1rem.
- Team editor: "Ne pas enregistrer" and "Enregistrer l'équipe" are a row of their own that sticks to the bottom of the
  window; print and delete stay above it. The panel no longer scrolls by itself, the page does. Suggestions scroll into
  view as they open.
- Tests: `src/server/organizer_controls_browser_test.go`.
- For 03: a new button needs no style of its own. The big screen uses neither `button` nor `a.button`; if its picker gets
  one, the shared look applies there.
