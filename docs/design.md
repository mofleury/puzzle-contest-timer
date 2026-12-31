# Design

What the code cannot say: the problem, the conditions the app must survive, the strategy and why, and the options
set aside. How it is done is in the code, and this document names no file, package or function in it: such
pointers drift. Terms are in
[GLOSSARY.md](../GLOSSARY.md).

## Problem and conditions

Timing and ranking of a jigsaw puzzle contest: one shared clock per round, judges recording finishes on their own
phones, the time left and the rankings on a big screen, results exported as CSV.

- The organizer runs it on their own laptop (Windows or macOS): one executable, no installation, no special hardware, no
  running cost. It serves every page itself and opens its own tunnel for the phones.
- About 5 volunteer judges, on their own phones (iPhone or Android, in the browser), with a few minutes of training.
- Up to about 200 teams, one or two big screens, rounds that may run at the same time.
- The venue's internet is unreliable: network cuts are the main risk on the day.

## Strategy

- **Phones stamp and keep everything.** A finish is timed by the judge's phone at the tap, online or offline through
  the same path. Every judge action is saved on the phone before the judge is told it is recorded, and the whole
  outbox is resent until acknowledged; an item's ID is made on the phone, so a resend is always safe.
- **The laptop never refuses; it flags.** A well-formed message from a signed-in judge is always logged. What needs a
  decision (a duplicate, an unknown number, a late finish, ...) is a flag, computed from the state, never stored; the
  organizer's decision is an event of its own and the original stays. The ranking is provisional while flags are
  open, and the export is never blocked.
- **An event log for the running contest, an editable setup apart from it** ([Setup and its edits](#setup-and-its-edits)).
- **The tunnel when the venue wants it, with the local network always on** ([Tunnel](#tunnel)).

## Contest model

- Numbers belong to teams and are unique across the contest, so a number tells the phone the round: judges never
  pick a round, and any judge records any team.
- Two participants never share a name: homonyms are told apart in the name itself ("Marie Martin (Lyon)").
- Participant and team names are saved without extra spaces, typed or imported. Those saved with some by an earlier
  version change only when edited or imported again, shown in the import's preview; opening a contest changes nothing.
- Automatic numbers use the round's hundreds (Solo 101-199, Duos 201-299), best effort; a number once given never
  changes. Why: the organizer expects fewer than 100 teams per round and at most nine rounds; the round shows in the
  number at no cost in the UI, while ranges set per round would need a size and rules for a full range.
- Badges print all at once, or one team from its panel for a late fix: late fixes come one team at a time, so a
  filter or a selection would add controls for nothing.
- Badges print on plain A4 or on pre-cut label sheets, each described by its label size, grid and gaps, centred on the
  page. The paper is remembered by the laptop's browser, not in the contest: it goes with the printer's tray. Cutting
  lines are a choice on every paper, so a label size can also be printed on plain paper and cut.
- A badge's text stays 4 to 5 mm inside its label: many printers cannot print the page's edge, and paper shifts.
- What counts as a placed piece is the organizer's rule, applied by the judges when counting.

### Setup and its edits

The setup (contest, rounds, participants, teams) is an editable document, saved whole with rolling backups and no
change history; the log keeps only what happens while rounds run. Why: in v1 the setup was events too, so nothing
could be edited or removed without a correction event. The log suits what judges send under pressure, where nothing
may be lost and every decision is traced; the setup needs editing, CSV round trips and no history.

- Once a round has started, its teams' number, round and deletion are locked and the round itself can only be
  renamed: that keeps the log meaningful. A team can still be added mid-round, for an emergency fix. Any other edit
  that contradicts the log is not refused: it shows as the existing flags (an unknown number).
- The CSV is the complete list of teams, one row per participant: the organizer exports, edits in a spreadsheet and
  imports again, which also deletes in batch. Participants the file leaves in no team are deleted too, so a name
  corrected in the file replaces the old one. Nothing is saved before a preview of what changes is confirmed, and one
  refused line refuses the whole file, so a file is never half applied.
- The teams CSV has no number: a team is found again by its round and team name (case and spaces aside), and a
  blank team name means a team of one, found by its participant. A team found keeps its number; a new one gets an
  automatic number, so a number always shows its round. Why: the organizer found asking for numbers awkward, and a
  typed number could contradict its round. Hence team names are unique within a round, and a team of
  two or more has a name, in the file and on the Teams tab, so every export imports back. A team renamed or moved in
  the file, or a solo participant's name corrected, reads as a team removed and one added with a new number (refused
  in a started round): such fixes after badges are printed go through the Teams tab.
- The rounds have a CSV of their own, one row per round, imported before the teams the same way, matched by name:
  columns repeated on every participant's row of the teams file could disagree, and a time limit would be changed on
  every row. The name is the key, so a rename in the file reads as a round deleted (with its teams, warned in the
  preview) and another added: renaming stays on the Rounds tab.
- Phones get setup edits made during a round: the contest data they receive follows the setup's version.
- One `setup.json`, not a file per contest, participants and teams: edits span them (a CSV import, deleting a round),
  and one file is saved by one atomic rename and checked whole; a backup is one consistent setup.
- One `events.jsonl` for the contest, not one per round: a judge's message carries a number, whose round can change
  after it is logged (a team added, a number corrected), so the round is derived at rebuild time; a judge's batch is
  logged all or none in one write; sign-ins and unknown numbers have no round. The Log's tab per round filters the
  one file.
- The data folder sits next to the executable and holds no secret (the tunnel config is beside it), so it can be
  copied to a USB stick during breaks. Restarting the app is always safe: the state is rebuilt from the setup and the
  log.
- Several contests are kept, one open at a time, at the same addresses; after a switch, judges sign in again.
- **A form of the organizer pages names the contest its page showed**, and changes nothing once another one is open, or
  when it names none. Why: a page left open in another tab looks alike and its rounds have the same IDs, so its forms
  would change the other contest; the notice over such a page comes only at its next refresh.
- A contest always has a name, a big screen key and a judges' PIN, from the moment it is made: the first start makes
  one named "Puzzle contest" (no page has told the language yet), so the organizer can import at once and no page
  has a "no contest yet" case.

## Timing

- Every time is the laptop's. A round's start is stamped by the laptop; a finish or a count by the phone, which knows how
  far its own clock is from the laptop's: every reply carries the laptop's time. Why correct, when automatic date and
  time was asked for before: a gap in seconds meant nothing to the organizer or the judges, and nobody should have a
  clock to set during a contest.
- **The phone corrects each tap once, at the tap**, with the gap it knows then, offline too. A later measure never moves a
  time the judge has seen, and a fix of a finish reuses its times. The page shows the laptop's time, so a time typed or
  adjusted is on that clock too.
- **A measure is off by half its round trip at most**, and carries that error. One less precise than the gap known, and
  that does not contradict it, does not replace it; two measures show that a clock moved only beyond their errors.
- **Each finish is checked before it is sent**: the gap is measured once more after the tap, by an empty batch when no
  other reply came meanwhile. If the two gaps differ by more than 1 s beyond their errors, the phone's clock changed
  between them, maybe before the tap: the finish time is uncertain. Why on every send and not only after a cut: a clock
  may change at any time, and the browser's own steady timer, which may stop while a phone sleeps, cannot tell a change
  from a sleep. Tapping never waits for it. The check goes with the finish and never changes after, so a resend stays
  identical.
- Not caught: a clock changed and changed back between two measures, a change hidden in the error of a slow reply, and a
  time typed on a phone set to another time zone than the laptop's. A count's time is corrected but not checked: it only
  tells an early count and the latest one.
- The log keeps, with each finish, the phone's own time at the tap, the gap applied and the one measured next. A finish
  without the phone's own time was recorded before phones corrected anything: its times are never corrected afterwards.
- The judge may adjust the time before confirming only; the judge tap time never changes and every value stays in
  the log.
- Nobody types a date: a typed time is on the day that puts it closest to a reference, on the laptop and on the phone.
  For a finish it is the middle of its team's round (the start plus half the time limit), else, for a number of no team
  or a round not started, when it was recorded (now, for one being added); for a round's start it is the current start;
  for the judge's typed time it is the tap. Why: rounds may run past midnight. Why the round rather than when the finish
  was recorded: one added the next morning, sent by a phone long offline, or stamped by a phone set to a wrong date
  still gets the right day. An Undo puts back the exact time, day included.
- Beyond a 24 h time limit the day of a typed time is ambiguous. Accepted, with a warning where the limit is set; a date
  field for such rounds was set aside, to keep the forms bare.

## Event log and flags

No event carries an aggregated or partial state. The rebuilt state does not depend on the order judge messages
arrived in, nor on any event's position in the file. An Undo is a new event reversing the decision (a restore, a
correction back, an acceptance withdrawn): the log never loses what was decided.

- **A decision on a finish's time or number, or an acceptance, names the version it is about**: the finish as its last
  correction left it, or as first recorded. Each correction makes a new version from the one it names, so a finish's
  corrections form one chain, and its values come from that chain, not from laptop times.
- **An acceptance holds only while its version is the current one.** A finish corrected after it was accepted is checked
  again and flagged if still wrong, even when the correction is undone: the organizer accepts again, which costs one
  click and avoids comparing values. Correcting a round's start leaves the finishes' versions, so also their
  acceptances, as they are.
- **A request about another version than the current one is refused and says so**, Undo included; the to-do line then
  shows the finish as it now is. Why names and not times: a page left open would otherwise accept a time nobody saw on
  it, and a laptop clock moved back would make an acceptance look older than the correction it accepts.
- Discards and restores are about the whole report, whatever its version. Between them, between an acceptance and its
  withdrawal, and between corrections of a round's start, the latest by laptop time wins.

### Flags

A flag clears when the facts change (a start correction, a team added) or when the organizer decides; there is no
"flag raised" or "flag resolved" event.

- **A report has one flag at most**, the first that applies: unknown number, before the start, number already finished,
  past the time limit, then uncertain time. What keeps a finish out of the ranking comes before what only casts a doubt
  on one that counts. Whatever its flag, the line of a finish with an uncertain time says so, since accepting it accepts
  its time too.
- An uncertain time counts until decided: it is wrong only if the clock changed before the tap, and the line gives the
  time the other gap would make. A time the organizer corrects is certain; an Undo back to the recorded one is not.

## Organizer views

Split by the organizer's jobs, not by kind of data: Rounds, Judges and devices, Log, Setup, under one shared header.
Why: v1's Live page held every job of the day on one 4000 px page. The organizer chose each layout on a prototype
with three variants.

- **The header's status is three slots of fixed size, always shown** (to do, tunnel, clocks), each leading to where
  it is handled: a status that appears or grows pushes the views around it, and a problem hidden behind "+N" leads
  nowhere. Without the tunnel its slot is a grey "No tunnel": red would alarm all day for a tunnel nobody wants.

- **Rounds is one to-do list for all rounds**: what matters during a round is stepping in when something needs the
  organizer; the ranking is not crucial and sits in a side panel. One list keeps two running rounds workable without
  splitting the screen, and gives unknown numbers a place (a line with no round). A live feed and progress counts on
  the cards were not wanted.
- **Rounds that play together, such as the categories, are started by one action at one same instant**, and stay rounds of
  their own in everything else (ranking, time limit, start correction): a "category" above the round would add a notion
  to every page for the sake of one tap.
- **One start dialog, two ways in**: from a round's card, where the round is ticked and locked and the others waiting can
  join it, and from a quiet link beside the title, with nothing ticked. A single start keeps its taps; the link only
  makes the common start known before the first one. Ticking on the cards was set aside (a forgotten tick blocks the
  single starts), and so was a second dialog.
- **A start cannot be undone, so what starts is what the dialog showed.** The open dialog keeps its rows: a round started
  or deleted elsewhere loses its tick and says why, a round added comes at the next opening. The laptop checks again, by
  name too since a deleted round's ID is used again: what no longer matches is left alone and named, the others start.
- **Playing in several rounds at once is a warning, never a refusal**: only the organizer knows whether the rounds really
  overlap for that person. It counts the running rounds too, and comes under the start button, which so never moves.
- **All the results export as one table with a round column**, not a file per round: it is filtered, sorted and pasted at
  once when publishing to the participants. Only started rounds are in it; a round's own export has the same columns. A
  team of one has no team name in it, even when it was given one: its participant says who it is. The warning beside
  the button counts every open flag, an unknown number included, as it may be the finish a ranked team lacks; the file
  can only mark the teams it lists.
- **The list stays still under the finger**: a new line lands at the end of its round's flags, and a decided line
  stays greyed with Undo until the next reload. Newest first would push the line about to be tapped; removing a line
  at once makes a second tap hit the wrong one; an Undo in a passing message fades before it is read. A line whose
  report is still flagged after a decision is not decided: it stays open where it was, even if its round changed, with
  its new reason and what was done.
- **Teams with no result make one line per round**: a big round reaches its time limit with dozens of them at once,
  expected work that would bury the flags as separate lines. Such a line counts as one in the to-do counts, which
  count lines to handle, not teams.
- **Setup is a page per thing**, a list beside its editor: with 100+ teams one page is too long. Participants are
  added only in their own tab, so a typo in a team panel cannot create a duplicate person. A team edit is never
  dropped silently: leaving it asks Save / Discard / Keep editing (saving on its own would skip the whole-team check,
  and drafts kept per team would pile up unseen).
- **Clock gaps are said in words** ("phone 1 s behind, corrected"), and alert no one while they are corrected. Only a gap
  over 1 minute, or one that moved between the judge's last two measures, is pointed out, there and in the header: the
  finish times deserve a look. The laptop knows only the gaps that come with finishes.
- **Judges and devices** shows one QR code at a time (a phone camera picks up the first code it sees), routes always
  in the same order, a colour per network. No "silent judge" status: phones send only when they have something to
  send, so any threshold would alarm every round; a keep-alive was set aside (it spends tunnel traffic).
- **Log**: a tab per round, the sender in a column of its own, since rounds drive an investigation and who sent an
  event is asked first.
- **The organizer can fix any report, and give any team a finish or count, from the Log's detail panel**: flags miss a
  judge who tapped the wrong team or a phone that died. The fixes are the to-do list's decisions, folded beside each
  report's history. Adding is offered only to a team without a result; otherwise its report is corrected.

## Big screen

- **The time left first, the ranking second**: players look up from their table to know how much time they have; the
  ranking matters once the round is over. A running round shows only a countdown, as large as the room
  allows, with its name in a box below; at its time limit its ranking comes by itself. The rankings of running rounds are a choice, off by default.
- **One countdown per moment that ends**: running rounds with the same start and time limit share a card, one clock over a
  box per round, since the same time shown twice makes the room look for a difference. A round alone has the same layout,
  so all running rounds read alike. With the rankings of running rounds on, each box holds its round's ranking.
- **One place per round, all of the same size, in the setup's order**: a shared card takes as many places as it has
  rounds, so a round keeps its place when it ends and people find it where it was. Two cases still move: rounds
  sharing a countdown that do not follow each other in the setup, put together at the first one's place, and three or
  four of them among four rounds, side by side while they run but two by two after. Why not larger running rounds, or rankings taking turns: nothing has to be
  prioritized, and whoever runs the screen makes room by picking fewer rounds.
- **Nothing scrolls**: nobody stands at the screen. A ranking shows the leaders that fit and says how many teams are
  left out, also when its round is alone on the screen.
- **Whoever runs the screen picks rounds, not a number of rounds**: with fewer places than rounds, only a person knows
  which ones the room needs. "All" follows the rounds as they start; a list of rounds stays as picked, so a round
  started later is not in it, and "All" is then shown off.
- **The choice is in the page's address**: it survives a reload, and two screens can show different rounds. The controls
  are on the screen itself, small and dim, where their effect is seen.

## Judge page and offline

- The outbox lives in IndexedDB; sent items stay and form the judge's own list. Storage loss (cleared data, another
  origin) loses unsent actions: accepted, mitigated by the own list, the "N not sent" counter and the organizer's
  paper list.
- The phone keeps the contest ID with its outbox and deletes an outbox of another contest: it can never be sent, and
  sent to the new contest its numbers would land on other teams. Phones reach every contest at the same address.
- IDs come from `crypto.getRandomValues()`: `randomUUID` needs a secure context, which the local network lacks.
- Nothing is sent while the outbox is empty: no polling (see the free plan's limits in [Tunnel](#tunnel)). A finish may
  take two requests, one to check the clock gap ([Timing](#timing)).
- The judge's own list shows an uncertain time as sent, with a plain line saying that the organizer checks it: the phone's
  clock is no mistake of the judge's.
- No Home Screen icon: judges stay in their browser tab and reopen the link or the QR code.
- Offline support is on in every configuration: the outbox and resending work on every route. The service worker
  (reloading the page offline) is registered wherever the browser allows one, a secure context: the tunnel, or the
  laptop itself; the local network's plain HTTP gets none. A judge who switches route reaches another origin, so what
  their phone had not sent is lost: accepted.
- The service worker is scoped to the judge page. It caches only
  responses carrying the app's own header and treats any `ngrok-error-code` header as not from the app: ngrok's
  warning page comes with HTTP 200 and its error page with 404, and neither may ever be cached. Responses are told
  apart by headers, never by body text.

## Listeners and access

- Three listeners: `127.0.0.1` serves everything and is trusted (the organizer never signs in); the local network
  and the tunnel serve only the judge page, its API and the big screen, with no admin routes at all.
- Judges sign in with their own name and the contest's shared judge PIN, carried in the QR code: no list of judges,
  no PIN per judge. A token lasts the contest; the organizer can sign one judge out, whose items stay queued. A
  failed sign-in is answered after 1 s; there is no lockout.
- The big screen through the tunnel needs a screen key, separate from the judge PIN; on the local network it is open
  and read-only.
- The tunnel and the local network are separate origins: a judge who switches routes signs in again.

## Tunnel

- Main route: ngrok's free plan through `ngrok-go`, inside the app, on the account's fixed dev domain. The fixed
  domain keeps one origin, and with it the judges' outboxes and sign-ins.
- Whether the tunnel is used is a setting of the app in `config.json`, off by default, turned on and off from the
  tunnel tile; Save and test turns it on, and turning it off keeps ngrok's settings. It belongs to the app, not to
  each contest: a tunnel following the open contest would have to start and stop on every switch and Undo. Without
  it, the QR codes offer only the local network.
- Backup route: the local network, always on, with no mode to choose: the venue's Wi-Fi or the organizer's own router
  (no internet needed). Plain HTTP means no service worker: the outbox and resending work while the page stays open,
  but the page cannot reload while the laptop is unreachable.
- Behind a small interface with a fake for tests; Tailscale Funnel could replace ngrok.
- `ngrok-go` reconnects on its own and a restart gets the domain back in under a second: restarting the app is the
  escape hatch, with no restart button.
- `config.json` beside the data folder, no environment variables; the local port is fixed so the local QR code stays
  the same.
- Free plan limits that matter: 1 GB out a month, 100 connections a minute. Phones never poll.

## Front-end stack

- Go, standard `net/http` and `html/template`; `go build` is the whole build: no npm, React, bundler, htmx or
  TypeScript. Everything is embedded with `go:embed`.
- Laptop pages are server-built HTML with plain forms (post, then redirect), with a small script on top where a page
  needs it; live views swap in an HTML fragment fetched every few seconds.
- The judge page is plain JavaScript modules over a pure reducer. Fallback if rendering by hand gets messy: Preact +
  htm copied in as one ES module.
- The JSON API exists only for the judge page.

## Tests

No automated test uses ngrok: a fake tunnel and a fake ngrok proxy (serving the warning and error pages) stand in.
