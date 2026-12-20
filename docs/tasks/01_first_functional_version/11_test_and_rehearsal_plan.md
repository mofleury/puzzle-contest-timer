Status: done; depends on: 01_first_functional_version/09_access_control, 01_first_functional_version/10_resolving_flags; automated tests in each build task (Go rebuild, HTTP and simulated-judge tests, chromedp with a fake ngrok), then a solo check, a 30 min rehearsal with an iPhone, and a 15 min judge training at the venue
Labels: wayfinder:grilling

# 11: Test and rehearsal plan

## Question

What does v1's test and rehearsal plan contain? The automated side: chromedp tests against the real server on
localhost ([Front-end stack](07_front_end_stack.md)), and whether a script simulating several judges' phones is worth
it and what it checks. The real-phone side: early tests on the local network, then a full-length rehearsal through
ngrok on iPhones and Androids, with the steps that settle what research left untested (ngrok's warning page with the
service worker and the iPhone Home Screen icon, no session cap over a full contest, offline periods and a laptop
restart, switching judges to the local network, the Windows firewall prompt), and what passing looks like.

## Outcome
Four layers, from cheapest to the contest day: automated tests, the organizer's **solo check**, a 30-minute
**rehearsal** with one or two helpers, and a 15-minute **training** of the judges at the venue. Preparation time is
short, so each later layer covers only what the earlier ones cannot.

Automated tests (each build task's **Done when**, not a testing task of their own):
- **Rebuild tests**, plain Go, on the event log → rankings and flags function: shuffled orders of the same judge
  messages give the same ranking; each of the six flags with its provisional rule; every organizer decision and
  "latest wins"; CSV export. Most cases live here.
- **HTTP tests** with `httptest` on each listener's router: the batch endpoint (an ID already logged with the same body
  is acknowledged again, a different body is a conflict, a revoked token gets "signed out"), sign-in (1 s answer to a
  failed attempt, New PIN), and what each listener serves (admin routes answer 404 on the local network and tunnel
  routers; the tunnel big screen refuses a missing or wrong screen key).
- **Simulated judges**: a Go test, not a script, runs 5-10 judges as HTTP clients against the batch endpoint with lost
  replies, resends, duplicates, cancels, counts and a server restart in the middle; every acknowledged item is in the
  log exactly once, and the ranking and flags are the ones the inputs imply. No load test, no CLI simulator.
- **No ngrok in automated tests** (quota). The tunnel listener's router is served on a localhost listener through the
  tunnel interface of [Tunnel choice](08_tunnel_choice.md); a fake tunnel reports up, reconnecting or off, to test the
  admin page's tunnel state and QR code.
- **chromedp** against the real server, for what needs a browser:
  1. Join from the QR URL (`/judge/#pin=…`): type a name, signed in, fragment removed from the address bar.
     Re-opening the QR URL when already signed in keeps the sign-in and the outbox.
  2. Tap, number, confirm, shown as **sent**; an unknown number warns but can be confirmed.
  3. Offline (emulated): finish saved, "1 not sent", offline reload served by the service worker and still signed in;
     back online, sent.
  4. Laptop restart with items queued: restart on the same data folder, items sent, each logged once.
  5. Revoked judge: items stay queued, a new sign-in resends them.
  6. Cancel to fix a number: the tap returns to the waiting list with its judge tap time. A waiting tap can be deleted.
  7. Count screen with the placed/remaining toggle.
  8. **sent, flagged** with the reason on the judge's list.
  9. Admin and big-screen fragments refresh; the big-screen clock does not jump.
  Plus a **fake ngrok proxy** in front of the server: the warning page's HTML for GETs without
  `ngrok-skip-browser-warning`, an ngrok-style error page while the server is stopped. Neither is ever cached, and the
  judge page still reloads offline.

**Solo check** (build task, HITL, the organizer alone with one Android phone, at home; depends on the build):
1. Setup from scratch: authtoken, fixed address, **Save and test** shows the tunnel up; allow the Windows firewall
   prompt on private networks; **Test local network** opens on the phone.
2. Scan the tunnel QR code: ngrok's warning page once, sign in with a name, record a finish.
3. Airplane mode: record 2 finishes, close the tab, reopen the URL offline: signed in, "2 not sent"; back online, sent.
4. Stop the app while the phone is offline: a reload shows the cached page, never ngrok's error page; restart the app,
   everything is sent.
5. Switch to the local network with the card's three steps; record a finish; a local-network page does not reload
   while the laptop is unreachable, as expected.
6. Big screen on both routes (local open; tunnel keyed link works, a wrong key is refused). Admin URLs answer 404
   from the phone on both routes.
7. Trigger each of the six flags (the phone plus **finish added by hand** playing a second judge) and resolve each with
   its intended action, so every organizer action has been clicked once.
8. **Long tunnel run**, unattended: app and tunnel up for at least a contest's length, the judge page open, a finish
   now and then; the tunnel state never left **up**, or recovered alone. Settles ngrok's session cap.
Passes when every step works. A failure becomes a task before the rehearsal.

**Rehearsal** (build task, HITL, 30 min, the organizer, Emi on an iPhone, maybe one more; depends on the solo check):
only what one Android phone cannot show.
- First 15 min: a **dry run of the training** with Emi as the trainee, practice badges and the judge card. Times the
  training and tests the card on someone who did not design it.
- Next 15 min:
  1. Emi joins by QR code in Safari through the tunnel: warning page once, then signed in.
  2. Airplane mode, 2 finishes, close the tab, reopen the URL offline: signed in, "2 not sent"; back online, sent.
  3. The app stopped while Emi is offline: her reload shows the cached page, never ngrok's error page.
  4. Two phones record the same number: **number already finished** on the second phone and in the flag list. Two
     phones count one team: **several counts**.
  5. Everyone switches to the local network with the card's three steps.
- Passes when every step works on the iPhone and the card needs no explanation beyond itself. A failure becomes a task
  before the contest; if Safari fails on the tunnel, iPhone judges go straight to the local network on the day.
- Outputs: the revised **judge card** and the **training script** (below).

**Training** (contest day, at the venue, 15 min, through the tunnel on the venue's network; a checklist, not a task):
it doubles as the go/no-go for the tunnel: if phones cannot reach it or it misbehaves, everyone switches to the local
network before the start. Run in a **Practice** round of the real contest with practice badges (for example 901-905),
so sign-ins and outboxes carry over to the real rounds and the real rankings and exports are untouched. The organizer
calls the situations:
1. Scan the QR code, sign in (2 min).
2. One plain finish.
3. Several teams finishing at once: tap, tap, tap, then give each waiting tap its number.
4. Typo in a number: cancel the finish, the tap returns to the waiting list, confirm with the right number.
5. Tapped at the wrong moment: tapped late, adjust the time before confirming; tapped by mistake, delete the waiting tap.
6. A count at the time limit, with the placed/remaining toggle.
7. 30 s of airplane mode: "1 not sent", then Send now.
The switch to the local network is explained, on the card, not practised.

**Judge card**: half a page, handed out at the training: the situations above, "stay in this browser tab; if closed,
reopen the link or scan the QR code again", what "N not sent" means, and the three-step switch to the local network.

Decided along the way:
- **No Home Screen icon in v1**: judges stay in their browser tab, since an iPhone icon has storage of its own. A closed
  tab is reopened from the link or the QR code (same origin, same outbox and sign-in).
- **A waiting tap can be deleted** on the phone; it was never sent, so the laptop never hears of it. (Amends
  [Offline judge design](06_offline_judge_design.md).)
- The "arrived late" threshold stays at 30 s, revisited after the first real contest. No full-length rehearsal with
  judges, no rehearsal data kept as a test fixture.

## Comments
- 2026-12-20: From [Access control](09_access_control.md): check admin routes are unreachable on the local network and the tunnel, the tunnel big screen refuses a missing or wrong screen key, a revoked judge's queued messages resend after a new sign-in, and a QR code joins in one step on both phone platforms.
- 2026-12-20: From [Resolving flags](10_resolving_flags.md): a test rebuilds the state from shuffled orders of the same judge messages and expects the same ranking; the rehearsal tunes the 30 s "arrived late" threshold and should provoke each of the six flags.
- 2026-12-20: From [Tunnel and offline prototype](13_tunnel_and_offline_prototype.md): iPhone Safari was not
  checked; the rehearsal with the iPhone runs the warning page, offline reload, laptop stopped and outbox resend checks
  on it (with the phone locked once during an outage).
- 2026-12-20: From [Judge page flow prototype](14_judge_page_flow_prototype.md): training situation 4 (typo) uses
  **Corriger** on the finish, not cancel; a team found not done is **Supprimer**. The judge card's first draft (French
  and English) is in the prototype on branch `prototype/judge-page-flow`; the rehearsal revises it. chromedp case 6
  becomes: Fix changes the number and keeps the judge tap time; Cancel leaves no waiting tap.
