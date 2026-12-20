# Decisions to review

Decisions taken by the orchestrating session during the build of 08 without asking the organizer (2026-12-20), each a
best guess to review at the end; subagents ask the orchestrator rather than decide. One entry per decision: the task, the question, what was chosen and why, the alternatives, and
where it shows in the code. Reviewed entries move to `DESIGN.md` or `docs/design.md`, or are reverted; then this file
goes.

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
