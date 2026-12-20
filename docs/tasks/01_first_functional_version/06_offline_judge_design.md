Status: done; depends on: 01_first_functional_version/03_offline_storage_on_phones, 01_first_functional_version/05_where_finishes_are_stamped; the phone keeps only an outbox of judge actions, sent in one batch with phone-made IDs; the laptop accepts everything well formed and flags conflicts
Labels: wayfinder:grilling

# 06: Offline judge design

## Question

How does the judge page keep recording finishes through a network cut or a laptop outage? Decide: what the phone stores and where, finish IDs made on the phone so a finish sent twice counts once, how and when queued finishes are sent, what the judge sees (pending, sent, rejected), what a judge needs before the start (sign-in, round start times, team list), what happens when a phone reloads or loses its storage, and how a judge records piece counts for non-finishers at a round's time limit.

## Outcome
Terms are in GLOSSARY.md (Count, Flag).

What the phone stores (nothing more):
- An **outbox** in IndexedDB: every judge action, each saved before the judge is told it is recorded. Sent items stay
  in it, marked sent, and make up the judge's own list.
- The service worker caches the page and the last team list and round data (network first), so an offline reload
  still shows team names. Sign-in surviving an offline reload is left to [Access control](09_access_control.md).
- Taps waiting for a number are saved at the tap, so a reload never loses one.

Messages:
- Three kinds: **finish** (finish ID, number, judge tap time, adjusted time if any, clock gap, judge), **cancel**
  (of one of the judge's own finishes) and **count** (number, pieces placed or remaining as entered, judge). Each
  has an ID made on the phone (`crypto.randomUUID()`).
- A finish is sent only once confirmed with a number; there is no separate "finish recorded" message.

Sending:
- One request carries the whole outbox, in order; the reply gives a result per item and carries the laptop's time
  (clock check) and the contest data when its version changed.
- Triggers: page load, a new action, `online`, the page becoming visible, every 5-10 s while visible and the outbox is
  not empty, and a "Send now" button. Nothing is sent when the outbox is empty: no polling.
- The laptop acknowledges an item only after its event file is synced. An ID already logged is acknowledged again if
  the body is the same, answered as a conflict if it differs.

Laptop rules: every well-formed, signed-in message is accepted and logged; nothing is refused. Flagged for the
organizer: a number already finished, a number unknown to the laptop, a finish past the time limit, several counts
for one team (the latest by phone time counts until the organizer picks), a count for a team with a finish, a count
stamped before the time limit.

What the judge sees:
- Per item: **not sent**, **sent**, **sent, flagged** with the reason (for example "42 already finished, by Anna at
  10:42:13"), or **error** (same ID, different body: a bug). Flags are known only from the reply to that judge's own
  message; an earlier finish is not flagged afterwards on its judge's phone.
- A lasting "N not sent" counter, and the clock banner from [Where finish times are stamped](05_where_finishes_are_stamped.md).
- On entering a number: the team's names and round from the latest list; an unknown number gets a warning ("not in
  the list, check the badge") but can be confirmed.
- After confirming: elapsed time if the phone knows the round's start, else the time of day.

Cancelling and fixing: a judge can cancel any own finish at any time; the cancel is queued after the finish, even an
unsent one. To fix a number, cancel: the tap goes back to the waiting list with its judge tap time, and confirming it
again makes a new finish ID.

Counts at the time limit: a Count screen; type the number, see the names, enter placed or remaining (a toggle). The
laptop derives the other value from the round's piece total.

Storage loss (cleared data, Safari tab vs Home Screen icon, a new tunnel URL): unsent actions are lost; accepted.
Mitigated by the own list, the "N not sent" counter, briefing judges to keep one icon, the rehearsal, and the
organizer's paper list. Judges keep no paper list.

## Comments
- 2026-12-19: From [Tunnel choice](08_tunnel_choice.md): the local network route has no secure context, so IDs are made from `crypto.getRandomValues()` instead of `crypto.randomUUID()`.
- 2026-12-20: From [Test and rehearsal plan](11_test_and_rehearsal_plan.md): a waiting tap can be deleted on the phone (never sent); no Home Screen icon in v1, judges stay in their browser tab and reopen the link or QR code if it is closed, so the Safari tab vs Home Screen icon storage loss no longer applies.
- 2026-12-20: From [Judge page flow prototype](14_judge_page_flow_prototype.md): fixing a finish is no longer "cancel,
  the tap goes back to the waiting list". **Fix** opens the pad on the finish and queues a cancel plus a new finish
  with the same judge tap time, together; **Cancel** brings no tap back. Flags are sent as codes, worded on the phone.
