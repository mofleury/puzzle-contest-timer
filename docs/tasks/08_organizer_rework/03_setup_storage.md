Status: todo; depends on: 08_organizer_rework/01_setup_model
Labels:

# 03: Setup storage

**Goal:** the setup lives in its own editable store, as decided in `08_organizer_rework/01_setup_model`; the event log
holds only round events.

## Done when
- The setup has its own file in the data folder, read and written through one package, with its own version that the
  judges' contest data follows, so phones get the new data after an edit.
- `ContestCreated`, `RoundAdded` and `TeamAdded` are gone from the event kinds (no migration: the app has never been
  used for a contest).
- The state is built from the setup plus the log, and the ranking, flags, history and log views work as before.
- The edit rules of `docs/design.md` (Setup and its edits) are enforced, with tests: number, round and deletion
  locked once a team's round has started; adding a team allowed even while its round runs.
- `./test.sh` passes.

## Approach
Follow `CODING_CONVENTIONS.md`. Keep the existing pages working on the new store; the new tooling is
`08_organizer_rework/04_setup_tooling`.

Settled with the organizer (2026-12-20):
- The files: `DESIGN.md`, One setup file and one event log; `docs/design.md`, On disk.
- `setup.json` stores the new model now (participants with an ID, teams with members and an optional team name), so
  its format is defined once; the existing pages show a team by its team name, else its participants' names. The CSV
  format changes in `08_organizer_rework/04_setup_tooling`.
- The edit rules need the log (has the round started), so one store holds the setup and the log under one lock: a
  setup edit cannot race a round start.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
