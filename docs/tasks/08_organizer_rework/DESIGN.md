# Organizer rework: design

Decisions of `08_organizer_rework`, each with its reason. The model itself is in `docs/design.md` (Contest model,
Setup and its edits).

## The setup is stored apart from the event log

The contest's setup (the contest's name and date, its rounds, participants and teams) is an editable document of its
own, saved in place with a rolling backup of its previous versions. The event log keeps only what happens while the
contest runs: round starts and their corrections, judges' finishes, cancels and counts, the organizer's decisions,
judge sign-ins, the judge PIN and the screen key. The state is the setup plus everything the log says.

In v1 the setup was events too (`contest_created`, `round_added`, `team_added`), so nothing in it could be edited or
removed, and every fix would have needed a correction event for what is really a form being edited. The log is the
right tool for what judges send under pressure, where nothing may be lost and every decision must be traceable; the
setup instead needs editing, CSV round trips and no history.

Consequences:

- Setup edits leave no trace beyond the backups. Rules on what may change once a round has started (its number and
  round are locked for a team, only its name for a round) keep the log meaningful; anything else that contradicts the
  log shows up as the existing flags, such as an unknown number.
- The judges' contest data follows the setup's version, so phones get edits made during a round.
- The v1 setup events are removed with no migration: the app had never been used for a contest.
