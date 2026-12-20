Status: todo; depends on: 03_v1_build/01_skeleton, 03_v1_build/02_contest_setup, 03_v1_build/03_rebuild_and_ranking, 03_v1_build/04_flags_and_decisions, 03_v1_build/05_judge_signin_and_batch_api, 03_v1_build/06_judge_page_online, 03_v1_build/07_judge_page_offline, 03_v1_build/08_big_screen, 03_v1_build/09_organizer_page, 03_v1_build/10_log_views, 03_v1_build/11_tunnel_and_setup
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
Not started.

## Open questions
-

## Outcome
(filled when done)
