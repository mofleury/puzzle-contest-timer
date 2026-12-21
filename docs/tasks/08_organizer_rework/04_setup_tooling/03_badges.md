Status: done; depends on: 08_organizer_rework/04_setup_tooling/01_setup_pages; the Badges tab previews and prints every badge, the team panel prints one, with number, name and round
Labels:

# 03: Badges

**Goal:** badges follow the new model and print in one step.

## Done when
- A badge shows the team's number, its round, and its team name or its participants' names (S3).
- A print button in the Badges tab, printing every team; "Print this badge" in the team panel printing that team
  alone (`docs/design.md`, Contest model, Badges).
- In the Badges tab of Setup, the old back link gone (S3).
- `./test.sh` passes.

## Approach
`badge.Round` is already computed but not shown.

## State
Done.

## Open questions
- Printing itself (browser print dialog, two per A4 page) is not covered by a test; check once on the laptop.

## Outcome
Settled with the orchestrator before the build: `/badges` redirects (302) to `/setup/badges`; "Print this badge" prints
through the browser with a print stylesheet, absent for a new team, and prints the saved team (not unsaved edits);
the tab previews every badge, with no round filter.
- `src/server/setuppages.go`: `badgeCard` (number; the team's name, else its members' names joined by ", ", else
  nothing; round name), the Badges tab's list, the team panel's `Badge`. `badgePage` and `badges.html` are gone.
- `src/web/templates/setup.html`: `setup_badges`, `badge_card`, the panel's button and its hidden single badge;
  `setup.js` prints (`data-print`, `data-print-badge` with `body.print-one`); print rules at the end of `style.css`.
- Tests in `admin_test.go` (redirect, tab, panel button) and the header and setup tests moved to `/setup/badges`.

New strings (EN / FR): "Print the badges ({count})" / "Imprimer les badges ({count})", "Two badges per A4 page." /
"Deux badges par page A4.", "Print this badge" / "Imprimer ce badge", the empty text now points to the Teams tab.
Removed: `admin.badges_link`.
