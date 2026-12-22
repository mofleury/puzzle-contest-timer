Status: done; depends on: 34_ux_review_fixes/03_big_screen_log_rounds; countdowns fill the screen, rankings come at the time limit, rounds picked in the strip
Labels:

# 37: Big screen: the time left first, several rounds at once

**Goal:** the players read from their table how much time they have left, for every round running (Emi plans three in
parallel). The ranking comes second: on demand during a round, by itself once the round is over.

## Done when
- A running round shows its name and a large countdown to its time limit, with no ranking.
- Three rounds running show together at 1920×1080 and 1280×720 without scrolling, names and countdowns whole.
- By default every running round shows. Whoever runs the screen can show fewer or more rounds, picking which ones, for
  the size of the screen; the countdowns take the room available, from one round to six.
- The choice of rounds survives the automatic refresh and a reload, and going back to "all running" takes one tap.
- The controls are as discreet as today's round picker: small, dim, away from the countdowns, readable by whoever runs
  the screen only.
- A button on the big screen shows and hides the rankings of the running rounds; the choice survives the automatic
  refresh and a reload.
- Once its time limit is reached, a round shows "Time limit reached" and its ranking, without touching anything.
- Rounds still running keep their countdown on screen, without scrolling, while a finished round shows its ranking.
- The same on the local network and through the tunnel.

Covered by browser tests; `./test.sh` passes.

## Approach
- Decided 2026-12-22: the controls are on the big screen itself, not on the laptop's pages; the time left only, no
  elapsed time.
- Today's picker shows all started rounds or a single one (`screenChoice`): it becomes a choice of several. Picking rounds
  rather than typing a number says which ones stay when there are fewer places than rounds.
- Today: `src/server/screen.go`, `src/web/templates/screen.html` and `src/web/static/screen.js` show the elapsed time and
  the ranking of each started round, one below the other. The countdown keeps ticking in the browser between refreshes.
- "Over" means the time limit is reached (`StageOver`); a round whose teams have all finished earlier is still running.
- Carry the button's state in the page's address, as the round shown is (`screenQuery`), so each screen has its own.
- `34_ux_review_fixes/03_big_screen_log_rounds` first: it moves the round picker to a strip, where the button fits, and
  puts running rounds first.
- Update what describes the big screen as the live ranking: `GLOSSARY.md` (**Big screen**), `docs/design.md`,
  `screen.no_round` and `judges.screen_text` in the translations, `docs/images/big_screen.png`.

## State
Done.

## Open questions
None.

## Outcome
- Every running round shows its name and a countdown in a grid filling the window (`screenCountdown`, `.screen-countdowns`);
  names wrap and are never cut. The time left is rounded up to the second, on the server (`timeLeftText`) and in
  `screen.js` alike; the browser turns it to "Time limit reached" itself, the ranking comes with the next refresh.
- With rankings below, the countdowns keep the top 42 % of the window and the page scrolls under them. Nothing scrolls by
  itself: a long ranking shows its first five to seven rows.
- The strip: "All", each round, "Rankings of running rounds", plain links with a box on or off. The address carries
  `round=` once per round and `rankings=1`. From "All", a tap on a round shows that round alone, the next ones add to it;
  turning the last one off is "All" again. With a single round the strip has the rankings only.
- `screen.js` keeps the strip outside the refreshed element and replaces it only when it changes: the focus and a tap
  under way survive a refresh, and the focus no longer stops the refreshes.
- The Rounds page's cards round the time left down: they can show one second less than the big screen.
