Status: todo; depends on: 03_v1_build
Labels:

# 08: Organizer rework

**Goal:** the organizer sets up and runs a contest comfortably. The contest's setup (contest, participants, teams,
who plays in each round) lives in an editable store of its own with good tooling. The event log keeps only what
happens while rounds run. The organizer views pass a UX review.

## Scope
- In: the setup model and its storage, the setup tooling (pages, CSV, badges), a UX review of the organizer views
  and the fixes it calls for.
- Not now: the judge page and the big screen, unless the setup change touches the data they receive.

## Settled with the organizer (2026-12-20)
- A participant can appear several times in a contest: in several teams, for different rounds.
- No migration: the app has never been used for a contest, so the setup events can simply go away.
- The setup is not edited while a round is running.

## Pivots
- YYYY-MM-DD: what changed, why.

## State
01 done: the model is in `docs/design.md` (Setup and its edits), the storage decision in `DESIGN.md`. 02 and 03 can start.

## Outcome
(filled when done)
