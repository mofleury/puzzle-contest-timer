Status: done; depends on: none; numbers by the round's hundreds, unsaved team edits ask, no Practice round (a practice contest instead), Print this badge, contest ID on phones
Labels:

# 11: Setup details

**Goal:** the setup questions the prototype left open are settled with the organizer, so
`08_organizer_rework/04_setup_tooling` builds them without guessing.

## Done when
- Each question below has the organizer's answer, written in `docs/design.md` (Setup and its edits) or `DESIGN.md`
  (The setup is a page per thing) with its reason.

## Approach
A conversation with the organizer: needs the `grilling` skill (and `domain-modeling` for any model change). The setup
prototype on branch `prototype/organizer-views` can be shown to react to.

Questions (moved from `08_organizer_rework/04_setup_tooling`):
- Numbers: a new team gets the smallest unused number of the contest (`docs/design.md`), so a team added to Duos can
  get 63 among Solo's numbers. Keep it, or number by round (a range per round)?
- An edit in progress in the team panel when another team is picked or the tab changes: the prototype drops it
  silently, which breaks "nothing is lost silently". Ask, keep it as a draft, or save it?
- The Practice round and its practice badges (`docs/design.md`) were not in the prototype: where they show in Rounds
  and Badges.

## State
Done.

## Open questions
-

## Outcome
Settled with the organizer (2026-12-20), written in `docs/design.md` and `DESIGN.md`:
- **Numbers** (`docs/design.md`, Contest model, Automatic numbers): the n-th round numbers its teams n01-n99, then
  1n01-1n99, best effort, with no field on the round; numbers by hand anywhere if free. Built in
  `04_setup_tooling/01_setup_pages`.
- **Unsaved team edit** (`DESIGN.md`, The setup is a page per thing): Save / Discard / Keep editing.
- **No Practice round**: the training runs in a practice contest, another data folder deleted afterwards
  (`docs/design.md`, Tests and rehearsal; `07_rehearsal` updated).
- **Badges** (`docs/design.md`, Contest model): the tab prints all teams, "Print this badge" in the team panel.
- Found on the way: signing in to another contest sends the phone's old outbox to it, so a training finish could land
  on a real team. New task `13_contest_id_on_phones` (contest ID, old outbox deleted with a notice), and top-level
  `10_multiple_contests` (several contests kept, one open at a time, URLs unchanged).
