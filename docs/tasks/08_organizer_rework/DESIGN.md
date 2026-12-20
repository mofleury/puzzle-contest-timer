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
investigating, not watching. The layout of the rounds view is below.

## The rounds view is one to-do list

The rounds view is a row of round cards above a single to-do list for all rounds:

- **Round cards**, one per round: its name, its clock and stage (remaining time while running, "time limit reached"
  after it), its count of open to-do lines; Start (with its confirmation) before the start, Ranking after it.
- **The to-do list**: every round's flags, the unknown numbers (which have no round), and once a round's time limit
  is reached its teams with neither a finish nor a count. Each line is tagged with its round ("Sans manche" for an
  unknown number), filtered by round or not, and decided in place: a line opens its own decision panel, with its own
  note; an action on the other item of a flag (the earlier finish of a duplicate) sits apart from the actions on the
  line's item; a team with no result gets add a count or add a finish, the time preset to now. Every decision shows a
  confirmation with Undo.
- **The ranking** opens in a side panel from its round's card, with Export; a flag mark on a ranking row leads to its
  to-do line.

Why: the organizer (2026-12-20), on the prototype (branch `prototype/organizer-views`, three variants: rounds in
columns, a tab per round, one to-do list): what matters during a round is being able to step in when something needs
the organizer, which the to-do list is; the ranking is not crucial, so a closed side panel is enough. One list also
answers where unknown numbers go (a line with no round, not repeated in every round, not a section of its own) and
keeps two running rounds workable at once without splitting the screen. A live feed of the judges' messages or
progress counts on the cards were considered and not wanted: the to-do already holds everything that needs a
decision.

## The setup is a page per thing

Setup has sub-tabs: Contest and rounds, Teams, Participants, Import and export, Badges. Teams and Participants are a
list with search (and a round filter for teams) on the left and the selected item edited in a panel on the right;
with nothing selected, the panel says what to do.

- **Participants are added in the Participants tab**, and only there by hand: a name already taken warns, since two
  people can share a name. The team panel assigns existing participants by typing their name, the suggestions showing
  the teams each is already in; a name with no match says to add the participant first. A CSV import still creates
  the participants it names (`docs/design.md`, Setup and its edits).
- A team is saved with an explicit save button, checked as a whole (number taken, a participant already in another
  team of the round); the contest's and rounds' fields save as they are left. Every save offers Undo.
- What is locked once a round has started shows as greyed fields with the reason next to them, not as an error after
  saving.

Why: the organizer (2026-12-20), on the setup prototype (branch `prototype/organizer-views`, three variants: one page
with sections, a page per thing, by round) picked a page per thing. With 100+ teams a single page is too long to find
anything in, and a list beside its editor keeps the list in view while editing. Adding participants in their own place
keeps the team panel to one job, assigning, and avoids creating a duplicate person through a typo while filling in a
team.
