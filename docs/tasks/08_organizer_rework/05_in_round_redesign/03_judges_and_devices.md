Status: todo; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame, 08_organizer_rework/09_to_do_list_behaviour
Labels:

# 03: Judges and devices

**Goal:** the dashboard for getting judges in and keeping the devices running (`DESIGN.md`, Judges and devices is a
dashboard).

## Done when
- Three status tiles (tunnel, local network, big screen), each with its state and main action; the tunnel's setup in
  a dialog from its tile, its form laid out cleanly (L15).
- The judges table (name, route, last message, clock gap, items, sign-out) and the judge PIN; Sign-out and New PIN ask
  for confirmation and say what happens to the phones (L6, S4 of the review).
- The full-screen display to turn toward judges: one QR code, a route choice in the settled order and colours, the PIN
  as a fallback, who has joined. The same single code with route choice for the big screen.
- The last message shows as a time ago; no "silent judge" status (`DESIGN.md`, Judges and devices is a dashboard).
- `./test.sh` passes, with chromedp tests of the display, a route switch, and a confirmed sign-out.

## Approach
Takes the judges panel and QR codes from Live, the judge PIN and the big screen's links from Setup, and the tunnel
setup page into its dialog (S1 of the review).

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
