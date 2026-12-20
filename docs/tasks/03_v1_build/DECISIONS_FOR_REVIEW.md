# Decisions for review

Decisions taken while the user was away during the v1 build, for the user to review. Each line: the date, the task,
the decision, why. Once reviewed, a kept decision moves to `docs/design.md` (if it is design) or stays in its task's
Outcome, and its line is deleted here.

- 2026-12-20, setup: Go 1.27.5 installed user-locally in `~/.local/go` (no sudo, `PATH` not changed); commands call
  `~/.local/go/bin/go`. Why: Go was not installed in WSL. Add it to your `PATH` if you want it in your shell.
- 2026-12-20, setup: each build task is committed on `master` once reviewed and its tests pass, one commit per task, so
  each can be reviewed or reverted alone. Why: you are away and the next tasks build on the previous ones.
- 2026-12-20, 05: Judge sign-in and batch API depends on Flags and organizer decisions (not only Rebuild and ranking),
  since the batch reply carries flags. The Skeleton defines the setup event kinds so Contest setup and Rebuild and
  ranking can run in parallel.
- 2026-12-20, 01: Go module path `github.com/mofleury/puzzle-contest-timer`, from the git remote.
- 2026-12-20, setup: headless Chrome for the chromedp tests: Chrome for Testing's `chrome-headless-shell` 159 in
  `~/.local/chrome`, with the three missing system libraries (libnspr4, libnss3, libasound2) extracted there from
  their .deb packages (no root). Launcher: `~/.local/chrome/chrome`. Chromedp tests find Chrome through the
  `CHROME_PATH` environment variable, else chromedp's default lookup, and fail with a clear message when none is
  found (never skip silently, so missing browser coverage shows). Why: no Chrome in WSL, no sudo.
- 2026-12-20, 01: the localhost and local network routers share one socket on `:8080`; `server.LocalPort` picks the
  router by the address the connection came in on (loopback: localhost router). Why: binding `127.0.0.1:8080` and
  `0.0.0.0:8080` together fails on Linux, and binding each network address misses a Wi-Fi joined after the start.
- 2026-12-20, 01: event log format: `data/events.jsonl`, one line `{"at": laptop time, "kind": "team_added", "data":
  {...}}` per event. The rebuild sorts by `at`; events with the same `at` keep their log order. Why: simple, readable,
  and the order follows the laptop time as the design asks.
- 2026-12-20, 01: on open, a last line without its newline (a write cut short by a crash, never acknowledged) is
  dropped and cut from the file. Why: restarting must always be safe.
- 2026-12-20, 01: a sixth, test-only package `internal/testlog` gives tests a logger that fails the test on an error
  record. Why: "a test that logs an error fails" across every package's tests.
- 2026-12-20, 01: page language: `?lang=` (kept in a cookie), else the cookie, else the browser's Accept-Language,
  else the page's default (English for laptop pages). Why: the simplest way to offer both languages on every page.
- 2026-12-20, 01: a round is identified by a `round_id` string chosen by whoever records `round_added`; a team's number
  is an int; the round start is the `round_started` event's laptop time, and a second Start is ignored. Why: the
  docs do not say; a repeated press must not move the clock.
- 2026-12-20, 03: a finish or count is matched to a team by its number alone; with several live finishes for one number the earliest counts, with several counts the latest by counted_at (ties: greater ID). Why: clean input is assumed; flags come in task 04.
- 2026-12-20, 03: elapsed of a round not started is 0 and a finish before the start counts as 0. Why: simplest total function; the UI will not rank an unstarted round.
- 2026-12-20, 03: ties inside a rank group are listed by team number. Why: deterministic order.
- 2026-12-20, 02: a start correction replaces `Round.StartedAt` and sets `StartCorrected`/`StartNote`; the original start stays only in the log. Why: the state needs one start; views that show the original can read the events later.
- 2026-12-20, 02: the correction note is optional, and a correction needs a started round. Why: a mandatory note would block the organizer in a hurry.
- 2026-12-20, 02: round names must be unique (case-insensitive); the contest can be created once; numbers must be whole numbers above 0. Why: the CSV matches rounds by name and the number tells the round.
- 2026-12-20, 02: the CSV file is uploaded as multipart (field `csv`), a UTF-8 BOM is accepted, header names are case-insensitive and columns may be in any order, blank lines are skipped, names are required. Why: Excel writes a BOM; simplest robust reading.
- 2026-12-20, 02: no edit or removal of teams or rounds. Why: not decided; the task says to leave it out.
- 2026-12-20, 04: each item keeps one slot per kind of decision (discard/restore, number, time, accept); a decision replaces the slot unless its laptop time is earlier, so equal laptop times fall back to log order. Why: latest by laptop time without trusting the log position; exact ties are not expected.
- 2026-12-20, 04: one decision map by item ID for finishes and counts, so `item_accepted` needs no item kind and a `finish_discarded` given a count ID would act on the count. Why: finish and count IDs are random and distinct; the organizer page sends the right kind.
- 2026-12-20, 04: `finish_added` (finish_id, number, time, note) and `count_added` (id, number, pieces, mode, note) have no judge field; the state records their judge as `organizer`; an added count is counted at the event's laptop time. Why: the organizer is not a sign-in; a count typed in after the limit must not look early.
- 2026-12-20, 04: an organizer's own count wins over the judges' counts for its team whatever their phone times (the latest organizer count by laptop time if several), and the judges' counts are then not flagged `counted`. Organizer items are otherwise flagged like any item. Why: "add the organizer's own count" resolves `counted`.
- 2026-12-20, 04: a flag sits on the item that is ignored: `dup` on every finish after the team's earliest, `counted` on every count except the one that counts; the earliest finish can only be `late`, and `early` is checked only on the count that counts. One flag per item. Why: the open-flag count is the number of decisions waiting; discarding the flagged item resolves it.
- 2026-12-20, 04: a count next to an accepted late finish is not flagged; it is silently ignored (orchestrator's call). Why: the design says accepting a late finish ignores any count for the team; the organizer already decided.
- 2026-12-20, 04: `late` means the elapsed time, to the whole second, is over the time limit (a finish shown exactly at the limit is on time); `early` means the count's phone time is before the start plus the limit. In a round not started no finish is late and every count is early. Why: matches the times shown; a count before the start cannot be after the limit.
- 2026-12-20, 04: `item_accepted` acts only on a late finish or an early count; on any other flag it changes nothing. A number correction to 0 means none (numbers are positive). Why: the flag table offers Accept only for those two.
- 2026-12-20, 04: an unknown number's flag has no round (`RoundID` empty); `RoundFlags(state, "")` lists them for the organizer page. Why: a number unknown to the contest tells no round.
- 2026-12-20, 08: the screen key is created with the contest (`screen_key_created` recorded with `contest_created` in one `RecordAll`): 16 random bytes in lowercase base32 (26 characters); if two were ever logged the first stays. Why: one contest per data folder, and nothing is shown before a contest exists; no extra step at app start.
- 2026-12-20, 08: the big screen shows only started rounds, one per row, and in each only teams with a time or a count ("No finish yet." otherwise); teams with neither are left out. Why: a long tail of empty rows hides the ranking on a screen read from afar.
- 2026-12-20, 08: the big screen's language is chosen like other laptop pages (`?lang=`, cookie, browser, else English); the fragment URL carries the page's `lang`. Why: no reason found to differ; the organizer opens it with `?lang=fr`.
- 2026-12-20, 08: the big screen clock keeps its browser-to-laptop offset unless a new fragment shows it moved by more than 1 s. Why: the fetch delay varies by a few ms per refresh; adopting every new offset could make a clock step back one second.
- 2026-12-20, 08: `server.Deps.TunnelURL func() string` gives the tunnel's public address ("" while unknown; `main` passes a function returning ""); the admin page shows the keyed tunnel link only when it is not empty. Why: the tunnel config comes in task 11; this is its hook.
- 2026-12-20, 08: the local network addresses on the admin page are every non-loopback, non-link-local IPv4 of the laptop at page load, with the port the admin page came in on. Why: simplest; a Wi-Fi joined later shows on reload.
- 2026-12-20, 08: dependencies `rsc.io/qr` (QR matrix; the SVG is written by `server/screen_links.go`) and `github.com/chromedp/chromedp` v0.24 (tests only; its API is generic: `chromedp.Do(ctx, steps...)`, `chromedp.Run(ctx, chromedp.Evaluate[T](...))`). Why: smallest QR library giving the module matrix; chromedp as planned.
- 2026-12-20, 05: the judge PIN is a `judge_pin_set` event recorded with `contest_created` (like 08's screen key); a contest without one refuses every sign-in until **New PIN**. Why: one moment to make it, consistent with the screen key.
- 2026-12-20, 05: a resent item is compared with the logged one without its judge: same body under another sign-in ID is acknowledged. Why: a judge signed out and in again resends their queued items under a new sign-in ID; random IDs do not collide between judges.
- 2026-12-20, 05: a signed-out token gets HTTP 200 with `signed_out` for every item from the batch, but 401 `signed_out` from the contest data endpoint. Why: the batch keeps items queued as the design says; the data endpoint has no items to answer for.
- 2026-12-20, 05: API times are RFC 3339 strings (the laptop replies in UTC with milliseconds), durations whole seconds in `..._seconds` fields. Why: readable in the log and the phone's `toISOString()` gives that format.
- 2026-12-20, 05: `data_version` is a short SHA-256 of the contest data as sent (rounds with starts, teams). Why: changes exactly when the data the phone shows changes, with no counter to keep.
- 2026-12-20, 05: API paths `/api/judge/sign-in`, `/api/judge/contest`, `/api/judge/batch`; token as `Authorization: Bearer`; app header `X-Puzzle-Timer: 1` on every response of every router. Why: simplest; the paths stay outside the judge page's files.
- 2026-12-20, 05: the exactly-once check and the write happen under the store lock through a new `Store.RecordFrom(decide)`. Why: two concurrent requests with the same item must not both log it.
- 2026-12-20, 09: the organizer UI is two localhost pages: Live (`/`: round start and start correction, flags, ranking, recent activity, judges, add by hand) and Setup (`/setup`: contest, rounds, teams, CSV import, badges link, big-screen links, judge PIN). Setup forms redirect to `/setup`, live actions to `/`. Why: the setup forms crowded the live view.
- 2026-12-20, 09: live parts refresh every 2 s, and `refresh.js` skips a refresh while the part has an open `<details>` or a focused field; each flag's action form is in a `<details>`. Why: simplest robust way to never replace what the organizer is typing; the cost is that a part is frozen while one of its flags is open.
- 2026-12-20, 09: one form per flag with a note field and one button per action (`formaction`), actions are `POST /items/{id}/{discard|restore|accept|correct-number|correct-time}`; the action kind (finish or count) is found from the ID. Why: one optional note per decision without a form per button.
- 2026-12-20, 09: a time correction or an added finish is typed as HH:MM:SS: on the date of the finish for a correction, on today's date for an added finish. Why: same rule as the start correction.
- 2026-12-20, 09: recent activity comes from the logged events through a new `Store.Events()` (a copy, log order), because the state keeps no arrival time. The late marker compares arrival with the phone's tap time (counts: counted time); items the organizer adds are never marked. Why: the state has no laptop time per item; a helper was the smallest addition.
- 2026-12-20, 09: judges panel: items = the judge's finishes, cancels and counts; last message and the clock gap (of the latest finish received, signed, red beyond +-1 s) from the events. Signed-out judges are not listed.
- 2026-12-20, 09: CSV export `GET /export/<round_id>.csv`: columns rank, number, names, time (H:MM:SS), pieces placed, flagged; time and pieces are two columns, not one; every team of the round is a row (unranked teams with an empty rank); flagged = the team has an open flag; headers and "yes" in the page language; UTF-8 BOM, `;`, CRLF. Why: separate columns sort in Excel; the French locale reads `;`.
- 2026-12-20, 09: the history links (item, team) point to `/history/item/<id>` and `/history/team/<number>` and have no route yet; they answer 404 until task 10. Why: the task says to leave the views to task 10.
- 2026-12-20, 10: the three log views are plain page loads on the localhost router (`/history/item/{id}`, `/history/team/{number}`, `/log`), with a "Log" link in the Live page's nav. Why: nothing to refresh while reading; the nav link is the only way in to the full log.
- 2026-12-20, 10: the item history marks a decision "current" per kind (discard/restore, number, time, accepted) by laptop time, log order on ties, through new `contest.ItemHistory`; after a judge's cancel every decision shows "no effect". Why: same latest-wins and cancel-wins rules as the rebuild, with no change to event shapes.
- 2026-12-20, 10: the team history lists a finish whose original number or current corrected number is the team's, and a count by its number; an item moved to another team stays in the original number's history. Number 81 with no team still has a history page if an item carries it.
- 2026-12-20, 10: before → after of a correction follows the item's events in time order (a superseded correction still shows what it changed from and to). Why: that is what happened; "current" says which one counts.
- 2026-12-20, 10: full-log filters: number matches an item event's current or original number; judge is a sign-in ID or "organizer" (decisions, hand-added items, start corrections); round is the event's round or the round of its number's team. The judge PIN and the big-screen key are not shown in the summary (the raw JSON shows the line as logged).
- 2026-12-20, 11: the tunnel setup page is at `/tunnel-setup` (localhost only). Why: task 09 may name its contest forms page "Setup"; no clash.
- 2026-12-20, 11: the tunnel interface gains `URL()` and `Close()`; a new `tunnel.Runner` keeps one tunnel open at a time and serves the tunnel router through it; `server.Deps.Tunnel` carries the runner, the config file, the tunnel factory and the Save and test timeout. Why: Save and test must replace the open tunnel and free the fixed address first.
- 2026-12-20, 11: an agent disconnect carrying an ngrok error code (a wrong authtoken, ERR_NGROK_4018) sets the tunnel off with the message; any other disconnect sets reconnecting. The agent keeps retrying either way, and a later connect sets up again. Why: a refusal by ngrok will not heal by retrying, a network cut will.
- 2026-12-20, 11: the tunnel state on the Live page is as of the page load, with no live refresh. Why: simplest; the organizer reloads; a refreshed part can come later.
- 2026-12-20, 11: the authtoken field is empty on the page (only "saved" or "not saved" shows); leaving it empty on Save and test keeps the saved one. The address is accepted with or without `https://`, refused with `http://` or a path. Why: never echo the authtoken; pasting the bare domain from ngrok's page must work.
- 2026-12-20, 11: Save and test waits 15 s at most; the setup page shows the result on the POST's answer (no redirect). Why: the result is transient and carries the agent's message.
- 2026-12-20, 11: `main` logs a broken `config.json` and runs without the tunnel on port 8080; the setup page overwrites it on Save and test. Why: the app must always start.
- 2026-12-20, 06: the judge page embeds the `judge.*` texts of both languages (from `en.json`/`fr.json`) and switches in the browser; French by default whatever the browser's language, the choice kept in IndexedDB. Why: switching works offline and the service worker caches one page, not one per language.
- 2026-12-20, 06: the judge page has its own stylesheet, `/judge/judge.css`, and does not use `layout.html` or `/static/style.css`. Why: everything under `/judge/` so the service worker's scope covers it; the laptop pages' global styles (max width, padding) do not suit a full-screen phone page.
- 2026-12-20, 06: a signed-in page load GETs the contest data once (then sends the outbox if anything is unsent). Why: fresh names after a reload; one request per load is not polling.
- 2026-12-20, 06: the page reads only replies carrying `X-Puzzle-Timer: 1`; anything else counts as the laptop unreachable. Why: never take a tunnel's error page for an answer.
- 2026-12-20, 06: items answered `error` or `invalid` are not resent (they would get the same answer) and show "erreur, signalez-le à l'organisateur"; `signed_out` items count as not sent and are resent. A 401 from the batch shows the sign-in prompt too.
- 2026-12-20, 06: the signed-out prompt ("Déconnecté : tout est gardé ici · Se reconnecter") is a line of the issues footer; signing in again asks name and PIN (the PIN is never kept), and recording goes on meanwhile. Why: recording must never be blocked; the footer is where issues go.
- 2026-12-20, 06: a fix's cancel carries a phone-only `forFix` mark so Ma liste says "corrigé" rather than "supprimé"; it is not sent. Why: the judge sees why the old finish is struck through.
- 2026-12-20, 06: IndexedDB keeps one `kv` store; each action rewrites the whole judge state (waiting taps, outbox, clock gap) in one strict-durability transaction. Why: atomic and simple at a few hundred items.
- 2026-12-20, 06: a re-render waits until the finger is lifted. Why: replacing the buttons between press and release would swallow a tap (a reply can arrive at any moment).
