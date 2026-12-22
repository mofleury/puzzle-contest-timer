Status: todo; depends on: none
Labels:

# 36: Participants' names on team badges

**Goal:** a team's badge shows its participants' names as well as its team name. Asked after the first demo to Emi.

## Done when
- A badge shows the number, the team name, the participants' names and the round.
- A team without a name shows its participant's name once, as today.
- On every paper offered, the smallest label (70 × 37 mm) included, a team of four with long names stays inside its
  label, the number still the largest text; what does not fit ends with "…".
- The same badge comes out of the Badges tab and of a team's "Print this badge".

Covered by a browser test on the smallest label; `./test.sh` passes.

## Approach
- `badgeOf` in `src/server/setuppages.go` uses the members' names only when the team has none; `badge_card` in
  `src/web/templates/setup.html`; sizes in `src/web/static/style.css`, all relative to the label's.
- The number takes up to 60 % of the text's height: it probably has to shrink on the smallest labels.
- `GLOSSARY.md`, **Badge**, says it shows a team's number: update it.

## State
Not started.

## Open questions
None.

## Outcome
(filled when done)
