# Design

What the code cannot say: the problem, the conditions the app must survive, the strategy and why, and the options
set aside. How it is done is in `src/`, each package's header giving its role. Terms are in
[GLOSSARY.md](../GLOSSARY.md).

## Problem and conditions

Timing and ranking of a jigsaw puzzle contest: one shared clock per round, judges recording finishes on their own
phones, a live ranking on a big screen, results exported as CSV.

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
- **The tunnel, with the local network as backup** ([Tunnel](#tunnel)).

## Contest model

- Numbers belong to teams and are unique across the contest, so a number tells the phone the round: judges never
  pick a round, and any judge records any team.
- Two participants never share a name: homonyms are told apart in the name itself ("Marie Martin (Lyon)").
- Automatic numbers use the round's hundreds (Solo 101-199, Duos 201-299), best effort; a number once given never
  changes. Why: the organizer (2026-12-20) expects fewer than 100 teams per round and at most nine rounds; the round
  shows in the number at no cost in the UI, while ranges set per round would need a size and rules for a full range.
  `src/contest/numbers.go`.
- Badges print all at once, or one team from its panel for a late fix: late fixes come one team at a time, so a
  filter or a selection would add controls for nothing (the organizer, 2026-12-20).
- What counts as a placed piece is the organizer's rule, applied by the judges when counting.

### Setup and its edits

The setup (contest, rounds, participants, teams) is an editable document, saved whole with rolling backups and no
change history; the log keeps only what happens while rounds run. Why: in v1 the setup was events too, so nothing
could be edited or removed without a correction event. The log suits what judges send under pressure, where nothing
may be lost and every decision is traced; the setup needs editing, CSV round trips and no history.

- Once a round has started, its teams' number, round and deletion are locked and the round itself can only be
  renamed: that keeps the log meaningful. A team can still be added mid-round, for an emergency fix. Any other edit
  that contradicts the log is not refused: it shows as the existing flags (an unknown number). `checkEdit` in
  `src/contest/setup.go`.
- Phones get setup edits made during a round: the contest data they receive follows the setup's version.
- One `setup.json`, not a file per contest, participants and teams: edits span them (a CSV import, deleting a round),
  and one file is saved by one atomic rename and checked whole; a backup is one consistent setup.
- One `events.jsonl` for the contest, not one per round: a judge's message carries a number, whose round can change
  after it is logged (a team added, a number corrected), so the round is derived at rebuild time; a judge's batch is
  logged all or none in one write; sign-ins and unknown numbers have no round. The Log's tab per round filters the
  one file.
- The data folder sits next to the executable and holds no secret (the tunnel config is beside it), so it can be
  copied to a USB stick during breaks. Restarting the app is always safe: the state is rebuilt from the setup and the
  log. `src/setupfile`, `src/eventlog`, `src/contest/store.go`.

## Timing

- A round's start is stamped by the laptop clock; finishes by the judge's phone clock. No clock offset is applied:
  every reply carries the laptop's time and the judge page asks to turn on automatic date and time beyond 1 s of gap.
- The judge may adjust the time before confirming only; the judge tap time never changes and every value stays in
  the log.

## Event log and flags

No event carries an aggregated or partial state. The rebuilt state does not depend on the order judge messages
arrived in; organizer events are ordered by laptop time, never by file position. Event kinds: `src/contest`
(`events.go`, `judge.go`, `decisions.go`).

### Flags

A flag clears when the facts change (a start correction, a team added) or when the organizer decides; there is no
"flag raised" or "flag resolved" event. Flag codes, their provisional rules and how the ranking applies them:
`src/contest/flags.go`, `src/contest/ranking.go`.

## Organizer views

Split by the organizer's jobs, not by kind of data: Rounds, Judges and devices, Log, Setup, under one shared header.
Why: v1's Live page held every job of the day on one 4000 px page (`08_organizer_rework/02_ux_review`). The organizer
chose each layout on a prototype with three variants (branch `prototype/organizer-views`, 2026-12-20).

- **Rounds is one to-do list for all rounds**: what matters during a round is stepping in when something needs the
  organizer; the ranking is not crucial and sits in a side panel. One list keeps two running rounds workable without
  splitting the screen, and gives unknown numbers a place (a line with no round). A live feed and progress counts on
  the cards were not wanted.
- **The list stays still under the finger**: a new line lands at the end of its round's flags, and a decided line
  stays greyed with Undo until the next reload. Newest first would push the line about to be tapped; removing a line
  at once makes a second tap hit the wrong one; an Undo in a passing message fades before it is read.
- **Teams with no result make one line per round**: a big round reaches its time limit with dozens of them at once,
  expected work that would bury the flags as separate lines.
- **Setup is a page per thing**, a list beside its editor: with 100+ teams one page is too long. Participants are
  added only in their own tab, so a typo in a team panel cannot create a duplicate person. A team edit is never
  dropped silently: leaving it asks Save / Discard / Keep editing (saving on its own would skip the whole-team check,
  and drafts kept per team would pile up unseen).
- **Judges and devices** shows one QR code at a time (a phone camera picks up the first code it sees), routes always
  in the same order, a colour per network. No "silent judge" status: phones send only when they have something to
  send, so any threshold would alarm every round; a keep-alive was set aside (it spends tunnel traffic).
- **Log**: a tab per round, the sender in a column of its own, since rounds drive an investigation and who sent an
  event is asked first.

## Judge page and offline

- The outbox lives in IndexedDB; sent items stay and form the judge's own list. Storage loss (cleared data, another
  origin) loses unsent actions: accepted, mitigated by the own list, the "N not sent" counter and the organizer's
  paper list.
- The phone keeps the contest ID with its outbox and deletes an outbox of another contest: it can never be sent, and
  sent to the new contest its numbers would land on other teams. Phones reach every contest at the same address.
- IDs come from `crypto.getRandomValues()`: `randomUUID` needs a secure context, which the local network lacks.
- Nothing is sent while the outbox is empty: no polling (see the free plan's limits in [Tunnel](#tunnel)).
- No Home Screen icon: judges stay in their browser tab and reopen the link or the QR code.
- Offline support is on in every configuration: the outbox and resending work on every route. The service worker
  (reloading the page offline) is registered wherever the browser allows one, a secure context: the tunnel, or the
  laptop itself; the local network's plain HTTP gets none. A judge who switches route reaches another origin, so what
  their phone had not sent is lost: accepted.
- The service worker is scoped to the judge page. It caches only
  responses carrying the app's own header and treats any `ngrok-error-code` header as not from the app: ngrok's
  warning page comes with HTTP 200 and its error page with 404, and neither may ever be cached. Responses are told
  apart by headers, never by body text.

`src/web/static/judge`, `src/server/judgeapi.go`.

## Listeners and access

- Three listeners: `127.0.0.1` serves everything and is trusted (the organizer never signs in); the local network
  and the tunnel serve only the judge page, its API and the big screen, with no admin routes at all.
  `src/server/server.go`.
- Judges sign in with their own name and the contest's shared judge PIN, carried in the QR code: no list of judges,
  no PIN per judge. A token lasts the contest; the organizer can sign one judge out, whose items stay queued. A
  failed sign-in is answered after 1 s; there is no lockout.
- The big screen through the tunnel needs a screen key, separate from the judge PIN; on the local network it is open
  and read-only.
- The tunnel and the local network are separate origins: a judge who switches routes signs in again.

## Tunnel

- Main route: ngrok's free plan through `ngrok-go`, inside the app, on the account's fixed dev domain. The fixed
  domain keeps one origin, and with it the judges' outboxes and sign-ins.
- Backup route: the local network, always on, with no mode to choose: the venue's Wi-Fi or the organizer's own router
  (no internet needed). Plain HTTP means no service worker: the outbox and resending work while the page stays open,
  but the page cannot reload while the laptop is unreachable.
- Behind a small interface with a fake for tests; Tailscale Funnel could replace ngrok. `src/tunnel`.
- `ngrok-go` reconnects on its own and a restart gets the domain back in under a second: restarting the app is the
  escape hatch, with no restart button.
- `config.json` beside the data folder, no environment variables; the local port is fixed so the local QR code stays
  the same.
- Free plan limits that matter: 1 GB out a month, 100 connections a minute. Phones never poll.

Switching to the local network mid-contest (on the judge card):
1. Each judge checks the "N not sent" counter on the tunnel page.
2. If it is not zero, the judge reads those finishes from their own list and the organizer adds them by hand.
3. The judge scans the local network QR code.

## Front-end stack

- Go, standard `net/http` and `html/template`; `go build` is the whole build: no npm, React, bundler, htmx or
  TypeScript. Everything is embedded with `go:embed`.
- Laptop pages are server-built HTML with plain forms (post, then redirect), with a small script on top where a page
  needs it; live views swap in an HTML fragment fetched every few seconds.
- The judge page is plain JavaScript modules over a pure reducer. Fallback if rendering by hand gets messy: Preact +
  htm copied in as one ES module.
- The JSON API exists only for the judge page.

## Tests and rehearsal

No automated test uses ngrok: a fake tunnel and a fake ngrok proxy (serving the warning and error pages) stand in.

Before the contest:
1. **Solo check**: the organizer alone with one Android phone, at home (`03_v1_build/12_solo_check`).
2. **Rehearsal**: 30 minutes with a helper on an iPhone, what one Android phone cannot show, and a dry run of the
   training (`07_rehearsal`). Outputs the judge card and the training script.
3. **Training** at the venue on the day, 15 minutes, in a practice contest, through the tunnel: it doubles as the
   go/no-go for the tunnel. Judges then sign in to the real contest; their phones delete the training's outbox.

The **judge card** (half a page, French and English) covers the training situations, "stay in this browser tab; if
closed, reopen the link or scan the QR code again", what "N not sent" means, and the three-step switch to the local
network.

On the day: keep the laptop on mains power with sleep turned off, keep a paper list, export CSV regularly and copy the
data folder to a USB stick during breaks.

## Open with the organizer

None blocks the design: the time limits and piece totals per round, whether rounds overlap, what counts as a placed
piece.
