Status: done; every step passed on Android, once the prototype's leftover service worker was cleared from the phone
Labels: ready-for-human

# 12: Solo check

**Goal:** the organizer, alone at home with one Android phone, checks the real app end to end before involving anyone else.

## Done when
Every step works; a failure becomes a task before the Rehearsal.
1. Setup from scratch: authtoken, fixed address, **Save and test** shows the tunnel up; allow the Windows firewall
   prompt on private networks; **Test local network** opens on the phone.
2. Scan the tunnel QR code: ngrok's warning page once, sign in with a name, record a finish.
3. Airplane mode: record 2 finishes, close the tab, reopen the URL offline: signed in, "2 non envoyés"; back online,
   sent.
4. Stop the app while the phone is offline: a reload shows the cached page, never ngrok's error page; restart the app,
   everything is sent.
5. Switch to the local network with the judge card's three steps; record a finish; a local-network page does not
   reload while the laptop is unreachable, as expected.
6. Big screen on both routes (local open; the keyed tunnel link works, a wrong key is refused). Admin URLs answer 404
   from the phone on both routes.
7. Trigger each of the six flags (the phone, plus a finish added by hand playing a second judge) and resolve each with
   its intended action, so every organizer action has been clicked once.
8. **Long tunnel run**, unattended: app and tunnel up for at least a contest's length, the judge page open, a finish
   now and then; the tunnel state never left **up**, or recovered alone.

## Approach
Human task. Design: [Tests and rehearsal](../../design.md#tests-and-rehearsal). Record each step's result in **State**, and the
long run's duration and tunnel state history in **Outcome**.

## State
Done (2026-12-20).

## Open questions
-

## Outcome
All eight steps passed, as the organizer reported, using the Windows build from `dist/windows` with an Android phone.
The long tunnel run (step 8) passed too; its exact duration and tunnel state history were not written down.

One failure, not a bug in the app: at first the tunnel route showed the old prototype page. The prototype's service
worker, scoped to `/` on the same ngrok domain, was still installed on the phone. It replaced every response without
the `X-Proto-App` header with its cached page, and it never updated, because the app serves no `/sw.js` at the root.
Clearing the domain's site data (Chrome: Site settings → All sites → the domain → Delete & reset) fixed it. Only
phones that opened the prototype are affected; the Rehearsal (`07_rehearsal`) checks the iPhone for it first.
