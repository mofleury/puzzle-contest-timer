Status: todo; depends on: 03_v1_build/02_contest_setup, 03_v1_build/03_rebuild_and_ranking
Labels: ready-for-agent

# 08: Big screen

**Goal:** the big screen shows every running round's clock and live provisional ranking, on the laptop, on the local network, and through the tunnel with the screen key.

## Done when
- chromedp: the big-screen ranking fragment refreshes (2 s) and shows a new finish without a page reload; the clock
  ticks in the browser from the round's start and the laptop's time and does not jump when the fragment reloads.
- HTTP tests: the big screen is open on the local network router; on the tunnel router it refuses a missing or wrong
  screen key and serves with the right one, with a 10 s refresh; the screen key is random per contest and separate
  from the judge PIN.
- No flag markers; the judges' QR code never appears on it.
- The admin page shows "Big screen on another device": the local address and the keyed tunnel link, as text and QR
  codes (SVG made on the server).

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Listeners and access](../../design.md#listeners-and-access) (big screen), [Front-end stack](../../design.md#front-end-stack) (live
views, the shared refresh script).

The shared fragment-refresh script is written here or in Organizer page, whichever lands first; the other reuses it.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
