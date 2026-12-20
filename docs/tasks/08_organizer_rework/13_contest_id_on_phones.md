Status: done; depends on: 08_organizer_rework/03_setup_storage; setup.json holds a random contest ID; phones delete another contest's outbox at sign-in with a notice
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
Done; every Done-when item holds.

## Open questions
-

## Outcome
- `contest.Setup.ContestID` (`contest_id` in `setup.json`): `Store.ChangeSetup` makes it at random (`rand.Text()`) at the
  first save and overwrites any value a change sets with the stored one, so it never changes. A setup saved before this
  task gets its ID at its next edit; until then its contest data carries an empty ID, which phones ignore. `State.ContestID`
  shows it.
- The sign-in reply and the judges' contest data (hence its version) carry `contest_id`. The server does not check it on
  batches: the phone deletes first.
- Phone (`src/web/static/judge`): the judge state keeps `contestId` with the outbox and waiting taps (one save, so the
  deletion and the new ID are atomic); the sign-in record has it too. `seeContest` in `app.js` runs on a sign-in reply and
  on contest data before anything is sent: another ID deletes the outbox and waiting taps (the `contest_seen` action),
  and a notice with the count (`judge.other_contest_deleted_*`) stays on the issues line until dismissed. If the deletion
  cannot be saved, the sign-in fails and nothing is sent. A phone with items but no contest ID yet (kept before this task)
  adopts the first ID it sees and keeps its items.
- Tests: `contest/contest_id_test.go` (made once, kept across edits and a restart, differs per contest),
  `server/contest_id_test.go` (sign-in and contest data), `server/judgepage_contest_id_browser_test.go` (finish unsent on
  contest A, laptop restarted on contest B's folder, sign-in again: notice shown, B's log empty).
- `docs/design.md` (What the phone keeps) already described this: unchanged.

