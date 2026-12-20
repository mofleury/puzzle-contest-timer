Status: todo; depends on: 03_v1_build/02_contest_setup, 03_v1_build/04_flags_and_decisions
Labels: ready-for-agent

# 05: Judge sign-in and batch API

**Goal:** judges sign in with their name and the judge PIN, and the batch endpoint logs their finishes, cancels and counts exactly once, replying per item.

## Done when
HTTP tests:
- The contest gets a random 6-digit judge PIN, shown on the admin page; **New PIN** replaces it for new sign-ins and
  existing tokens keep working.
- Sign-in with a name and the PIN returns a token; the sign-in (ID, name, laptop time) is an event. A wrong PIN is
  answered after 1 s, one attempt at a time, with no lockout.
- The admin page lists signed-in judges (name, sign-in time) with a **Sign out** per judge; a signed-out token gets
  "signed out" on every item, and nothing is logged.
- The batch endpoint logs each well-formed item with the sign-in ID as the judge and replies per item: `sent`,
  `flagged` with its code and values, `error` for a known ID with a different body; a known ID with the same body is
  acknowledged again. An item is acknowledged only once its event is synced. The reply carries the laptop's time, and
  the contest data (teams, rounds, starts) when its version differs from the one the phone sent.
- The contest data endpoint and the batch endpoint refuse a missing token; the sign-in endpoint is open.
- Both phone-facing routers serve these endpoints.
- **Simulated judges** test: 5-10 judges as HTTP clients against the batch endpoint with lost replies, resends,
  duplicates, cancels, counts and a server restart in the middle; every acknowledged item is in the log exactly once,
  and the ranking and flags are the ones the inputs imply.

## Approach
Read `CODING_CONVENTIONS.md` first.

Design: [Listeners and access](../../design.md#listeners-and-access) (judge sign-in), [Messages and sending](../../design.md#messages-and-sending).

This is the judge page's whole JSON API: sign-in, batch, contest data. Nothing a signed-in judge sends is refused for
a rule; conflicts are flags. Every response the app serves carries the app header the service worker will check:
set it here if the skeleton did not.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
