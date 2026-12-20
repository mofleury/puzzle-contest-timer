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
- Edits are refused while a round is running, and the other rules from the model are enforced, with tests.
- `./test.sh` passes.

## Approach
Follow `CODING_CONVENTIONS.md`. Keep the existing pages working on the new store; the new tooling is
`08_organizer_rework/04_setup_tooling`.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
