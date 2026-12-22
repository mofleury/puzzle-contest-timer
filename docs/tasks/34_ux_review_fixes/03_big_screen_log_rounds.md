Status: active; depends on: 34_ux_review_fixes/02_organizer_controls
Labels:

# 03: Big screen, log and round cards

**Goal:** the big screen shows the running round, the log's rows say what happened, and the Rounds page says each thing
once.

## Done when
- Big screen, all rounds shown: a running round comes before the finished ones.
- The big screen's round picker covers no result.
- At 1024×768 in French, the log's rows tell a finish from a count and show the time or the pieces without being cut.
- With no round, the Rounds page no longer says to add one "above".
- A round card counts what is left to do one way only.
- Escape closes the ranking panel.

Each is covered by a test; `./test.sh` passes.

## Approach
In `src/web/static/style.css` unless said otherwise.
- Order: rounds come in the setup's order (`src/server/screen.go`); with a 17-line finished round first, the running one
  started 400 px below the bottom at 1920×1080. Decided: running rounds first, the setup's order within each group; the
  picker's own order does not change.
- Picker: decided, a strip of its own at the bottom, always on screen, the results scrolling above it.
- Log: the Detail column repeats the number, which has its own column; the Event column cuts "Comptage enregistré".
- No round: `admin.no_rounds` is shared by `rounds.html` and `setup.html`; the Rounds page gets a text of its own.
  Decided: "Pas encore de manche. Ajoutez-en une dans Préparation.", "Préparation" being the link, which replaces "Aller à
  la préparation." English: "No round yet. Add one in Setup."
- Round card: "5 à faire" (lines) stands beside "6 équipes à compter · 4 alertes" (teams and flags). Decided: keep the "5 à
  faire" button; the line above says "Terminée · démarrée à …" whether or not something is left. Remove the texts and
  fields this leaves unused.

## State

## Open questions
None.

## Outcome
(filled when done)
