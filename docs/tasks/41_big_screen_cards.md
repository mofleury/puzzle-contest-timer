Status: done; depends on: none; one card per round in a fixed place, showing the time left, then the leaders that fit
Labels:

# 41: Big screen: one card per round

**Goal:** the big screen stays readable with several rounds, some open and some closed. Today the rankings pile up one
below the other under the countdowns: with two rounds running and three over, only one ranking shows whole.

## Done when
- Each round shown is one card, all of the same size, in the setup's order: side by side up to three, 2×2 for four, then
  three per row. A card keeps its place when its round closes.
- An open round's card shows its name and its time left, as large as the card allows; a closed round's card shows its
  name, a small "Terminée" and its ranking, or "Aucun résultat".
- With "Rankings of running rounds" on, an open card shows its time left beside its name and its ranking below.
- A ranking shows the rows that fit, in several columns when the card is wide, then "+ 17 autres équipes"; no row is cut
  in half. Long round and team names end with "…", in full in their `title`.
- With several rounds shown, the cards fit without scrolling at 1920×1080 and 1280×720, in French, up to nine rounds.
- The strip and what the address carries work as today; a closed round stays until whoever runs the screen unticks it.
- The same on the local network and through the tunnel.

Covered by browser tests; `./test.sh` passes.

## Approach
- Settled 2026-12-22 on a prototype of three variants (branch `prototype/big-screen-cards`, commit `882ed08`,
  `prototypes/big_screen_cards/index.html`, opened by double-click): the equal grid (A). Turned down: open rounds large
  above the closed ones (B), closed rankings taking turns in one large card (C). Why: the time is large enough in the
  grid, and with nothing to prioritize there is one rule; the organizer picks the rounds that need the room.
- `src/server/screen.go` splits rounds into `Countdowns` and `Rankings`: it becomes one list of cards.
  `src/web/templates/screen.html`, `src/web/static/screen.js` and the `.screen-` rules of `style.css` follow.
- How many rows fit depends on the window: `screen.js` fits them (the prototype's `fit`), after each refresh and on
  resize, once the strip has taken its room.
- At the time limit the browser reaches zero before the next refresh brings the ranking: say so in the open card, as
  today.
- A picked round that has not started keeps its "not started" text, in a card.
- Update the Big screen section of `docs/design.md` ("The countdowns stay in view above the rankings"), and
  `docs/images/big_screen.png` with its caption in the README.

## State
Done 2026-12-22.

## Open questions
None. Settled 2026-12-22: a ranking always shows only the leaders that fit, also when its round is shown alone (23 of 60
teams at 1920×1080). The big screen never scrolls to show more teams.

## Outcome
- `screen.go` gives one list of cards (`screenCard`), laid out by `.screen-cards`; `showLeaders` in `screen.js` hides the
  teams that do not fit, on load, after each refresh and when the window changes. All the teams are still in the page.
- The "+ N" counts the teams with a time or a count; a team with neither is not in the ranking, as before.
- "Time limit reached (1:30:00)" shows only until the next refresh, in a card without a ranking; then "Over".
- Three cards per row cut team names after about 12 characters at 1280×720.
