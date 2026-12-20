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

## In-round views by job

The contest-day views are split by the organizer's jobs, not by kind of data:

- **Rounds**: the main view. Each round shows what matters at its stage: before the start, its teams and Start (with a
  confirmation); while running, its clock; after the time limit, the teams with neither a finish nor a count; then
  export. Its flags and missing counts make a to-do list that empties as the organizer settles them, with add by hand
  started from a to-do line or a team. Rounds can run in parallel, so two running rounds must be workable at once.
- **Judges and devices**: the judge PIN and the judges' QR codes, the judges with their clock gap and sign-out, the
  tunnel and the local network, the big screen's links. A status in the shared header (tunnel off, a judge's clock
  off, a judge silent) leads there.
- **Log**: the activity feed joins the full log, newest first, for investigating a result that looks wrong or an
  operation a judge was unsure of. History is reached from a team's number, not from links on every row.
- **Setup**: the setup pages of `08_organizer_rework/04_setup_tooling`.

One shared header on every page: the contest, the four views, the language, and the status.

Why: the UX review (`08_organizer_rework/02_ux_review`) found Live holding every job of the day on one 4000 px page:
settling flags (often, under pressure), starting rounds (rare, irreversible), exporting, judges, the tunnel and the
activity feed, with each round's flags, ranking, start and export in four different sections. The organizer
(2026-12-20): rounds can run in parallel; the big screen is probably enough for watching the ranking, so the rounds
view leads with what to do, not with the ranking; judges and devices are a separate activity; the feed is for
investigating, not watching. The layout of the rounds view is settled by a prototype in
`08_organizer_rework/05_in_round_redesign`.
