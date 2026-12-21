# Design

Timing and ranking of a jigsaw puzzle contest: one shared clock per round, judges recording finishes on their own
phones, a live ranking on a big screen, results exported as CSV. Terms are in [GLOSSARY.md](../GLOSSARY.md).

## Goal and users

One executable that the organizer starts on their laptop (Windows), with no installation, no special hardware and no
running cost. It serves every page itself and opens its own tunnel for the judges' phones.

| Who | Device | What they do | Signs in |
| --- | --- | --- | --- |
| Organizer | The laptop running the app | Sets up the contest, prints badges, starts rounds, resolves flags, exports results | No: the laptop is trusted |
| Judge | Own phone, iPhone or Android, in the browser | Taps Finish, gives the tap its number, fixes or cancels own finishes, records counts | Name and judge PIN |
| Team | None | Wears a badge with its number | No |
| Room | The big screen: the laptop's second screen or another device | Shows each running round's clock and ranking, read-only | No (screen key through the tunnel) |

Scale: about 5 judges, up to about 200 teams, one or two big screens.

## Contest model

- A **contest** is the whole day: a name and a date. One contest per data folder.
- It holds one or more **rounds**. Each round has a name, one puzzle with its piece total, a time limit, its own teams,
  one start and its own ranking. The organizer starts each round separately; rounds may overlap.
- A **participant** is a person, known by name only. Two participants never share a name: homonyms are told apart in
  the name itself ("Marie Martin (Lyon)"). Names match ignoring case and extra spaces.
- A **team** has one number, one round, one or more participants and an optional team name; with no team name it is
  shown by its participants' names. A participant is in at most one team per round, and in as many rounds as they
  like: the same people in another round are another team.
- **Numbers** belong to teams and are unique across the contest, so a number tells the judge's phone the round. Judges
  never pick a round.
- **Automatic numbers** use the hundreds as a round indicator, best effort: the n-th round, in creation order, numbers
  its teams from the smallest unused of n01-n99 (Solo 101-199, Duos 201-299), then of 1n01-1n99 for late additions
  past 99 (a 100th Duos team gets 1201). A number typed by hand, in the team panel or the CSV, is taken as it is if no
  other team has it. A number once given never changes, even if a round is deleted and the positions shift. Past nine
  rounds, a round's numbers and another's late additions mix (round 11's 1101-1199 are round 1's late additions); a
  taken number is skipped, so nothing collides. There is no number field on a round. Why: the organizer
  (2026-12-20) expects fewer than 100 teams per round and at most nine rounds; the round shows in the number at no cost
  in the UI, while ranges set per round would need a size and rules for a full range, and numbers by contest order put
  a late Duos team among Solo's numbers.
- Everyone sees the team name: the big screen, the judge's number pad, the organizer's ranking. The results export has
  both a team name and a participants column.
- **Badges** are a printable page, one per team: the number large, the team name and round small. The Badges tab
  prints every team; "Print this badge" in a team's panel prints that team alone, for a team added or renamed after
  the badges were printed (the organizer, 2026-12-20: late fixes are made one team at a time, so a filter or a
  selection of badges would add controls for nothing).

### Setup and its edits

The contest, its rounds, participants and teams are the **setup**, an editable document kept apart from the event
log, saved in place with no change history. The organizer edits it on the setup pages, the
main tool, or by CSV for bulk.

| What | Before its round starts | Once its round has started |
| --- | --- | --- |
| Contest name and date | Editable | Editable |
| Round | Fully editable, or deleted with its teams after a confirmation giving their count | Only its name |
| Team | Fully editable, or deleted | Members and team name editable; number, round and deletion locked |
| Adding a team | Allowed | Allowed, even while the round runs |
| Participant | Name editable; deleted only when in no team | Same |

Edits that contradict the log are not refused: they show up as the existing flags (a finish for a number that is no
longer any team's is `unknown`).

CSV, one row per participant in a team, columns `number, round, team name, participant`:
- Rows with the same number form one team; rows without a number but with the same team name in the same round form
  one team, numbered automatically; a row with neither is a solo team, numbered automatically. Numbers are assigned
  as in Contest model (Automatic numbers).
- An import is the complete list of teams: a preview shows the teams added, changed and removed and the participants
  created, and nothing is saved until the organizer confirms. Any line breaking a rule (an unknown round, a started
  round's team removed or renumbered, a participant in two teams of one round) refuses the whole import, listing the
  lines at fault. Rounds are created on the setup page, never by an import.
- The export gives the same columns; with no teams yet it is the headers only, a template to fill in.

Ranking within a round:
- Finishers by finish time, fastest first, then non-finishers by pieces placed, highest first.
- An accepted late finish ranks after every finisher within the time limit.
- Equal values share a rank (1, 2, 2, 4). Times are shown to the second.
- Teams with neither a time nor a count are listed last, unranked. There is no withdrawal or disqualification status.
- The ranking is provisional while flags are open (see [Event log and flags](#event-log-and-flags)).

At a round's time limit, judges record a **count** for each non-finisher: pieces placed or pieces remaining, whichever
is easier to count. The app derives the other value from the round's piece total. What counts as placed is the
organizer's rule, applied when counting.

## Timing

- **Round start**: stamped by the laptop clock when the organizer presses Start. A start correction is an event of its
  own (new time and a note). Elapsed times, the clock and the time limit follow the corrected start.
- **Finishes**: stamped by the judge's phone clock at the tap (the judge tap time), online or offline, through the
  same path. No clock offset is applied. ±1 s is accepted.
- **Judge adjustment**: before confirming only, the judge may adjust the time (−5 s, −1 s, +1 s, or typing a time of
  day). The phone sends the judge tap time and, if adjusted, the adjusted time.
- **Finish time**: the organizer's correction if any, else the judge's adjusted time, else the judge tap time. Every
  value stays in the log; organizer views show the judge tap time next to any adjusted or corrected time.
- **Clock check**: every reply from the laptop carries the laptop's time. The phone computes its gap, allowing for
  half the round trip. Beyond 1 s the judge page shows "turn on automatic date and time". Each finish carries the gap
  measured when it was made, and the organizer's judges panel shows the latest gap per judge.

## Event log and flags

### Events

The contest's state is its setup plus everything its events say. Everything that happens while the contest runs is an
immutable event; nothing is edited in place. Every data change goes through one entry point that logs the event, then
updates the state. The setup is not events ([Setup and its edits](#setup-and-its-edits)).

- Organizer actions: round started, `round_start_corrected`, judge signed in (sign-in ID, token, and the route it came by:
  `internet` or `local`, absent in older logs), judge signed out,
  judge PIN renewed, screen key created.
- Judge messages, logged as received: finish, cancel, count.
- Organizer decisions: `finish_discarded`, `count_discarded`, `finish_restored`, `count_restored`,
  `finish_number_corrected`, `finish_time_corrected`, `item_accepted`, `item_acceptance_withdrawn` (the Undo of an
  acceptance: the item is flagged again), `finish_added`, `count_added`.
- Every event carries the laptop time at which it was logged. Decisions carry the ID of the finish or count they act
  on and an optional note.
- No event carries an aggregated or partial state.

### On disk

- The data folder sits next to the executable. Only the storage packages touch it. It holds:
  - `setup.json`: the whole setup (contest, rounds, participants, teams), with the contest's ID, made at random when
    the setup is created (What the phone keeps). Rounds and participants have a stable ID;
    teams refer to their round and members by ID, and the log refers to rounds by ID, so names can change freely.
  - `setup_backups/`: the last 20 versions of `setup.json`, timestamped.
  - `events.jsonl`: one event log for the whole contest, every round in it. The Journal's tab per round is a view of
    it.
- The setup is saved whole on each edit (written to a temporary file, synced, then renamed over `setup.json`), so a
  crash leaves either the old setup or the new one; it has no change history.
- Each event is written and synced before anything depends on it: a judge's item is acknowledged only once its event
  is on disk.
- At start the whole log is read back and the state rebuilt. Restarting the app is always safe.
- The data folder holds no secret (the tunnel config lives beside it), so it can be copied to a USB stick as a backup
  during breaks.

### Rebuilding the state

- **Judge messages**: the rebuilt state does not depend on the order they arrived in. Ties break on phone time, then
  on the earliest finish.
- **Organizer events**: ordered by their laptop time, never by file position or filesystem timestamps. For each kind
  of decision on an item, the latest wins: number correction, time correction, discard or restore.
- A judge's **cancel** always removes the finish, whatever the organizer decided about it before.
- A judge's fix is a cancel plus a new finish with the same judge tap time.

### Flags

A **flag** is computed on every rebuild, never stored: there is no "flag raised" or "flag resolved" event. It clears
when the facts change (a start correction brings a finish within the limit, a team added makes a number known) or
when the organizer decides. A correction can create a new flag. The laptop never refuses a well-formed message from a
signed-in judge; it flags instead.

| Flag (code) | Provisional rule until decided | Organizer's actions |
| --- | --- | --- |
| Number already finished (`dup`) | The earliest finish time counts, the others are ignored | Discard one, or correct its number |
| Unknown number (`unknown`) | In no ranking | Correct the number, add the team, or discard |
| Finish past the time limit (`late`) | Out of the ranking | Accept it, correct its time, or discard it (the team then needs a count) |
| Several counts for one team (`counted`) | The latest by phone time counts | Discard the others, or add the organizer's own count |
| Count for a team with a counting finish (`hasFinish`) | The finish counts, the count is ignored | Discard one of them |
| Count before the time limit (`early`) | It counts; no tolerance window | Accept or discard it |

A count next to a late finish that is not accepted is the normal case and is not flagged.

### Organizer views

- **Shared header** on every organizer page, one row of fixed height: the contest's name (cut with "…", the name and
  date in full on hover), the four views (Rounds, Judges and devices, Log, Setup), the status and the language (FR,
  EN). The status is three fixed-size slots, each always a link: the open to-do count ("À faire : 3", to the to-do
  list), the tunnel's state (red when off, amber while reconnecting, to its tile) and the judges' clocks
  ("Horloge décalée : Léa" to that judge's row, "2 horloges décalées" to the judges). Actions (open the big screen,
  print badges) are in the pages, never in the header.
- **Rounds** (the page at `/`): a card per round above one to-do list for all rounds.
  - A card shows the round's name, its clock (elapsed time) and stage ("Pas démarrée", the remaining time while
    running, "Temps limite atteint"), and its count of open to-do lines; Start before the start, opening a confirmation
    that says a start cannot be undone, only corrected; Ranking after it.
  - The to-do list holds the unknown numbers ("Sans manche"), then round by round each round's flags oldest first
    and, once its time limit is reached, one line for its teams with neither a finish nor a count nor an open flag
    ("Solo : 23 équipes encore à compter"), which unfolds to the teams, each with add a count or add a finish (the
    time preset to now). Filters by round; each line tagged with its round. A grouped line counts as one line, in the
    header's count and on the cards.
  - A line opens its own decision panel with its own note; actions on the line's item, destructive ones in red; the
    other item of a flag (the earlier finish, the team's finish, the other count) in a box apart. A decision is sent
    without leaving the page: when it succeeds the line greys in place, saying what was decided, with Undo on the
    line, and stays there (through the live refresh) until the page is reloaded; when it is refused, what was typed
    stays and the reason shows in the panel. The list refreshes every 2 s while a panel is open, keeping that line,
    what is typed in it and the focus.
  - Undo records the reverse decision: a restore for a discard, `item_acceptance_withdrawn` for an acceptance, a
    correction back to the previous number or exact time, a discard for a finish or count added by hand.
  - The ranking opens in a side panel from its card, with the CSV export and the start correction (folded); a flag
    mark on a row leads to its to-do line; a team's number leads to its events in the log.
  - Time fields are text, 24 h (`hh:mm:ss`, `hh:mm` accepted), never the browser's time widget.
- **Judges and devices** (`/judges`): three tiles, each with its state and main action, above the judges.
  - Tunnel (`#tunnel`): up, reconnecting or off with the reason, what that means for the phones, and "Set up the
    tunnel…", which opens the tunnel setup in a dialog (`/judges/tunnel` is the view with it open).
  - Local network: active with the judge page's local addresses to test on a phone, or no network.
  - Big screen: showing (with its route and how long ago a screen last fetched the ranking, within 30 s; kept in
    memory) or not showing; "Open on this laptop", and "On another device…", a dialog with one QR code at a time.
  - Judges (`#judges`, a judge's row `#judge-<id>`): the count signed in, the judge PIN with "New PIN…", and a
    table: name with route and sign-in time, last message as a time ago ("12 s ago"), latest clock gap (red beyond
    1 s, with what to do on the phone), number of finishes and counts, "Sign out…". New PIN and sign-out each open a
    confirmation saying what happens to the phones. No "silent judge" status: phones send only when they have
    something to send.
  - "Sign judges in" opens a display filling the window, to turn toward the judges: one QR code (the judge page with
    the PIN filled in), the route chosen above it, the PIN as a fallback, and who has joined.
  - Every QR code has one code per route, always in this order: internet, then each local address; one is shown at
    a time, chosen by a button per route. A route that is not up is shown, disabled. The judges' display opens on
    internet (the first local address while the tunnel is down), the big screen's on the local network. Internet is
    dark blue, the local network dark green, for the codes and their buttons.
  - The tiles, the table and who has joined refresh every 2 s.
- **Recent activity** (`/live`, until the log replaces it): each finish and count with its time and its arrival
  time; items arriving more than 30 s after they happened are marked "arrived late (+12 min)".
- **Log** (`/log`): a tab per round plus "No round" (sign-ins, numbers no team has). An event's tab is its round, or
  that of its item's current number. Each tab lists its events newest first, one line each: laptop time, sender, kind,
  number, detail. Filters (number, sender, kind) apply as they are changed (`web/static/log.js` submits the form). Tapping
  an event shows beside the list the history of its finish or count (time, sender, what, whether the decision is
  current), a Restore button when it is discarded, its raw JSON, and its team (result, open flags, its other finishes and
  counts). The page's state is its URL: `round` (a round ID or `none`), `only` (the number filter), `sender`, `kind`,
  `event` (the event's position in the log) and `back` (a local path, shown as "‹ Back").
  `/log?round=<id>&number=<n>[&back=<path>]` is the link for a number tapped anywhere: that team's round tab with its
  events marked, not filtered; `h.numberURL` builds it. `/history/item/{id}` and `/history/team/{n}` redirect to it.
- **CSV export** per round: never blocked; it warns about open flags ("3 open flags") and marks flagged rows in a
  column.

The big screen shows the provisional ranking with no flag markers.

## Judge page and offline

Network cuts are the main risk on the day. The judge page keeps working through them; the laptop is the single
source of truth once items reach it.

### What the phone keeps

- An **outbox** in IndexedDB: every judge action, saved before the judge is told it is recorded. Sent items stay,
  marked sent, and form the judge's own list.
- **Waiting taps**, saved at the tap.
- The sign-in token.
- The **contest ID** with the sign-in and the outbox, given by the contest data. Phones reach every contest at the
  same address, so they share one storage across contests. A phone that finds another contest ID than its outbox's
  (the laptop now runs another contest) deletes that outbox and says so ("12 messages d'un autre concours
  supprimés"): it can never be sent, and sent to the new contest its numbers would land on other teams. Judges sign in
  again, a contest's judges being its own.
- The last team list and round data, cached by the service worker (network first), so an offline reload still shows
  team names.

Storage loss (cleared data, another origin) loses unsent actions; this is accepted. The own list, the "N not sent"
counter and the organizer's paper list mitigate it. There is no Home Screen icon: judges stay in their browser tab
and reopen the link or the QR code if it closes.

### Messages and sending

- Three kinds, each with an ID made on the phone from `crypto.getRandomValues()` (`randomUUID` needs a secure
  context, which the local network lacks):
  - **finish**: finish ID, number, judge tap time, adjusted time if any, clock gap.
  - **cancel**: the ID of one of the judge's own finishes.
  - **count**: number, pieces, placed or remaining as entered.
- A finish is sent only once confirmed with a number. A waiting tap never reaches the laptop.
- One request carries the whole outbox, in order, with the sign-in token. The reply gives a result per item and the
  laptop's time, plus the contest data (teams, rounds, starts) when its version changed. Setup edits change the
  version, so phones get them during a round.
- Results per item: **sent**; **sent, flagged** with a flag code and its values, worded on the phone in its language;
  **error** when an ID already logged comes with a different body (a bug); **signed out** for a revoked token, the item
  staying queued. An ID already logged with the same body is acknowledged again, so resending is always safe.
- Triggers: page load, a new action, `online`, the page becoming visible, every 5-10 s while visible and something is
  unsent, and a **Send now** button. Nothing is sent when the outbox is empty: no polling.

### Screens

French by default, English available. The team's number is called "Numéro" / "Number", never "participant" (a participant is a person). The judge page says "PIN des juges" / "Judge PIN", never "Code PIN".

- Tabs **Terminé (n en attente)**, **Comptage**, **Ma liste**. The header shows the clock, the judge's name and
  "N non envoyés · Envoyer" or "Tout est envoyé ✓".
- **TERMINÉ** records a tap and stays one tap: it never opens the number pad. Waiting taps are listed with their times.
- The **number pad** shows the team name and round as the number is typed. An unknown number warns ("not in the
  list, check the badge") but can be confirmed. It has its own "+ TERMINÉ" and the time adjustment. After confirming
  it shows the elapsed time (or the time of day if the round's start is unknown) and moves to the oldest waiting tap.
- **The keypad never moves**: the name line above it has a fixed height ("?" for an unknown number) and every warning
  sits below it. While a warning shows, the confirm key reads **Valider quand même**.
- **Corriger** on an own finish reopens the pad with its number and time. Saving queues a cancel and a new finish with
  the same judge tap time, together. **‹ Retour** changes nothing.
- **Supprimer** on an own finish is for a team that was not done: the finish is cancelled and no tap comes back.
- Deleting a waiting tap and Supprimer take a second tap on the same button within 3 s, never a dialog.
- **Comptage**: type the number, see the team name, enter pieces with a placed/remaining toggle. A recount replaces the
  count on the phone (the laptop flags `counted`). Counts have no Corriger or Supprimer.
- **Ma liste**: every own item with its status. A flag runs full width under its item, with Corriger / Supprimer below.
- **Issues footer** above the tabs, only while there is an issue, one line each: the clock gap, the laptop
  unreachable. The keys shrink so the confirm key stays above it.
- Everything fits a 360 px wide phone in French.

The page's logic is a pure reducer, `(state, action) => state`, over the waiting taps, the outbox, the screen and the
draft; rendering and storage sit around it.

### Service worker

- Registered only through the tunnel (HTTPS); its scope is the judge page's path, so laptop pages are never cached.
- Network first; the cache answers when the network fails.
- It caches and trusts only responses carrying the header the app sets on every response, and treats any
  `ngrok-error-code` header as not from the app. ngrok's warning page comes with HTTP 200 and its error page with
  404, and both must never be cached. Responses are told apart by headers, never by body text.
- The API is never cached. Every fetch from the page and the worker sends `ngrok-skip-browser-warning`.

## Listeners and access

Three listeners, each with its own router:

| Listener | Serves |
| --- | --- |
| `127.0.0.1` | Everything: admin, setup, badges, big screen, judge page |
| Local network (`http://<laptop IP>:<port>`) | Judge page and its API; big screen (open, read-only, 2 s refresh) |
| Tunnel | Judge page and its API; big screen behind the screen key (10 s refresh) |

The phone-facing routers have no admin routes at all. Each router sets the big screen's refresh interval for its
listener.

Judge sign-in:
- The judge types their own name and the contest's **judge PIN**. There is no list of judges and no PIN per judge.
- The PIN is 6 random digits per contest, shown on the judges and devices view. **New PIN** replaces it for new sign-ins and signs
  no one out.
- The judges' QR codes (tunnel and local network) carry the PIN in the URL fragment (`/judge/#pin=…`), so the judge
  types only their name. The page removes the fragment once signed in. These QR codes appear only on the judges and
  devices view, never on the big screen.
- Each sign-in gets a random token and an ID, recorded as an event. Messages carry the token; the laptop records the
  sign-in ID as the judge, so two judges with the same name stay apart.
- A token is valid for the whole contest, with no expiry. The organizer can sign out one judge: that phone's messages
  get "signed out", stay in its outbox, and resend after the judge signs in again.
- Each failed sign-in is answered after 1 s, one at a time. There is no lockout.
- Open without a token: the judge page's files and the sign-in endpoint. The contest data and sending need the token.
- The tunnel and the local network are separate origins: a judge who switches routes signs in again.

Big screen on another device:
- The **screen key** is random per contest and separate from the judge PIN (`/screen/?key=…`). A missing or wrong key
  is refused.
- The judges and devices view's "On another device…" shows the local addresses and the keyed tunnel link, as text
  and QR codes. Through the tunnel, the device clicks through ngrok's warning page once; this route is the last resort.

## Tunnel

- **Main route**: ngrok's free plan through `ngrok-go`, inside the app, on the account's fixed dev domain (named in the
  config). The fixed domain keeps one origin, and with it the judges' outboxes and sign-ins.
- **Backup route**: the local network, always on, with no mode to choose. Judges and the laptop join the venue's
  Wi-Fi, or the organizer's own router (which needs no internet). Plain HTTP means no service worker: the outbox,
  resending and the own list work while the page stays open, but the page cannot reload while the laptop is
  unreachable.
- The tunnel sits behind a small interface (state **up** / **reconnecting** / **off** with a reason, and a listener),
  with the ngrok implementation and a fake for tests. Another tunnel (Tailscale Funnel) could replace ngrok behind it.
- The tunnel state on the judges and devices view follows the endpoint, not only the agent's connection: for example
  "endpoint is already online" when a second copy of the app runs. The judges' tunnel QR code shows only while the
  tunnel is up; a route button per local address shows that address's code.
- `ngrok-go` reconnects on its own, and a restart gets the fixed domain back in under a second: restarting the app is
  the escape hatch, with no restart button.
- **Setup dialog** (from the tunnel tile): links to ngrok's sign-up, authtoken and domain pages with a line of
  guidance each; fields for the authtoken and the fixed address. **Save and test** writes the config, starts the
  tunnel with its own timeout and shows up or the agent's error (a wrong authtoken makes the agent retry forever). The
  local network tile lists the local addresses to open on a phone. The dialog tells the organizer to allow the app on
  private networks when the Windows firewall asks.
- **Config**: `config.json` next to the executable, beside the data folder: authtoken, fixed address, local port
  (8080 by default, fixed so the local QR code stays the same). No environment variables.
- Without config, or if the tunnel fails, the app still runs on the laptop; the tunnel tile says why and opens the
  setup dialog.
- Limits that matter on the free plan: 1 GB out a month and 100 connections a minute. Phones never poll.

Switching to the local network mid-contest (on the judge card):
1. Each judge checks the "N not sent" counter on the tunnel page.
2. If it is not zero, the judge reads those finishes from their own list and the organizer adds them by hand.
3. The judge scans the local network QR code.

Anything still queued on the tunnel page sends itself if the tunnel returns while that page is open; each ID is
logged once.

## Front-end stack

- **Go**, standard `net/http`, `html/template`. The Go module is `src/` (sources, `go.mod`); the repository root
  holds the docs. `go build` is the whole build: no npm, React, bundler, htmx or
  TypeScript.
- **Laptop pages** (admin, setup, badges, big screen): server-built HTML, plain forms (post, then redirect); badges are
  a print stylesheet. The setup pages add one script on top (`setup.js`): fields saved in the background as they are
  left, lists filtered as typed, the team panel's participant suggestions, and the Save / Discard / Keep editing
  question before leaving a team with unsaved changes. Judges and devices adds `judges.js`: buttons opening their
  dialog, and the route buttons showing one QR code at a time.
- **Live views** (big screen, the organizer's feed, flags and judges): one shared ~20-line script fetches an HTML
  fragment every 2 s (10 s for the keyed big screen through the tunnel) and swaps it in. The big screen's clock ticks
  in the browser from the round's start and the laptop's time, so it never jumps on refresh.
- **Judge page**: plain JavaScript modules, a few `render()` functions over the reducer and the IndexedDB outbox, and
  a hand-written service worker. Fallback if rendering by hand gets messy: Preact + htm copied in as one ES module.
- The JSON API exists only for the judge page: sign-in, the batch endpoint, the contest data.
- **QR codes**: SVG made on the server by a Go QR library.
- One hand-written CSS file: large touch targets and numbers for the judge page, print rules for badges.
- Everything is embedded with `go:embed`; a `-dev` flag serves templates and static files from disk
  (`src/web`, so run it from `src/`).
- **Languages**: every page in English and French, through translation keys with named placeholders; the judge page
  defaults to French.

Go packages:

| Package | Role |
| --- | --- |
| `eventlog` | The only code touching files: appends and syncs events, reads the log back |
| `contest` | Pure rebuild: events → state, rankings, flags |
| `server` | One router per listener |
| `tunnel` | The tunnel interface, ngrok and a fake |
| `web` | Templates, CSS, the shared refresh script, the judge page's JavaScript and service worker, translations |

## Tests and rehearsal

Automated tests are each build task's **Done when**. Tests write to a temporary folder, a test that logs an error
fails, and no automated test uses ngrok.

- **Rebuild tests** (plain Go, on `contest`): shuffled orders of the same judge messages give the same ranking; each
  flag with its provisional rule; every decision and "latest wins"; ranking ties; CSV export. Most cases live here.
- **HTTP tests** (`httptest` on each router): the batch endpoint (same body re-acknowledged, different body a
  conflict, revoked token "signed out"); sign-in (1 s answer to a failure, New PIN); admin routes answer 404 on the
  phone-facing routers; the tunnel big screen refuses a missing or wrong key; the fake tunnel drives the judges and
  devices view's tunnel state and QR code.
- **Simulated judges** (a Go test): 5-10 judges as HTTP clients with lost replies, resends, duplicates, cancels, counts
  and a server restart in the middle. Every acknowledged item is logged exactly once, and the ranking and flags are
  the ones the inputs imply.
- **chromedp** against the real server, for what needs a browser: joining from the QR URL; tap, number, confirm;
  offline (emulated) with an offline reload; a laptop restart with items queued; a revoked judge's resend; Corriger
  and Supprimer; the Count screen; flags worded on Ma liste; live fragments and the clock. A **fake ngrok proxy** in
  front of the server serves the warning page and the error page, which must never be cached.

Before the contest:
1. **Solo check**: the organizer alone with one Android phone, at home. Setup from scratch, joining through the
   tunnel, airplane mode and the app stopped, switching to the local network, the big screen on both routes, every
   flag triggered and resolved, and a long unattended tunnel run at least a contest's length.
2. **Rehearsal**: 30 minutes with a helper on an iPhone. A dry run of the training, then on the iPhone the warning
   page, an offline reload, the app stopped, two phones on one number and one team counted twice, and the switch to
   the local network. Outputs the judge card and the training script.
3. **Training** at the venue on the day, 15 minutes, in a practice contest (another data folder, deleted afterwards),
   through the tunnel: it doubles as the go/no-go for the tunnel. Judges then sign in to the real contest; their
   phones delete the training's outbox (What the phone keeps).

The **judge card** (half a page, French and English) covers the training situations, "stay in this browser tab; if
closed, reopen the link or scan the QR code again", what "N not sent" means, and the three-step switch to the local
network.

On the day: keep the laptop on mains power with sleep turned off, keep a paper list, export CSV regularly and copy the
data folder to a USB stick during breaks.

## Not in v1

- Builds for other platforms than the organizer's Windows laptop.
- QR scanning of badges: judges type the number.
- Online registration and payment.
- A Home Screen icon for the judge page.
- Withdrawal or disqualification statuses.
- Zones or rounds assigned to judges: any judge records any team.

## Open with the organizer

None blocks the design: the time limits and piece totals per round, whether rounds overlap, what counts as a placed
piece.
