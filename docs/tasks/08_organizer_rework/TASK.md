Status: active; depends on: 03_v1_build
Labels:

# 08: Organizer rework

**Goal:** the organizer sets up and runs a contest comfortably. The contest's setup (contest, participants, teams,
who plays in each round) lives in an editable store of its own with good tooling. The event log keeps only what
happens while rounds run. The contest-day views are organized by the organizer's jobs.

## Scope
- In: the setup model and its storage, the setup tooling (pages, CSV, badges), a UX review of the organizer views
  and the redesign of the in-round views it calls for.
- Not now: the judge page and the big screen, unless the setup change touches the data they receive.

## Settled with the organizer (2026-12-20)
- A participant can appear several times in a contest: in several teams, for different rounds.
- No migration: the app has never been used for a contest, so the setup events can simply go away.
- The setup can be edited while a round runs, within the rules of `docs/design.md` (Setup and its edits): a team can
  be added mid-round, to fix the setup in an emergency (2026-12-20; this line first said the opposite).

## Pivots
- 2026-12-20: 05 becomes a redesign of the in-round views (was: fixes), prototype first: the review found that
  Live mixes every job of the day, which no list of fixes solves.

## State
01 and 02 done: the setup model is in `docs/design.md` (Setup and its edits); the storage decision and the direction
of the in-round views are in `DESIGN.md`. 07 and 08 done: the layouts of the rounds view, the setup pages, judges and
devices, and the log are settled in `DESIGN.md`. 03 done: the setup is `setup.json` behind
`contest.Store.ChangeSetup`. Next: 05 builds the shared frame, and 04 fits the setup pages into it.

## Outcome
(filled when done)
