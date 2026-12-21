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

## One setup file and one event log

The data folder holds `setup.json`, its rolling backups in `setup_backups/` (the last 20), and `events.jsonl`
(`docs/design.md`, On disk). Neither is split further. The organizer (2026-12-20) asked whether to keep one journal
per round, and separate files for the contest, participants and teams.

No journal per round:

- A judge's message carries a number, not a round; its round comes from the setup, which can change after the message
  is logged (a team added mid-round for an unknown number, a number correction moving a finish to another round's
  team). A file picked on arrival would freeze an answer the state later changes; with one log, the round is derived
  at rebuild time.
- A judge's batch is logged all or none, with one write and one sync. With two rounds running at once, one batch can
  hold items of both, and keeping that guarantee across files would take much more code.
- Sign-ins, the judge PIN, the screen key and unknown numbers have no round, so they would need a file of their own,
  and the rebuild would merge every file by laptop time.
- A contest day is a few thousand lines at most: splitting gains nothing. The Journal's tab per round filters the one
  log as it is read.

No separate files for the contest, participants and teams:

- Edits span them: a team refers to its round and participants, a CSV import creates participants and changes teams
  at once, deleting a round deletes its teams. One file is saved by one atomic rename and its rules are checked on the
  whole document; with several files, a crash between two renames could leave teams pointing at participants that do
  not exist.
- A few hundred teams and participants make a small file, easy to read and to copy.
- A backup is one complete, consistent setup, not several files whose versions must match.

## In-round views by job

The contest-day views are split by the organizer's jobs, not by kind of data:

- **Rounds**: the main view. Each round shows what matters at its stage: before the start, its teams and Start (with a
  confirmation); while running, its clock; after the time limit, the teams with neither a finish nor a count; then
  export. Its flags and missing counts make a to-do list that empties as the organizer settles them, with add by hand
  started from a to-do line or a team. Rounds can run in parallel, so two running rounds must be workable at once.
- **Judges and devices**: the judge PIN and the judges' QR codes, the judges with their clock gap and sign-out, the
  tunnel and the local network, the big screen's links. A status in the shared header (tunnel off, a judge's clock
  off) leads there.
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
  line's item; a team with no result gets add a count or add a finish, the time preset to now.
- **Order**: the unknown numbers first, then round by round in the rounds' order, each round's flags oldest first,
  then its line of teams with no result. A new line lands at the end of its round's flags, so the lines above it
  never move.
- **A decided line stays in place**, greyed, saying what was decided with Undo on the line itself ("Acceptée ·
  Annuler"), and leaves at the next refresh. The same for a team of the unfolded line given a count or a finish.
- **Teams with no result make one line per round**, which unfolds to the teams ("Solo : 23 équipes encore à
  compter"), each with its add a count or add a finish; the line shrinks as counts arrive and leaves once none is
  missing.
- **The ranking** opens in a side panel from its round's card, with Export; a flag mark on a ranking row leads to its
  to-do line.

Why: the organizer (2026-12-20), on the prototype (branch `prototype/organizer-views`, three variants: rounds in
columns, a tab per round, one to-do list): what matters during a round is being able to step in when something needs
the organizer, which the to-do list is; the ranking is not crucial, so a closed side panel is enough. One list also
answers where unknown numbers go (a line with no round, not repeated in every round, not a section of its own) and
keeps two running rounds workable at once without splitting the screen. A live feed of the judges' messages or
progress counts on the cards were considered and not wanted: the to-do already holds everything that needs a
decision. The teams with no result are grouped because a big round reaches its time limit with dozens of them at
once: expected work, since the judges are counting them right then, which as separate lines would bury the flags
(the organizer, 2026-12-20; flags always first, or holding those lines back for a few minutes, were the other options).

The order and the decided lines keep the list still under the organizer's finger (the organizer, 2026-12-20). Newest
first would push down the line about to be tapped with every message from a judge; by kind would scatter a round's
work. A line removed at once, as in the prototype, closes the list up right after a decision, when a second tap is
most likely to hit the wrong line, and an Undo in a passing message can fade before it is read.

## The setup is a page per thing

Setup has sub-tabs: Contest and rounds, Teams, Participants, Import and export, Badges. Teams and Participants are a
list with search (and a round filter for teams) on the left and the selected item edited in a panel on the right;
with nothing selected, the panel says what to do.

- **Participants are added in the Participants tab**, and only there by hand: a name already taken warns as it is
  typed and is refused, since two participants never share a name (`docs/design.md`, Contest model): the warning says
  to tell a homonym apart in the name. The team panel assigns existing participants by typing their name, the suggestions showing
  the teams each is already in; a name with no match says to add the participant first. A CSV import still creates
  the participants it names (`docs/design.md`, Setup and its edits).
- A team is saved with an explicit save button, checked as a whole (number taken, a participant already in another
  team of the round); the contest's and rounds' fields save as they are left. Every save offers Undo.
- **A team edit is never dropped**: picking another team, changing tab or leaving the page with unsaved changes asks
  "Save / Discard / Keep editing" (in the panel's words: "Team 12 has unsaved changes"). Why: the prototype dropped
  the edit silently, against "nothing is lost silently"; saving on its own would skip the check of the whole team and
  save what was not wanted, and drafts kept per team would pile up unseen and vanish on a reload (the organizer,
  2026-12-20).
- What is locked once a round has started shows as greyed fields with the reason next to them, not as an error after
  saving.

Why: the organizer (2026-12-20), on the setup prototype (branch `prototype/organizer-views`, three variants: one page
with sections, a page per thing, by round) picked a page per thing. With 100+ teams a single page is too long to find
anything in, and a list beside its editor keeps the list in view while editing. Adding participants in their own place
keeps the team panel to one job, assigning, and avoids creating a duplicate person through a typo while filling in a
team.

## Judges and devices is a dashboard

Three status tiles (tunnel, local network, big screen), each with its state and its main action, above the judges
table (name, route, last message, clock gap, items, sign-out) and the judge PIN.

- **Getting judges in** is a full-screen display to turn toward the judges: one QR code, the PIN as a fallback, and
  who has joined. Sign-out and New PIN ask for confirmation and say what happens to the phones.
- **One QR code at a time**, with a choice of route above it: a phone camera picks up the first code it sees. The same
  for the big screen on another device.
- **Routes always in the same order**: internet first, then each local network address. The judges' display opens on
  internet (on the first local address while the tunnel is not up), the big screen's on the local network, its
  preferred route. A route that is not up is shown, disabled.
- **A colour per network**: internet codes and their buttons in dark blue, local network ones in dark green, dark
  enough to scan, so the organizer tells them apart at a glance.
- The tunnel's setup opens in a dialog from its tile. A judge with a clock gap shows in the header's status, which
  leads to their row.
- **No "silent judge" status**: the judges table shows each judge's last message as a time ago, for the organizer to
  check. Phones send only when they have a finish or a count to send and never poll (`docs/design.md`), so a judge
  can rightly go quiet for the whole start of a round: a threshold (the prototype's 10 min) would alarm in every
  round and teach the organizer to ignore the header (the organizer, 2026-12-20; a keep-alive from the phones was set
  aside: it changes the judge page and spends the tunnel's traffic).

Why: the organizer (2026-12-20), on the prototype (branch `prototype/organizer-views`, three variants: steps of the
day, dashboard, judges and devices side by side) picked the dashboard, and asked for the single code, the same order
and the colours after trying it.

## The log is a list with a detail panel, a tab per round

The Journal has a tab per round, plus one for what has no round (sign-ins, numbers no team has). Each tab is the
list of that round's events, newest first, with filters that apply at once (number, sender, kind); the sender (a
judge's name, or the organizer) is in a column of its own. Tapping an event shows, beside the list, the history of its
finish or count and its team (result, open flags). A number tapped anywhere (a to-do line, the ranking, the log) opens
its round's tab with that team's events marked, and a way back.

Why: the organizer (2026-12-20), on the prototype (three variants: one filtered list, a team sheet, list and detail)
found list and detail the clearest about what happened. Rounds drive an investigation, so the log is split by round
(the log itself is one file: One setup file and one event log, above); who sent an event is what an investigation
asks first, so the sender is never cut short in a line of text.
