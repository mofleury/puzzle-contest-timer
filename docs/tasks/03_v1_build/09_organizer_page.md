Status: done; depends on: 03_v1_build/04_flags_and_decisions, 03_v1_build/05_judge_signin_and_batch_api; Live page with flags and their actions, ranking, activity feed, judges panel, add by hand, CSV export; Setup page for contest forms
Labels: ready-for-agent

# 09: Organizer page: flags, activity, judges, export

**Goal:** the organizer sees and resolves flags, adds finishes and counts by hand, follows incoming items and judges live, and exports each round as CSV.

## Done when
- A flag list per round, the number of open flags in the page header; each flag shows the item, the reason, the judge,
  the time and the action buttons of its kind (discard, restore, correct the number or time, accept, add the team, add
  a count); each action logs its decision with an optional note, and the flag clears.
- Forms to add a finish and a count by hand (`finish_added`, `count_added`).
- Recent activity: each finish and count with its time and arrival time, marked "arrived late (+12 min)" beyond 30 s.
- Judges panel: name, sign-in time, last message time, latest clock gap (red beyond 1 s), number of items, sign out.
- Organizer views show the judge tap time next to any adjusted or corrected time.
- Live parts refresh every 2 s through the shared fragment script.
- CSV export per round, never blocked: it warns about open flags and marks flagged rows in a column.
- HTTP tests for each action and the export; a rebuild test for the CSV content.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Organizer views](../../design.md#organizer-views), [Flags](../../design.md#flags).

The item, team and full log views are in Log views; leave the links to them for that task.

## State
Done: tests and `go vet` pass.

## Open questions
-

## Outcome
Built. Decisions taken are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) (lines marked 09).

- **Pages** (localhost router only): Live `GET /` and Setup `GET /setup` (`?number=N` prefills the add-team form). Setup forms
  redirect to `/setup`, live actions to `/` (`redirectTo`, `redirectSetup`, `redirectAfter`); both pages show `?error=` messages.
- **Live fragments** (`GET /live/{open-flags|flags|ranking|activity|judges}`, rendered with `RenderPart` from the `organizer`
  template, every 2 s through `refresh.js`; the script now skips a part with an open `<details>` or a focused field).
- **Actions**: `POST /items/{id}/{discard|restore|accept|correct-number|correct-time}` (form: `note`, `number`, `time`),
  `POST /add/finish` (`number`, `time`, `note`), `POST /add/count` (`number`, `pieces`, `mode`, `note`). User mistakes
  redirect with `error.item_*` / `error.add_*` codes.
- **Export**: `GET /export/<round_id>.csv`.
- **Code**: `src/server/organizer.go` (page, actions), `src/server/organizer_views.go` (views, export), `src/web/templates/organizer.html`;
  `contest.Store.Events()` was added as a helper (arrival times).
- **Where task 10 plugs its links**: the views already link to `/history/item/<id>` (flags, ranking rows, activity rows) and
  `/history/team/<number>` (ranking rows), built by `historyItemURL` and `historyTeamURL` in `src/server/organizer.go`; register
  the routes with the same paths or change those two functions.
- Tests: `src/server/organizer_test.go` (each flag action, add by hand, errors, feed marker, judges gap class, CSV, warning),
  `src/server/organizer_browser_test.go` (a refresh leaves an open flag form alone).
