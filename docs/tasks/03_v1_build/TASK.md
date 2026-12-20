Status: done; depends on: none; v1 built, tested and solo-checked on Android; the Rehearsal moved out to 07_rehearsal
Labels: ready-for-agent

# 03: V1 build

**Goal:** a rehearsal-ready v1. Judges' phones reach the organizer's laptop through the tunnel, or the local network
as the backup. They record finishes and counts and keep working through network cuts. The big screen shows each
round's live ranking, the organizer resolves flags and results export as CSV. Done when the Solo check passes (the
Rehearsal moved out, see **Pivots**).

Spec written from the resolved tickets of the map [First functional version](../01_first_functional_version/TASK.md).
Terms are in [GLOSSARY.md](../../../GLOSSARY.md). The design by area is in [design.md](../../design.md);
subtasks link to its sections.

## Problem Statement

The organizer runs a jigsaw puzzle contest with several rounds, about 5 volunteer judges on their own phones (iPhone
and Android) and up to about 200 teams. They need one shared clock per round, finishes recorded the moment a puzzle is
complete, counts of pieces placed for teams that run out of time, and a live ranking that everyone in the room can
see. The venue's internet is unreliable: a network cut or a laptop hiccup must never lose a finish or stop a judge
from recording. Mistakes will happen under pressure (a typo in a number, two judges recording the same team, a tap at
the wrong moment, a phone whose clock is off). The organizer must be able to see and fix each one without editing data
by hand, and export results at the end.

## Solution

One Go executable on the organizer's laptop, with no install and no build beyond `go build`.

- **Laptop pages** (localhost only): set up the contest, its rounds and teams (CSV import or by hand), print badges,
  start each round, see incoming finishes, flags and judges, resolve flags, inspect the log and export CSV. A setup
  page configures the tunnel.
- **Judge page** on the judges' phones, reached by scanning a QR code that carries the judge PIN. The judge types
  their name and is signed in for the whole contest. They tap **TERMINÉ** when a puzzle is complete, give the tap its
  number, and can fix or cancel their own finishes. At the time limit they record counts. Every action is saved on the
  phone first, in an outbox, then sent whenever the laptop is reachable. The page reloads offline through the tunnel.
- **Big screen**: every running round's clock and provisional ranking. It is shown on the laptop's second screen, on
  another device on the local network, or through the tunnel with a screen key.
- **Event log**: every action is an immutable event on disk. The state, rankings and flags are rebuilt from it.
  Nothing a judge sends is refused. Conflicts become flags for the organizer to decide.
- **Two routes for phones**: the ngrok tunnel (main, HTTPS, fixed domain) and the local network (backup, plain HTTP),
  both always on.

## User Stories

Contest setup
1. As an organizer, I want to create the contest with a name and a date, so that everything recorded on the day
   belongs to it.
2. As an organizer, I want to add rounds, each with a name, a piece total and a time limit, so that each puzzle
   competition has its own rules and ranking.
3. As an organizer, I want to import teams from a CSV (number, names, round), so that I can prepare registrations in a
   spreadsheet.
4. As an organizer, I want numbers assigned automatically when the CSV's number column is empty, so that I don't have
   to number teams myself.
5. As an organizer, I want to add a team by hand on the admin page, so that I can register someone without a CSV.
6. As an organizer, I want to add a team on the day, even after its round started, so that a late registration can
   still be timed and ranked.
7. As an organizer, I want numbers unique across the whole contest, so that a number alone tells the judge's phone
   the team's round.
8. As an organizer, I want to print badges showing each team's number, so that judges can read the number off the
   table.
9. As an organizer, I want a Practice round with practice badges (for example 901-905), so that the judge training
   uses the real contest, with sign-ins and outboxes that carry over, without touching the real rankings or exports.

Starting rounds and the clock
10. As an organizer, I want to start each round separately with one press of Start, so that rounds can begin at
    different times and overlap.
11. As an organizer, I want the round start stamped with the laptop's time, so that there is one reference clock.
12. As an organizer, I want to correct a round's start with a note, so that a late press of Start does not falsify
    every time in the round.
13. As an organizer, I want elapsed times, the clock and the time limit recomputed from a corrected start, so that the
    ranking follows the correction.

Joining as a judge
14. As a judge, I want to scan a QR code and type only my name, so that joining takes seconds.
15. As a judge, I want the judge PIN carried by the QR code's URL fragment, so that I never have to type it.
16. As a judge, I want the PIN removed from the address bar once I'm signed in, so that it doesn't linger on my
    screen.
17. As a judge, I want my sign-in to last the whole contest, with no expiry, so that I never get locked out mid-round,
    even after an offline reload.
18. As a judge, I want reopening the link or rescanning the QR code to keep my sign-in and my outbox, so that a closed
    tab costs nothing.
19. As a judge who turns up on the day, I want to join without being on any list, so that the organizer can recruit
    help at the last minute.
20. As an organizer, I want a random 6-digit judge PIN made for the contest and shown on the admin page, so that I can
    hand it out.
21. As an organizer, I want **New PIN** to replace the PIN without signing anyone out, so that a leaked PIN stops new
    sign-ins only.
22. As an organizer, I want to sign out one judge, so that I can remove a phone I don't trust.
23. As a signed-out judge, I want my queued actions kept and resent after I sign in again, so that nothing is lost.
24. As an organizer, I want each failed sign-in answered after 1 s, one at a time, with no lockout, so that guessing
    the PIN is slow and real judges are never locked out.
25. As an organizer, I want two judges with the same name kept apart, so that their finishes are not mixed up.
26. As an organizer, I want the admin page to list signed-in judges with their sign-in time, so that I know who is
    recording.

Recording finishes
27. As a judge, I want one big **TERMINÉ** button that records the tap time at once, so that the time is exact even
    before I read the badge.
28. As a judge, I want each tap to stay one tap, without the number pad opening, so that I can tap several teams
    finishing at once.
29. As a judge, I want taps waiting for a number listed with their times, so that I can number them one by one.
30. As a judge, I want a "+ TERMINÉ" on the number pad, so that I can record another finish while typing a number.
31. As a judge, I want the pad to move to the next waiting tap, oldest first, after I confirm, so that clearing a rush
    is fast.
32. As a judge, I want to see the team's names and round as I type the number, so that I can check against the badge.
33. As a judge, I want an unknown number to warn me ("not in the list, check the badge") but still be confirmable, so
    that a team missing from my list can still be recorded.
34. As a judge, I want the keypad to never move when a warning appears, and the confirm key to read **Valider quand
    même** while one shows, so that I never hit the wrong key.
35. As a judge, I want to adjust a waiting tap's time (−5 s, −1 s, +1 s, or typing a time of day) before confirming,
    so that a late tap can be corrected.
36. As a judge, I want to delete a waiting tap with two taps on the same button, so that a tap made by mistake goes
    away without a dialog.
37. As a judge, I want to see the elapsed time after confirming, or the time of day if my phone doesn't know the
    round's start, so that I can tell the team their result.
38. As a judge, I want **Corriger** on my own finishes to reopen the pad with the number and time filled in, so that
    a typo is fixed without losing the judge tap time.
39. As a judge, I want **‹ Retour** from a fix to change nothing, so that opening a fix by mistake is harmless.
40. As a judge, I want **Supprimer** (two taps) on my own finishes for a team that was not done, so that a false
    finish is withdrawn and no tap comes back.
41. As a judge, I want my own list (**Ma liste**) of every finish and count I made, with its status, so that I can
    check my work and read it out if needed.

Counts at the time limit
42. As a judge, I want a **Comptage** screen to type a number and see the team's names, so that I record the count
    for the right team.
43. As a judge, I want to enter either pieces placed or pieces remaining with a toggle, so that I count whichever is
    easier.
44. As an organizer, I want the laptop to derive the other value from the round's piece total, so that non-finishers
    are ranked by pieces placed.
45. As a judge, I want a recount to replace my count on the phone, so that I can correct a count without a cancel
    step.

Offline and resending
46. As a judge, I want every action saved on my phone before I'm told it's recorded, so that a network cut never loses
    one.
47. As a judge, I want a lasting "N non envoyés · Envoyer" counter, or "Tout est envoyé ✓", so that I always know
    what has reached the laptop.
48. As a judge, I want the outbox sent automatically on page load, on a new action, when the network returns, when
    the page becomes visible, and every 5-10 s while something is unsent, so that I never have to think about it.
49. As a judge, I want a **Send now** button, so that I can push the outbox when I know the network is back.
50. As an organizer, I want nothing sent when the outbox is empty, so that the tunnel's quota is never wasted on
    polling.
51. As a judge using the tunnel, I want the page to reload from the phone's cache while offline or while the laptop is
    stopped, signed in and with my outbox, so that a reload never shows an error page.
52. As a judge, I want the page never to cache or show ngrok's warning or error pages in place of the app, so that a
    tunnel hiccup doesn't break the page.
53. As a judge, I want an "📵 Ordinateur injoignable : tout est gardé ici" line in the issues footer when the laptop
    can't be reached, so that I know my work is safe.
54. As an organizer, I want a finish sent twice to count once, so that resends after lost replies never double a
    result.
55. As an organizer, I want an item acknowledged only after its event is synced to disk, so that an acknowledged item
    survives a laptop crash.
56. As an organizer, I want to restart the app on the same data and have every queued phone resend safely, so that
    restarting is always a safe escape hatch.

Clock check
57. As a judge, I want a footer line "⚠ Horloge décalée de N s : activez l'heure automatique" when my phone is more
    than 1 s off the laptop, so that I fix my clock before it matters.
58. As an organizer, I want every finish to carry the clock gap measured when it was made, so that I know whose times
    to check.

Feedback on the judge's phone
59. As a judge, I want each item marked **not sent**, **sent**, **sent, flagged** with the reason, or **error**, so
    that I know what the laptop thought of it.
60. As a judge, I want flags worded on my phone in my language from codes the laptop sends, so that the reason reads
    naturally ("42 déjà terminé, par Anna à 10:42:13").
61. As a judge, I want a flag shown full width under its item, with Corriger / Supprimer below, so that I can act on
    it.

Flags and the organizer's decisions
62. As an organizer, I want every well-formed message from a signed-in judge accepted and logged, never refused, so
    that no judge's work is thrown away by a rule.
63. As an organizer, I want the six flags (number already finished, unknown number, finish past the time limit,
    several counts for one team, count for a team with a counting finish, count before the time limit) computed from
    the log, so that each conflict waits for my decision.
64. As an organizer, I want each flag to apply its provisional rule until I decide, so that the ranking stays sensible
    meanwhile.
65. As an organizer, I want to discard a finish or a count, and restore it, so that a duplicate or a mistake stops
    counting without being deleted.
66. As an organizer, I want to correct a finish's number, so that a typo is fixed from the laptop.
67. As an organizer, I want to correct a finish's time, so that a phone with a wrong clock is fixed.
68. As an organizer, I want to accept a late finish or an early count, so that a legitimate edge case counts as it
    is.
69. As an organizer, I want to add a finish or a count by hand, so that items from a paper list or a judge's word are
    recorded.
70. As an organizer, I want an optional note on each decision, so that I remember why I made it.
71. As an organizer, I want the latest decision of each kind to win (number, time, discard/restore), so that I can
    change my mind.
72. As an organizer, I want a judge's cancel to always remove the finish, whatever I decided about it before, so that
    the judge's withdrawal is final.
73. As an organizer, I want a flag to clear on its own when the facts change (a start correction brings a finish
    within the limit, a team added makes a number known), so that I don't resolve what's already fine.
74. As an organizer, I want the rebuilt state independent of the order judge messages arrived in, so that late
    offline phones give the same result.

Organizer page
75. As an organizer, I want a flag list per round with the open-flag count in the page header, each flag with the
    item, reason, judge, time and its action buttons, so that I can work through them.
76. As an organizer, I want a recent activity feed showing each finish and count with its time and arrival time,
    items arriving more than 30 s late marked "arrived late (+12 min)", so that I notice offline phones catching up.
77. As an organizer, I want a judges panel with name, last message time, latest clock gap (red beyond 1 s) and number
    of items, so that I can spot a silent phone or a wrong clock.
78. As an organizer, I want the organizer view to show the judge tap time next to any adjusted or corrected time, so
    that every change is visible.
79. As an organizer, I want an item history (every event touching one finish or count, with time, who, before →
    after and which decision is current), opened from a flag, a ranking row or the feed, so that I understand an
    item before deciding.
80. As an organizer, I want a team history for one number, opened from a ranking row, so that I see everything about a
    team.
81. As an organizer, I want a full log filterable by number, judge, round and event kind, each event viewable as raw
    JSON, so that I can analyse the contest afterwards and debug at the rehearsal.
82. As an organizer, I want live views refreshed every 2 s without reloading the page, so that I see what judges do
    as it happens.

Ranking and export
83. As a spectator, I want each round ranked with finishers by time (fastest first), then non-finishers by pieces
    placed (highest first), so that the order is fair.
84. As a spectator, I want equal values to share a rank (1, 2, 2, 4) and times shown to the second, so that the
    ranking reads as expected.
85. As an organizer, I want teams with neither a time nor a count listed last, unranked, so that withdrawals need no
    special status.
86. As an organizer, I want an accepted late finish ranked after every finisher within the limit, so that accepting it
    does not overtake on-time teams.
87. As an organizer, I want to export each round's results as CSV at any time, so that I can publish them.
88. As an organizer, I want the export to warn about open flags ("3 open flags") and mark flagged rows in a column,
    without ever blocking, so that I know what is provisional.

Big screen
89. As a spectator, I want the big screen to show every running round's clock and provisional ranking, so that I can
    follow the contest.
90. As a spectator, I want the clock to tick smoothly in the browser and never jump on refresh, so that it looks
    right.
91. As a spectator, I want non-finishers added to the ranking as their counts arrive, so that the final order builds
    live.
92. As an organizer, I want no flag markers on the big screen, with the ranking changing silently once I decide, so
    that the room isn't distracted by internal issues.
93. As an organizer, I want the big screen open (read-only, 2 s refresh) on the local network, so that another device
    in the room can show it.
94. As an organizer, I want the big screen reachable through the tunnel only with a screen key, refreshed every 10 s,
    so that a remote display works as a last resort without opening the ranking to everyone or burning the quota.
95. As an organizer, I want the screen key separate from the judge PIN, so that the big-screen link can't be used to
    sign in.
96. As an organizer, I want the admin page to show "Big screen on another device" with the local address and the keyed
    tunnel link, as text and QR codes, so that I can set up a display quickly.
97. As an organizer, I want the judges' QR code shown only on the admin page, never on the big screen, so that the PIN
    is not shown to the room.

Routes, tunnel and setup
98. As an organizer, I want admin, setup and badge pages to answer only on localhost, so that no one on the Wi-Fi or
    the internet can change the contest.
99. As an organizer, I want the judge page and its API always served on the local network as well as the tunnel, with
    no mode to choose and no restart, so that switching routes is instant.
100. As an organizer, I want a **Local network** button showing the local QR code, one per local address, so that
     judges can switch when the tunnel fails.
101. As a judge, I want the three-step switch (check "N not sent", read unsent finishes to the organizer, scan the local
     QR code), so that switching routes loses nothing.
102. As an organizer, I want a setup page with links to ngrok's sign-up, authtoken and domain pages, fields for the
     authtoken and the fixed address, and **Save and test**, so that I set up the tunnel without a terminal.
103. As an organizer, I want **Save and test** to time out and show the agent's error (for example a wrong authtoken),
     so that it never hangs.
104. As an organizer, I want **Test local network** to show the local address to open on my phone, so that I check the
     backup route before the day.
105. As an organizer, I want the config kept in a file next to the executable, apart from the contest data, so that
     data backups don't carry my authtoken.
106. As an organizer, I want a fixed local port (8080 by default), so that the local QR code stays the same across
     starts.
107. As an organizer, I want the app to run on the laptop without config or with a failed tunnel, the admin page saying
     why and linking to setup, so that a tunnel problem never blocks the contest.
108. As an organizer, I want the tunnel state (**up**, **reconnecting**, **off** with the reason) on the admin page,
     following the endpoint and not only the agent (for example "endpoint is already online"), so that I know whether
     judges can reach me.
109. As an organizer, I want the judges' tunnel QR code shown only while the tunnel is up, so that no one scans a dead
     link.

Languages
110. As a judge, I want the judge page in French by default, with English available, so that it fits the contest's
     judges.
111. As an organizer, I want every page in English and French, so that the app serves both languages.
112. As a judge, I want everything to fit a 360 px wide phone in French, so that no button falls off the screen.

Rehearsal and training
113. As an organizer, I want a solo check script I can run alone with one Android phone, so that I find failures
     before involving anyone else.
114. As an organizer, I want a 30-minute rehearsal with an iPhone that also dry-runs the judge training, so that
     Safari and the training are proven before the day.
115. As an organizer, I want a half-page judge card and a training script, so that judges learn the page in 15 minutes
     at the venue.

## Implementation Decisions

Packages (seams named in the design document; each subtask decides its package's inner structure):
- **eventlog**: the only code touching files. Appends events and syncs each one before an acknowledgement. Reads the
  whole log back on start. One contest per data folder, next to the executable.
- **contest**: a pure rebuild, events → state: rounds, teams, judges, finishes, counts, rankings and flags. Every
  data change goes through one entry point that appends an event and rebuilds (or applies) the state. No code edits
  state directly.
- **server**: one router per listener. `127.0.0.1` serves everything. The local network serves the judge page, its API
  and the open big screen. The tunnel serves the judge page, its API and the keyed big screen. The phone-facing
  routers have no admin routes at all. Each router picks the big screen's refresh interval for its listener.
- **tunnel**: a small interface reporting **up** / **reconnecting** / **off** with a reason and serving a router,
  with an `ngrok-go` implementation and a fake. Tailscale Funnel could replace ngrok behind it later.
- **web**: `html/template` pages, the shared fragment-refresh script, one CSS file, the judge page's JavaScript
  modules and its service worker, EN/FR translation files. Everything goes through `go:embed`. A `-dev` flag serves
  them from disk.

Stack:
- `go build` is the whole build: no npm, React, bundler, htmx or TypeScript.
- Laptop pages are server-built HTML with plain forms (post, then redirect). Live views fetch an HTML fragment every
  2 s through one shared ~20-line script; the big screen's clock ticks in the browser from the round start and the
  laptop's time.
- The judge page is plain JavaScript modules with `render()` functions over the IndexedDB outbox, and a hand-written
  service worker scoped to the judge page's path. The fallback if rendering by hand gets messy is Preact + htm copied
  in as one ES module.
- QR codes are SVG made on the server with a Go QR library.
- The judge page's JSON API is the sign-in endpoint, the batch endpoint and the contest data. No other JSON API.

Events (immutable, each with the laptop time it was logged; organizer decisions carry an optional note and the ID of
the finish or count they act on):
- Setup and organizer: contest and rounds created, `team_added` (CSV import, by hand, or on the day), round started,
  `round_start_corrected`, judge signed in (with sign-in ID and token), judge signed out, judge PIN renewed.
- Judge messages as logged: finish, cancel, count.
- Decisions: `finish_discarded`, `count_discarded`, `finish_restored`, `count_restored`, `finish_number_corrected`,
  `finish_time_corrected`, `item_accepted`, `finish_added`, `count_added`.
- No event carries an aggregated or partial state. No "flag raised" or "flag resolved" event: flags are computed on
  each rebuild.
- Names not listed here are fixed by the subtask that introduces them.

Ordering rules in the rebuild:
- Judge messages give the same state whatever their arrival order. Ties break on phone time, then on the earliest
  finish. Decisions point at IDs.
- Organizer events are ordered by their laptop time, never by file position or filesystem timestamps. For each kind
  of decision on an item, the latest wins.
- A judge's cancel always removes the finish. Earlier decisions about it stay in the history with no effect.
- Finish time = the organizer's latest time correction, else the judge's adjusted time, else the judge tap time.
  Elapsed time is computed from the round's (possibly corrected) start.

Flags, provisional rule, organizer actions:
- **Number already finished** (code `dup`): the earliest finish time counts. Discard one, or correct its number.
- **Unknown number** (`unknown`): in no ranking. Correct the number, add the team, or discard.
- **Finish past the time limit** (`late`): out of the ranking. Accept it (it ranks after every on-time finisher and
  any count is ignored), correct its time, or discard it.
- **Several counts for one team** (`counted`): the latest by phone time counts. Discard the others or add the
  organizer's own count.
- **Count for a team with a counting finish** (`hasFinish`): the finish counts. Discard one. A count next to a late
  finish that is not accepted is normal and not flagged.
- **Count before the time limit** (`early`): it counts, with no tolerance window. Accept or discard it.
- A correction can create a new flag; it is computed like any other.

Judge messages and the batch API:
- Three message kinds, each with an ID made on the phone from `crypto.getRandomValues()` (not `randomUUID`, which
  the local network's plain HTTP lacks):
  - **finish**: finish ID, number, judge tap time, adjusted time if any, clock gap.
  - **cancel**: the ID of one of the judge's own finishes.
  - **count**: number, pieces, placed or remaining as entered.
- Messages carry the sign-in token. The laptop records the sign-in ID, never the name, as the judge.
- A **Fix** queues a cancel of the old finish and a new finish with the same judge tap time, together. There is no
  new message kind.
- One request carries the whole outbox, in order. The reply gives one result per item: `sent`, `flagged` with a flag
  code and its values, `error` (same ID, different body), or "signed out" for a revoked token, whose items stay
  queued. The reply also carries the laptop's time, and the contest data (teams, rounds, starts) when its version
  changed.
- An ID already logged with the same body is acknowledged again. A different body is a conflict (`error`).
- Every response the app serves carries an app header. The service worker caches and trusts only responses with it,
  and treats any `ngrok-error-code` header as not from the app. It never judges by body text, because ngrok's warning
  page comes with HTTP 200. Every phone fetch sends `ngrok-skip-browser-warning`. Trimmed from the tunnel and
  offline prototype (branch `prototype/tunnel-and-offline`, commit `7b0641c`):

  ```js
  function fromApp(res) {
    return res && res.ok && res.headers.get('X-Proto-App') === '1';
  }
  // fetch handler, network first: the cache answers whenever the network fails
  // or answers with anything that is not from the app; the API is never cached.
  if (fromApp(res)) { await cache.put(key, res.clone()); return res; }
  const cached = await cache.match(key);
  if (cached) return cached;
  ```

Judge page state: lift the pure `Judge` reducer of the judge page flow prototype (branch `prototype/judge-page-flow`,
commit `81834d6`). Its decision-rich parts, trimmed:

```js
// state
waiting: [],   // taps waiting for a number: {id, tapTime, adjustedTime|null}
outbox: [],    // every action, in order: finish | cancel | count, each with status and flag
editing: null, // id of the waiting tap on the number pad, or "fix"
fixing: null,  // a finish being fixed: {of, tapTime, adjustedTime, returnTo}; nothing queued until confirmed
clockGap: 0,   // phone minus laptop, ms, from the last reply

case "confirm_finish":
  // fix: queue cancel(old) + new finish with the same tapTime, together; return to where the fix started
  // otherwise: remove the waiting tap, queue the finish, open the oldest waiting tap if any
case "cancel_finish": // queue a cancel; no tap comes back
case "delete_waiting": // a waiting tap was never sent: just remove it
case "reply":
  const gap = a.phoneAt - (a.laptopTime + a.rtt / 2);  // clock check, half the round trip
  // each outbox item takes its status and flag from results[item.id]
```

The prototype's `autoOpen` setting is dropped: a tap never opens the pad. `nextAfterConfirm` is always on.

Judge page screens (French first):
- Tabs **Terminé (n en attente)**, **Comptage**, **Ma liste**. The header shows the clock, the judge name and the
  sent state.
- On screen, "participant" stands for the number. The domain terms stay Team and Number in code and docs.
- The keypad never moves: the name line above it has a fixed height ("?" for an unknown number) and warnings sit
  below it.
- The issues footer above the tabs shows only while there is an issue, one line each. The keys shrink so Valider stays
  above it.
- Deleting a waiting tap and cancelling a finish take a second tap on the same button within 3 s, never a dialog.
- Counts have no Fix or Cancel: a recount replaces the count on the phone, and the laptop flags `counted`.
- What the phone stores: the outbox (sent items stay, marked sent, and form Ma liste), waiting taps saved at the tap,
  the token, and the last team list and round data (service worker, network first). Nothing else.
- Storage loss (cleared data, a new origin) loses unsent actions. This is accepted.
- No Home Screen icon in v1: judges stay in their browser tab.

Access:
- The judge PIN is 6 random digits per contest. **New PIN** affects new sign-ins only. The QR URL is
  `/judge/#pin=…`.
- Each sign-in gets a random token and an ID, recorded as an event, valid for the whole contest. Only an organizer's
  sign-out revokes it.
- Open without a token: the judge page's files and the sign-in endpoint. The contest data and sending need the token.
- The tunnel and the local network are separate origins, so a judge signs in again when switching routes.
- The screen key is random per contest and travels as `/screen/?key=…`. A missing or wrong key is refused.

Tunnel and setup:
- `ngrok-go`, free plan, on the account's fixed dev domain named explicitly in the config (`WithURL`). `ngrok-go`
  reconnects on its own. There is no restart button: restarting the app is the escape hatch.
- The config lives in `config.json` next to the executable, a sibling of the data folder: authtoken, fixed address,
  local port (default 8080). No environment variables.
- **Save and test** writes the config, starts the tunnel with its own timeout, watches the agent's events and reports
  the agent's error.
- There is no in-app request counter. ngrok counts connections, not requests; the no-polling design stays anyway.

Teams: CSV columns are number, names (free text) and round. Empty numbers are assigned. Team size is not modelled. A
team belongs to exactly one round.

Translations: no hardcoded UI strings. Translation keys are kept in English and French files, with named
placeholders. The judge page defaults to French.

Build order (subtasks, one per slice, each with its automated tests as its **Done when**):
1. **Skeleton**: module, `go:embed` and `-dev`, translation files, the event log (synced before an acknowledgement),
   the three listeners and routers (the tunnel router behind the interface, with the fake), a placeholder admin page.
2. **Contest setup** → 1: contest, rounds, teams (CSV import and by hand), round start and start correction, badges.
3. **Rebuild and ranking** → 1: clean finishes and counts, independent of arrival order.
4. **Flags and organizer decisions** → 3.
5. **Judge sign-in and batch API** → 2, 3.
6. **Judge page, online** → 5: lifts the `Judge` reducer.
7. **Judge page, offline** → 6: service worker, resend triggers, "N not sent", clock check, issues footer.
8. **Big screen** → 1, 3.
9. **Organizer page** → 4, 5: the log views split into their own task if too big.
10. **Tunnel and setup** → 1, 5.
11. **Solo check** (HITL, `ready-for-human`) → 1-10.
12. **Rehearsal** (HITL, `ready-for-human`) → 11: outputs the revised judge card and the training script.

## Testing Decisions

A good test drives the app from outside the package or process, through the seam a user or another component uses,
and checks what comes out: a ranking, a flag, an HTTP reply, what a page shows. It never checks inner structure. Tests
write to a temporary folder, never to real data or config, and a test that logs an error fails. No ngrok in automated
tests.

Three seams, from the most cases to the fewest:

1. **The `contest` rebuild** (plain Go): events in, state out (rankings, flags, finish times). Most cases live here:
   - Shuffled orders of the same judge messages give the same ranking.
   - Each of the six flags with its provisional rule.
   - Every organizer decision, and "latest wins".
   - A judge's cancel overriding earlier decisions, and flags clearing when the facts change.
   - Ranking ties (1, 2, 2, 4), accepted late finishes ranking after on-time ones, unranked teams last.
   - The start correction, and CSV export content.
2. **Each listener's router via `httptest`**:
   - The batch endpoint: re-acknowledging a known ID with the same body, a conflict on a different body, "signed
     out" for a revoked token.
   - Sign-in: a 1 s answer to a failed attempt, **New PIN** keeping existing sign-ins.
   - What each listener serves: admin routes answer 404 on the local network and tunnel routers; the tunnel big screen
     refuses a missing or wrong screen key.
   - With the fake tunnel: the admin page's tunnel state and the QR code shown only while the tunnel is up.
   - **Simulated judges**, a Go test at this seam (not a script or CLI): 5-10 judges as HTTP clients with lost
     replies, resends, duplicates, cancels, counts and a server restart in the middle. Every acknowledged item is in
     the log exactly once, and the ranking and flags are the ones the inputs imply. No load test.
3. **chromedp against the real server** on localhost, needing Chrome on the development machine. It covers what needs
   a browser:
   1. Join from the QR URL: name, signed in, fragment removed. Reopening it keeps the sign-in and the outbox.
   2. Tap, number, confirm, shown as **sent**. An unknown number warns but can be confirmed.
   3. Offline (emulated): the finish is saved, "1 not sent", the offline reload comes from the service worker and is
      still signed in. Back online, it is sent.
   4. Laptop restart with items queued: each is logged once.
   5. Revoked judge: items stay queued, and a new sign-in resends them.
   6. Fix changes the number and keeps the judge tap time. Cancel leaves no waiting tap. A waiting tap can be deleted.
   7. The Count screen with the placed/remaining toggle.
   8. **sent, flagged** with the worded reason in Ma liste.
   9. Admin and big-screen fragments refresh, and the big-screen clock does not jump.

   Plus a **fake ngrok proxy** in front of the server. It serves the warning page (HTTP 200, `ngrok-error-code`) to
   GETs without `ngrok-skip-browser-warning`, and an ngrok-style error page while the server is stopped. Neither is
   ever cached, and the judge page still reloads offline.

The `Judge` reducer is covered through the chromedp cases. There is no separate JavaScript test runner, since there is
no npm. A reusable laptop-page component may get its own Go test.

Prior art: none in this repository yet; the skeleton sets the patterns. The prototypes show the shapes. The judge page
flow prototype's simulator checks are the training situations, and the tunnel and offline prototype's README checklist
became the Solo check.

HITL checks (subtasks 11 and 12): the steps of the Solo check and the Rehearsal in
[Test and rehearsal plan](../01_first_functional_version/11_test_and_rehearsal_plan.md), as amended by its comments.
That plan includes the long unattended tunnel run and iPhone Safari's warning page, offline reload and outbox resend.
Each fails into a new task.

## Out of scope

- Cross-platform release builds: v1 runs on the organizer's Windows laptop.
- QR scanning of badges: judges type the number.
- Online registration and payment.
- A Home Screen icon for the judge page.
- Withdrawal or disqualification statuses: such a team has neither time nor count.
- Zones or round assignment for judges: any judge records any team.
- An in-app ngrok request counter, polling of any kind from phones, server-sent events.
- Tailscale Funnel or a Cloudflare tunnel (the tunnel interface leaves room for them).
- Recovering a phone's lost storage: the own list, the "N not sent" counter and the organizer's paper list mitigate
  it.
- The "left for later" UX items of the judge page flow prototype (long names cut with "…", "rétablir" as a button,
  the phone's time picker, empty states, wording alternatives): a fresh UX review comes after the build.
- A load test, a CLI judge simulator, rehearsal data kept as a fixture.

## Further Notes

- Contest rules are guesses to confirm with the organizer when convenient: time limits and piece totals per round,
  whether rounds overlap, what counts as a placed piece. None blocks the design.
- The 30 s "arrived late" threshold is tuned at the rehearsal.
- Editing or removing a team after it is added is not decided. The Contest setup subtask picks the simplest event for
  it if needed.
- The training at the venue (15 min, Practice round, through the tunnel) is a checklist from the Rehearsal's output,
  not a task. It doubles as the go/no-go for the tunnel.
- Once this spec is broken into subtasks, the untracked `prototypes/` folder is deleted. The prototype branches stay,
  cited by commit.

## Pivots
- 2026-12-20: the Rehearsal (was subtask 13) moved out to `07_rehearsal`, run once the organizer is satisfied with
  the app after adjusting storage, participant management and the organizer's UX.

## State
Tasks 01-11 built by subagents, reviewed and merged on `master` (2026-12-20). `go test ./...` needs headless Chrome
(`CHROME_PATH`); see [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) for every decision taken while the user was
away. Solo check (12) passed (2026-12-20).

## Outcome
The v1 app in `src/` (packages `eventlog`, `contest`, `server`, `tunnel`, `web`, `config`), built by subtasks 01-11
with their automated tests, passed the Solo check on Android through the tunnel and the local network. Decisions taken
during the build are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md). A phone that opened the tunnel prototype
keeps the prototype's service worker on that domain and must have its site data cleared first.
