# Decisions to review

Decisions taken by the orchestrating session during the build of 08 without asking the organizer (2026-12-20), each a
best guess to review at the end; subagents ask the orchestrator rather than decide. One entry per decision: the task, the question, what was chosen and why, the alternatives, and
where it shows in the code. Reviewed entries move to `docs/design.md` (when the code does not say them), or are reverted; then this file
goes.


**Review (organizer, 2026-12-21):** skimmed, all accepted. Discussed: the CSV import as the complete list (export,
edit, import again; deletes in batch when needed): kept. A participant renamed in a file is deleted and created:
the import is to delete participants it leaves in no team, so the end result is an update (task
`13_csv_format_review`). A taken name refused: kept,
the message says how to resolve it. The tunnel slot red all day without a tunnel: task `14_contest_without_tunnel`.

## 08_organizer_rework/05_in_round_redesign/01_shared_frame

- **Status area layout**: three fixed-size slots, always shown, each a link: to do ("À faire : N", grey at 0, red
	above), tunnel (actif / inactif / reconnexion en cours: green, red, amber), clocks ("Horloges justes", "Horloge
	décalée : {name}", "{count} horloges décalées"). Why: fixed slots never reflow (L3) and every problem leads where
	it is handled, which the prototype's "first problem +N" does not. Fallback if it does not fit one row at 1024 px in
	French: a to-do slot plus one devices slot with the first problem and "+N". Side effect to review: on a day without
	the tunnel, its slot stays red.
- **Reconnecting tunnel**: shown, amber.
- **Links until the views exist**: Rounds → `/` (Live); Judges and devices → `/#judges` (the tunnel setup page counts
	as this view); Log → `/log` (history pages count as Log); Setup → `/setup` (badges count as Setup). To-do count →
	`/#flags`; tunnel off → `/tunnel-setup`; a clock gap → that judge's row, or `/#judges` for several.
- **"Set up the tunnel"** leaves the header; Live's tunnel line moves into the judges section and always shows the
	link, so the page stays reachable with the tunnel up.
- **Actions out of the header (L4)**: "Open the big screen" in Live's judges section; on Setup, "Print badges" and
	"Open the big screen" in one row under the title.
- **To-do count**: open flags for now, through one function that 02 (rounds view) extends with teams with no result
	(02 decides whether a grouped line counts 1 or N). "To do: N" replaces "N open flags"; `/header/status` replaces
	`/live/open-flags`. Translation keys left unused are removed.
- **Language switch**: "FR EN", current one marked, full name on hover, other query settings kept (as the prototype).
- **Page titles** (h1) stay at the top of each page's content, out of the header.
- **No contest yet**: the contest slot shows the app title ("Concours de puzzle" / "Puzzle contest").
- Small choices of the subagent, accepted: the clock wording "Horloges justes" / "Clocks in sync", "Horloge
	décalée : {name}" / "Clock off: {name}", "{count} horloges décalées" / "{count} clocks off"; colours grey/red for
	the to-do count, green/red for the clocks; the language switch in the app's order, EN then FR (the prototype shows
	FR first); the clock slot follows each judge's latest clock gap, as the judges table does.

## 08_organizer_rework/12_date_fields_in_french

- **Date and time fields**: text fields with one format whatever the browser, not the native widgets: dates day first
	`jj.mm.aaaa` (`/` and `-` accepted too), times 24 h `hh:mm` (`hh:mm:ss` for start and finish corrections); the
	server parses and refuses anything else in both languages; a date shows spelled out beside its field. Why: task 12
	found the native widgets follow the browser's language, not the page's: in an English browser a French page shows
	`mm/dd/yyyy` and AM/PM, and a day-first entry is refused or silently means another date. Alternatives: the native
	widgets with a format hint (risk stays), or separate day/month/year fields (heavier). Applies to the setup pages
	(`04_setup_tooling/01_setup_pages`) and to the in-round time fields (`05_in_round_redesign/02_rounds_view`: add a
	count or a finish, corrections), which today use `type="time"`.

## 08_organizer_rework/13_contest_id_on_phones

Taken by the subagent within the decided approach, accepted by the orchestrator:
- **A setup saved before the contest ID existed** gets its ID at its next edit, not on load (no write at start); until
	then its contest data carries no ID, which phones ignore. Harmless since no contest has run on the app; generating
	it on load would close the gap for old data folders (`src/contest/store.go`, `ChangeSetup`).
- **A phone holding items but no contest ID** (kept before this change) adopts the first ID it sees and keeps its
	items rather than deleting them, so an upgrade never loses real taps (`src/web/static/judge/judge.js`,
	`foreignCount`, `contest_seen`).
- **The server does not check the contest ID** on the batches it receives: the phone deletes first, as the task
	decided.

## 08_organizer_rework/05_in_round_redesign/04_log_view

- **Filters and detail are server-rendered**: `/log` stays a GET form (`round`, `number`, `sender`, `kind`,
	`event`); a small script submits it on change, the number field after a short pause, focus kept. Why: the URL is
	whole and shareable and the number link is the same URL. Alternatives: filtering in the browser (more script, the
	state out of the URL), or swapping fragments by fetch.
- **An event is selected by its position in the log** (`event=<n>`; the log is append-only, events have no ID).
- **A number link marks, the number field filters**: `/log?round=<id>&number=<n>` opens the team's round tab with that
	team's rows highlighted, the list not narrowed, the panel showing the team (result, open flags, items); typing the
	number in the filter narrows the list.
- **A way back**: `back=<local path>` in the URL, shown as "‹ Retour" / "‹ Back"; absent, no link. Only a local path
	(starting with one `/`) is accepted. A number tapped inside the log keeps the original `back` (no back stack), so
	Back always returns to where the organizer came from.
- **The old history pages** `/history/item/{id}` and `/history/team/{number}` become redirects to the matching `/log`
	URL until Live, which links to them, is retired.
- **Restore from the log** uses the existing handler, which honours a `back` field (local path only), rather than a
	second route doing the same.
- Small choices of the subagent, accepted: the number field filters through the URL parameter `only` (`number`
	marks); the sender filter lists the organizer and every judge of the setup; rows about 55 px high (touch target of
	the links), one line, never wrapping.

## 08_organizer_rework/05_in_round_redesign/02_rounds_view

- **A decided line** stays grey with Undo through the live refreshes; it goes when the page is reloaded or left. Why:
	read literally, "until the next refresh" gave Undo 2 s. Alternatives: a fixed time (1 min), or the literal 2 s.
- **A grouped "teams with no result" line counts 1** in the header, the round cards and the filters ("count of open
	to-do lines"); the line itself says how many teams.
- **Undo of an acceptance** (late finish, early count): a new event kind withdrawing it, listed in `docs/design.md`
	(Events); the other Undos use existing events (restore, a correction back, discarding the added item).
- **Live becomes `/live`**, trimmed to the judges section (tunnel line, big screen, judges table, QR codes) and the
	activity feed until judges and devices and the log replace them; its flags, ranking, start and add by hand go, so a
	flag is decided in one place. The header's Judges and devices link and clock slot point to `/live`.
- **The start correction** sits folded in the round's ranking side panel, keeping the cards small.
- **"Add this team" on an unknown number** links to the setup's new team panel with the number filled
	(`/setup/teams?team=new&number=N`); no team form in the to-do panel, since the team panel assigns existing
	participants. L8's part on this is written down as not fixed, with that reason.
- **Wording** of the view proposed by the subagent from the prototype and accepted (titles, card stages, start
	dialog, to-do filters, decided lines, ranking panel); "Discard the other count" on a "counted" flag included.
	Listed in the task's Outcome.
- Small choices of the subagent, accepted: the card clock keeps showing the elapsed time after the limit (as the
	prototype); a fetch with no answer says "Not saved: the laptop did not answer. Try again."

## 08_organizer_rework/04_setup_tooling/01_setup_pages

- **A participant name already taken is refused, not only warned**: the warning shows as the name is typed, Add
	refused until the name differs. Why: `docs/design.md` (Contest model) and the store already forbid two participants
	with one name (homonyms told apart in the name: "Marie Martin (Lyon)"), which keeps assigning by name and CSV rows
	unambiguous; `DESIGN.md` and the prototype said "warns", and `DESIGN.md` is corrected.
- **A script on the setup pages** (`static/setup.js`): saves stay plain form posts with a redirect; the script saves
	fields as they are left, filters the lists, builds member suggestions, and asks Save / Discard / Keep editing when
	leaving an unsaved team (the browser's own prompt on closing the tab). `docs/design.md` (Front-end stack) updated.
- **Undo**: one level, the last save, in a message fixed at the bottom left that stays until the next action; it puts
	back the setup as before that save through the edit rules, and is refused if the setup changed since.
- **A new team's number** is prefilled with the round's automatic number, updated when the round changes, editable.
- **Contest and rounds**: with no contest, name and date with "Create the contest"; then fields saved as they are
	left; "Add a round" form; deleting a round asks, giving its team count. A participant's name saves as it is left.
- **Placeholders**: the Import and export tab holds today's import form until 02; the Badges tab a link to `/badges`
	until 03. The judge PIN, big-screen links and QR codes stay on the Contest and rounds tab until judges and devices
	takes them.
- **Wording** proposed by the subagent from the setup prototype and accepted; listed in the task's Outcome.
- Small choices of the subagent, accepted: deleting a round is a folded "Supprimer la manche…" unfolding to a
	confirm button with the team count; the Add a round form above the round list. Left open: a refused contest, round
	or participant field shows the message but keeps the refused text until the page is reloaded.
- **Addresses**: `/setup`, `/setup/teams?team=N` (`team=new&number=N` for a new team), `/setup/participants?p=ID`,
	`/setup/import`, `/setup/badges`.

## 08_organizer_rework/04_setup_tooling/03_badges

- **The badges live in the Badges tab**: it shows them all as a preview and prints them with "Imprimer les badges
	(N)" (print styles show only the badges); `/badges` redirects to `/setup/badges`. No round filter (not asked for;
	"print all" would print a subset). Hint "Deux badges par page A4.".
- **"Imprimer ce badge"** in the team panel's button row, beside Delete, plain style; prints the saved team alone
	(not unsaved edits); absent for a new team.
- **A badge**: the number large, then the team name if it has one, else its participants' names, then the round
	small; today's print layout (two per A4 page) kept.

## 08_organizer_rework/04_setup_tooling/02_csv_round_trip

- **The file**: columns `number, round, team name, participant` in English whatever the page's language (matched
	ignoring case), one row per participant; the round by its name; exported with `;` and a UTF-8 byte order mark so a
	French Excel opens it in columns, as `teams.csv`; the import reads `,` or `;`.
- **Matching**: a team by its number (a new number is a removal plus an addition); a participant by name, ignoring
	case and extra spaces; a file never renames a participant, a new spelling creates one.
- **Removed**: a team missing from the file is deleted (refused for a started round); a participant left in no team
	is kept. **Changed**: another round, team name or set of members (order ignored).
- **Refused, never skipped**: rows of one number disagreeing on round or team name, a bad number, a row with no
	participant, a participant twice in a team or in two teams of a round, a file with no rows (so the blank template
	cannot wipe the teams); any refused line refuses the whole import, the lines listed.
- **Automatic numbers** skip the numbers of the file and of every current team, so a number freed by the import is
	not reused.
- **Flow**: upload → preview (added, changed with old and new, removed, participants created; or the refused lines)
	→ Confirm, re-checked against the setup as it is then; nothing held on the server; Undo after the import.
- **Wording** proposed by the subagent and accepted; listed in the task's Outcome.
- Left by the subagent, to look at when trying it: the refused lines' table repeats the line number (the messages
	start with "Line N:"); a started round's team removed is reported only once no line has an error; a team moved
	into a started round is refused by the store with the generic message, not by the preview.

## 08_organizer_rework/05_in_round_redesign/03_judges_and_devices

- **A judge's route** (internet or local network) is recorded in `judge_signed_in` by the router that took the
	sign-in; a judge switching route signs in again; older events show "-". A small change to an event
	(`docs/design.md`, Events). Alternatives: kept in memory (lost on restart), or no route column.
- **The big screen tile's state**: the laptop remembers in memory the last ranking fetch per route: "Affiché · il y a
	4 s", or "Pas affiché" after 30 s without one.
- **The view is `/judges`**: three tiles, the judges panel, the table refreshed every 2 s; the display to turn toward
	judges and the big screen's codes are full-window dialogs, route buttons switching the one code shown.
- **The tunnel setup** is a dialog from its tile (`POST /judges/tunnel`); `/tunnel-setup` goes; the local network
	test moves into its tile. Header: Judges and devices → `/judges`, clocks → the judge's row, tunnel slot → the
	tunnel tile.
- **Setup loses** the judge PIN, the big screen's codes and "Open the big screen"; the big screen tile is their one
	place.
- **Live keeps only the activity feed** until task 06, under the header's Log, titled "Activité récente".
- **Signed-out judges** leave the table, as today (the prototype kept them greyed).
- **Wording** proposed by the subagent from the prototype and accepted; colours internet dark blue, local network
	dark green. Listed in the task's Outcome.
- Small choices of the subagent, accepted: singular strings "Juges (1 connecté)" and "1 juge connecté : {names}";
	a sign-in from the laptop itself records no route; the big screen's internet code shows only while the tunnel is
	up.

## 08_organizer_rework/05_in_round_redesign/06_retire_live

- **What the walk found broken is fixed in a task of its own** (`05_in_round_redesign/07_fix_walk_findings`): the
	log's layout (L12, L13), the French tunnel slot cut to "Tunnel : in…", the round start's empty sender in the log,
	and a check of the judges table's clock gap. 06 closes after it.
- **The tunnel slot's French text "reconnexion en cours" shortens to "reconnexion"**, so the three states fit; the
	status keeps its fixed width, the slots sharing it differently.
- **L8, not fixed, with the reason**: one note per decision panel, sent with whichever button is pressed, rather than
	a note per button (one decision is taken per panel); "Add this team" stays a link to the setup's new team panel
	(decided for 02: the team panel assigns existing participants).
