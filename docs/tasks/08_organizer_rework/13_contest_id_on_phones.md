Status: todo; depends on: 08_organizer_rework/03_setup_storage
Labels:

# 13: Contest ID on phones

**Goal:** a phone never sends one contest's messages to another: what it keeps carries the contest's ID, and an
outbox from another contest is deleted with a notice (`docs/design.md`, What the phone keeps).

## Done when
- `setup.json` holds the contest's ID, made at random when the setup is created; the judges' contest data carries it.
- The phone keeps the contest ID with its sign-in and its outbox. On a sign-in or a contest data with another ID, it
  deletes the old outbox and waiting taps and shows how many messages were deleted, in French and English; nothing of
  the old contest is ever sent.
- `./test.sh` passes, with a chromedp test: a finish left unsent on contest A, the laptop restarted on contest B's
  data folder, sign-in again: the notice shows, B's log holds no message from A.

## Approach
Found in `08_organizer_rework/11_setup_details`: v1 answers 401 for a token it does not know
(`src/server/judgeapi.go`, `authenticate`), the phone shows "signed out" (`src/web/static/judge/app.js`), and signing
in again sends the whole outbox (`app.js`, after `saveSignIn`): with a practice contest numbered like the real one,
a leftover training finish for 101 would become a finish of the real team 101. One contest open at a time
(`10_multiple_contests`), so URLs and QR codes do not change.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
