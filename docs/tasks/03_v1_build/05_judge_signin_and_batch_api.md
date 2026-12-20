Status: done; depends on: 03_v1_build/02_contest_setup, 03_v1_build/04_flags_and_decisions; judge PIN, sign-in, sign-out, batch endpoint logging each item exactly once, contest data, app header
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
Built, uncommitted. `go vet ./...` and `go test -count=1 ./...` pass. Waiting for review.

## Open questions
-

## Outcome
Built in `src/contest/judges.go` (sign-in events, `State.Messages`), `src/contest/store.go` (`Store.RecordFrom`),
`src/server/judgeapi.go` (the API), `src/server/judges.go` (admin section), `src/server/server.go` (routes, app header); tests in
`src/contest/judges_test.go`, `src/server/judgeapi_test.go`, `src/server/judges_sim_test.go` (simulated judges). Decisions taken are
in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md).

Model:
- Events: `judge_pin_set` {pin} (latest by laptop time wins; recorded with `contest_created` in one `RecordAll`, and by
  **New PIN**), `judge_signed_in` {judge_id, name, token_hash} (hex SHA-256 of the token; the raw token is never logged;
  the sign-in time is the event's `at`), `judge_signed_out` {judge_id}.
- State: `JudgePin`, `Judges map[judge_id]Judge{ID, Name, TokenHash, SignedInAt, SignedOut}`, `Messages
  map[item id]Payload` (every `finish_recorded`, `finish_cancelled`, `count_recorded` by its own ID, the first by
  laptop time). `contest.JudgeByTokenHash`, `contest.SignedInJudges` (by sign-in time).
- `Store.RecordFrom(decide func(State) []Payload) (State, error)`: picks the payloads from the current state and logs
  them with one write and sync, under the store lock (no change in between); returns the state after. This is what
  makes "check the ID, then log" exactly once under concurrent requests.

Admin page (localhost only): a Judges section under the contest name: the PIN, **New PIN** (`POST /judges/pin`), the
signed-in judges (name, sign-in time HH:MM:SS) with **Sign out** each (`POST /judges/{id}/sign-out`, error code
`judge_unknown` if not signed in). `adminView.Judges` is a `judgesView{Pin, SignedIn []judgeRow{ID, Name, SignedInAt}}`.

App header: every response of every router carries `X-Puzzle-Timer: 1` (`server.AppHeader`), set by `withAppHeader`
around each router's mux. The service worker trusts only responses carrying it.

### API contract (task 06)
Served identically by the localhost, local network and tunnel routers. All bodies are JSON (`Content-Type:
application/json`); API replies carry `Cache-Control: no-store`. **Times**: RFC 3339 strings. The laptop sends them in
UTC with milliseconds, e.g. `"2026-12-20T09:31:12.345Z"`; the phone may send any RFC 3339 time (send
`Date.toISOString()`). Durations are whole seconds in fields named `..._seconds`; the clock gap is `clock_gap_ms`.
Every reply, errors included, has `laptop_time`.

Error replies: `{"error": "<code>", "laptop_time": "..."}`, codes below.

**Sign-in** `POST /api/judge/sign-in`, open (no token).
- Request: `{"name": "Léa", "pin": "123456"}`. The name is trimmed.
- 200: `{"token": "<opaque string>", "judge_id": "<opaque string>", "name": "Léa", "laptop_time": "..."}`. Keep the
  token; it never expires and survives a laptop restart.
- 403 `name_missing` (empty name) or `wrong_pin` (wrong PIN, or no PIN yet): answered after 1 s; failed attempts are
  served one at a time, so several at once take longer. No lockout. A right sign-in is not delayed.
- 400 `bad_request`: the body is not JSON.

**Token**: header `Authorization: Bearer <token>` on the two endpoints below. 401 with `missing_token` (no header),
`unknown_token` (not a sign-in of this contest) or, for the contest data only, `signed_out`.

**Contest data** `GET /api/judge/contest`, token required.
- 200: `{"data": <data>, "data_version": "<opaque string>", "laptop_time": "..."}` where `<data>` is
  `{"rounds": [{"id": "r1", "name": "Solo", "piece_total": 500, "time_limit_seconds": 5400, "start": "..." | null}],
  "teams": [{"number": 12, "names": "Anna, Paul", "round_id": "r1"}]}`. Rounds in creation order, teams by number;
  both arrays are always present (maybe empty). `start` is the round's current start (the corrected one if corrected),
  null while not started.
- `data_version` changes whenever anything in `data` changes.

**Batch** `POST /api/judge/batch`, token required.
- Request: `{"items": [...], "data_version": "<last version the phone has, or \"\">"}`. Items, in outbox order:
  - finish: `{"id": "...", "kind": "finish", "number": 12, "tap_time": "...", "adjusted_time": "..." (omit or "" if
    not adjusted), "clock_gap_ms": -120}`; the finish ID is the item `id`.
  - cancel: `{"id": "...", "kind": "cancel", "finish_id": "..."}`.
  - count: `{"id": "...", "kind": "count", "number": 12, "pieces": 340, "mode": "placed" | "remaining", "counted_at":
    "..."}`.
  - The judge is the token's sign-in, never a field of the item.
- 200: `{"results": {"<item id>": {"status": "...", "flag": {...}}}, "laptop_time": "...", "data_version": "...",
  "data": <data>}`. `data` (same shape as above) is present only when `data_version` differs from the request's.
- Statuses: `sent` (logged, or already logged with the same body: resending is always safe); `flagged` (same, with
  `flag`); `error` (the ID is already logged with a different body: a bug; also for a repeated ID with a different
  body within one request); `invalid` (malformed: unknown kind, number not a whole number above 0, a missing or
  unparsable time, empty finish_id, pieces missing or below 0, mode not placed/remaining, empty id; not logged; an item
  without an `id` is reported under the key `""`); `signed_out` (the sign-in was signed out by the organizer: every
  item gets it, nothing is logged, keep them queued; the reply then has no `data`/`data_version`). A cancel is always
  `sent`. Every item of a request gets a result; results are sent only once the new items are synced to disk; on a
  storage failure the reply is 500 `server_error` with no results.
- `flag` (the item's open flag at reply time; a later reply may show it resolved or changed):
  `{"code": "dup" | "unknown" | "late" | "counted" | "hasFinish" | "early", "item": "finish" | "count", "round_id":
  "r1" ("" for unknown), "number": 12, "time": "..." (the item's finish time or count time), "elapsed_seconds": 5460
  (a finish's elapsed time), "time_limit_seconds": 5400, "limit_end": "..." | null (start + limit; null while the
  round is not started), "other": null | {"item": "finish" | "count", "item_id": "...", "judge_name": "Paul" ("" for
  the organizer), "by_organizer": false, "mine": true (the other item is this sign-in's own), "time": "...",
  "elapsed_seconds": 1800, "pieces": 340, "mode": "placed"}}`. `other` is the item that counts instead: the earlier
  finish for `dup`, the counting finish for `hasFinish`, the counting count for `counted`.
- 401 `missing_token` / `unknown_token`; 400 `bad_request` (body not JSON).

Simulated judges: 8 goroutine judges over a real listener, fixed seeds (PCG 2026, n), 30 actions each (finishes,
corrections as cancel + new finish, deletions, counts, unknown numbers), skipped sends, ~30 % lost replies, resends of
acknowledged items, concurrent duplicate requests, a restart on the same data folder after 100 requests while the
others keep sending; then each judge flushes. Checks: every item ID in the log exactly once, no extra, and ranking of
both rounds and all flags equal a reference rebuild from the judges' own items. A mutation that skips the ID check
fails it with 119 duplicates.
