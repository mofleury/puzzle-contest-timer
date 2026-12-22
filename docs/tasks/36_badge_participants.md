Status: done; depends on: none; badges show the participants' names under the team name, on every paper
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
Done 2026-12-22.

## Open questions
None.

## Outcome
- Participants are listed one per line; three or four go in two columns on labels too low for four lines (all but plain
  paper and 3669). Each name is cut on its own with "…", so every participant stays recognisable.
- A team has no size limit: from five participants, the names follow each other, separated by commas, and the end is cut.
- A team of one whose team name is its participant's name (case and spaces aside) shows it once.
- On 70 × 37 mm the number is 11.6 mm (font size) when participants are listed, 17.4 mm as before otherwise; the team
  name 3.8 mm, the participants 2.7 mm, the round 2.6 mm.
