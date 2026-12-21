Status: todo; depends on: none
Labels:

# 07: Fix what the walk of 06 found

**Goal:** the log view and the header read cleanly at 1024 and 1600 px in French and English, as the walk of
`08_organizer_rework/05_in_round_redesign/06_retire_live` found they do not (its **State**, L3, L12, L13; screenshots
in `06_screenshots/`).

## Done when
- The log page uses the width it is given (100rem at most): `body.organizer main`'s 60rem no longer narrows it.
- The log list: the Detail column takes the room the other columns leave and is cut with "…" (full text on hover),
  never one character wide; every cell of a row on one line, top-aligned, the row about one line high.
- The detail panel's history and team tables: columns lined up, headers never overlapping, text never wrapping letter
  by letter (a long cell wraps between words).
- The header's tunnel slot shows its whole text in French and English in its three states ("Tunnel : actif",
  "Tunnel : inactif", "Tunnel : reconnexion"; "Tunnel: up", "Tunnel: off", "Tunnel: reconnecting"): the
  reconnecting text shortens to "reconnexion" in French; the status keeps its fixed total width, shared differently
  between its slots if needed (the to-do slot is short).
- An organizer event shows "Organisateur" / "Organizer" as its sender in the log, the round start included (it shows
  empty today).
- The judges table's clock gap: checked against the event it reads. A finish with `clock_gap_ms` 2500 showed "+0.0 s"
  in the walk while the header said the clocks were in sync: if the table reads the gap wrongly, fix it; if the
  walk's seed was wrong, say so in **Outcome**.
- chromedp tests: at 1024 and 1600 px in French, no cell of the log list or the detail tables is narrower than 3rem
  and none wraps a word; the tunnel slot's text is not cut (`scrollWidth <= clientWidth`) in its three states in
  both languages. A test that the add-a-finish panel presets the time to now (L11 had none).
- New screenshots of the log (list and detail) and the rounds view in `06_screenshots/`, replacing the old ones of the
  same names.
- `./test.sh` passes.

## Approach
CSS first (`src/web/static/style.css`: `.log-page`, `.log-split`, `.log-table`, the history tables, `.status-slot`);
the sender in `src/server/log.go`; the clock gap in `src/server/judgespage.go` or `organizer_views.go`.

## State
Not started.

## Outcome
(filled when done)
