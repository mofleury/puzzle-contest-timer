Status: done; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame; /log is a tab per round with filters, a detail panel and number links; the history pages redirect to it
Labels:

# 04: Log view

**Goal:** the Journal for investigating: a tab per round, a list with a detail panel (`DESIGN.md`, The log is a list
with a detail panel, a tab per round).

## Done when
- A tab per round plus one for what has no round; each lists its events newest first, the sender in a column of its
  own, rows one line high, filters (number, sender, kind) applied at once (L12, L10).
- Tapping an event shows beside the list the history of its finish or count and its team, columns lined up (L13), with
  Restore where the feed had it.
- A number tapped anywhere (to-do line, ranking, log) opens its round's tab with that team's events marked, and a way
  back.
- The activity feed of Live and the item and team history pages are folded in; one title per page.
- `./test.sh` passes, with chromedp tests of a tab, a filter, and the detail panel.

## Approach
An event's tab is its round, or that of its item's current number (a finish for 42 corrected to 24 is Solo's),
derived when the log is read (`DESIGN.md`, One setup file and one event log).

## State
Done. The orchestrator settled the open choices (server-rendered GET form submitted by `log.js`, `event=` is the
event's position in the log, a generic Back kept by number links, redirects from the old history pages, Restore through
the existing handler).

## Open questions
-

## Outcome
Built:
- `src/server/log.go` (was `history.go`): `GET /log`. The page state is its URL: `round` (round ID or `none` for "No
  round"), `number` (marks a team's events, does not filter), `only` (the number filter field), `sender`, `kind`,
  `event` (position in the log), `back`. An event's tab comes from `factsOf` (its round, else that of its item's
  current number). Rows: laptop time, sender, kind, number, detail, newest first, one line, cut with "..." and the full
  text on hover. The detail panel: the item's history (4 columns, same widths as the list's), Restore when the item is
  discarded, raw JSON folded, the team (result, open flags, its other finishes and counts in tables with the same
  columns). With only `number`, the panel shows the team.
- `src/web/templates/log.html` (was `history.html`), `src/web/static/log.js` (the filters apply at once: selects on
  change, the number field after 400 ms, focus restored after the reload), CSS in `style.css` (the old log rules
  replaced).
- `localPath` (log.go): a Back target or a form's `back` is kept only if it starts with one "/", not "//", has no
  backslash or control character. `POST /items/{id}/restore` (`organizer.go` `decideItem`, one line, and `redirectTo` in
  `admin.go` adding `&` when the target holds a query) goes to the local `back` if any, else `/`.
- `/history/item/{id}` and `/history/team/{n}` answer 302 to the matching `/log` URL; the old pages and templates are
  gone. `historyItemURL` and `historyTeamURL` stay (Live uses them).
- Wording (L14) in the log's keys: "Heure de l'ordinateur", "Comptage" (kinds and titles), "Clé du grand écran créée",
  "PIN des juges défini", no "élément" ("Arrivée ou comptage inconnu"; "Arrivée acceptée" / "Comptage accepté"); one
  title per page ("Log" / "Journal"). Keys removed: `history.title`, `history.team_link`, `history.team_title`,
  `history.team_events`, `history.col_change`, `history.col_note`, `log.col_judge`, `log.col_round`.
- Tests: `src/server/log_test.go` (tabs and order, filters, detail and Restore, number link, Back and its local-path
  check on the page and on Restore, redirects, router scope), `src/server/log_browser_test.go` (a tab, a filter with
  focus kept, the detail panel). `docs/design.md` (Organizer views) describes the log.

For later tasks:
- Rounds view (02): link a number with `h.numberURL(state, number, back)`, i.e.
  `/log?round=<roundID>&number=<n>&back=<local path>` (`round=none` when no team has the number). Use `back=/` (or
  `/#...`) so the log's "Back" returns to the rounds view; the log keeps `back` on every link.
- Live's activity feed, to remove once both are merged: in `organizer.html` the `<section class="live-activity">` and
  `{{define "activity"}}`; in `organizer.go` the `Activity activityView` field, `page.Activity = ...` and
  `case "activity":` (the `/live/activity` part); in `organizer_views.go` `activityView`, `activityRow`, `activityLimit`,
  `newActivityView`, `activityRow()` and the `kindFinish`/`kindCount`/`kindCancel` constants if unused elsewhere; keys
  `live.activity`, `live.no_activity`, `live.arrived*`, `live.cancelled`, `live.discarded`, `live.restore`,
  `live.item_cancel`, `live.time` (check each is unused); CSS `.activity*`; the activity assertions in
  `organizer_test.go` and `organizer_browser_test.go`. Live's links to `/history/item/...` and `/history/team/...`
  (`live.item_history`, `live.team_history`, `HistoryURL`, `TeamURL`) keep working through the redirects; replace them
  with `numberURL`/log links, then remove the redirects, `historyItemURL` and `historyTeamURL`.

Deviations: the number filter's parameter is `only` (the task's `number` marks, as decided), and the sender filter lists
the organizer and every judge of the setup, not only those of the tab.
