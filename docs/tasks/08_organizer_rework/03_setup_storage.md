Status: done; depends on: 08_organizer_rework/01_setup_model; the setup is setup.json behind contest.Store.ChangeSetup, edit rules enforced; the log holds round events only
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
Done.

## Outcome
- `src/setupfile`: the only code touching `setup.json` and `setup_backups/`. A save writes the backup, then a
  temporary file, synced, renamed over `setup.json`; backups are numbered (`setup_000042_<time>.json`), the last 20
  kept, the numbering continuing across restarts. Raw JSON in and out, like `eventlog`.
- `src/contest/setup.go`: `Setup` (contest, rounds, participants, teams with `MemberIDs` and an optional `Name`), its
  own rules (`check`) and the locks once a round has started (`checkEdit`), both returning a `contest.Refusal` whose
  code is a translation key (`error.<code>`); a broken ID reference is a plain error. `Setup.WithTeam` finds members
  by name (`SameName`: case and extra spaces ignored) and adds the missing participants.
- `contest.Store`: `Open` takes the setup file and document; `ChangeSetup(change)` is the one entry point of setup
  edits: `change` gets a copy, the result is checked whole against the old setup and the state, then saved. One lock
  covers setup and log. The state is `contest.Build(setup, events)` (was `Rebuild(events)`).
- `contest.Team` has `Name` (the team name: given, else the members joined by ", ") and `Members`; the views, ranking,
  badges and judge data show `Name`. The judge data's wire format is unchanged (`names`).
- `contest_created`, `round_added` and `team_added` are gone, with their log and history entries and translations.
- The existing pages work on the setup: creating the contest logs the screen key and PIN first (only those missing),
  then saves the setup; the add-team form and the CSV `names` column read participants separated by commas.

Learned, for the later tasks:
- The judges' data version is the hash of the data the phones receive, which now includes the setup, so it already
  follows every setup edit (tested: a team name given while its round runs reaches the phone). No separate setup
  version was needed.
- Edits are validated as a whole new setup, not per operation: 04's pages and the full-list CSV import only build the
  next `Setup` and get every rule, with the refusal message, from `ChangeSetup`. Team identity across an edit is its
  number: a started round's team must keep its number and round.
- Refusals from the setup rules carry no CSV line number; 04's import preview will need its own per-line checks
  before calling `ChangeSetup`.
- Server tests set up contests with `setupContest` and `addTeam` (`src/server/admin_test.go`) or `apptest.SetSetup`.
