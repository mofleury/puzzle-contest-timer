Status: done; depends on: 03_v1_build/02_contest_setup, 03_v1_build/03_rebuild_and_ranking; big screen with live ranking fragments and a browser clock, open locally, keyed on the tunnel; chromedp helper and shared refresh script
Labels: ready-for-agent

# 08: Big screen

**Goal:** the big screen shows every running round's clock and live provisional ranking, on the laptop, on the local network, and through the tunnel with the screen key.

## Done when
- chromedp: the big-screen ranking fragment refreshes (2 s) and shows a new finish without a page reload; the clock
  ticks in the browser from the round's start and the laptop's time and does not jump when the fragment reloads.
- HTTP tests: the big screen is open on the local network router; on the tunnel router it refuses a missing or wrong
  screen key and serves with the right one, with a 10 s refresh; the screen key is random per contest and separate
  from the judge PIN.
- No flag markers; the judges' QR code never appears on it.
- The admin page shows "Big screen on another device": the local address and the keyed tunnel link, as text and QR
  codes (SVG made on the server).

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Listeners and access](../../design.md#listeners-and-access) (big screen), [Front-end stack](../../design.md#front-end-stack) (live
views, the shared refresh script).

The shared fragment-refresh script is written here or in Organizer page, whichever lands first; the other reuses it.

## State
Built, uncommitted. `go vet ./...` and `CHROME_PATH=~/.local/chrome/chrome go test -count=1 ./...` pass. Waiting for
review.

## Open questions
-

## Outcome
Built. Decisions taken are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) (lines marked 08).

- **Routes** (in `addShared`, so on every router): `GET /screen/` (page) and `GET /screen/ranking` (the fragment the
  page swaps in). Each router passes its `screenAccess` when it builds its `handlers`: localhost and local network are
  open with a 2 s refresh; the tunnel needs `?key=<screen key>` on both routes (missing, wrong or no key yet: 403 with
  `screen.denied`) and refreshes every 10 s. Code: `src/server/screen.go`.
- **Screen key**: event kind `screen_key_created` (`src/contest/screen_key.go`, `State.ScreenKey`), recorded with
  `contest_created` by `POST /contest`. Separate from the judge PIN (task 05).
- **Content**: started rounds only, one per row: name (cut with "…"), clock, and the rows of `contest.Ranking` with a
  rank (rank, number, names cut with "…", time H:MM:SS or "{pieces} pieces"). No flag markers, no QR code. Once the
  limit is passed the clock reads "Time limit reached (1:30:00)". Styles: `body.screen` and `.screen-*` in `style.css`.
- **Clock** (`src/web/static/screen.js`): the fragment root carries `data-laptop-now-ms`, each `.clock` its
  `data-start-ms`, `data-limit-ms` and `data-limit-text`; the script ticks every 250 ms from the browser-to-laptop
  offset and rereads it on each `refreshed` event.
- **Admin page**: "Open the big screen" link in the nav (`/screen/`), and a folded "Big screen on another device"
  section: `http://<IPv4>:<port>/screen/` per local address and, when `Deps.TunnelURL()` is not empty, the keyed
  tunnel link, each as text and an inline SVG QR code (`src/server/screen_links.go`, `qrSVG`, library `rsc.io/qr`).
- **Web**: `Web.RenderPart(out, lang, page, part, data)` renders one template of a page without the layout (for
  fragments); `layout.html` has two optional blocks a page may define: `scripts` (in `<head>`) and `body_class`.
  Handlers: `h.renderStatus(w, status, …)` and `h.renderPart(w, lang, page, part, data)`.
- **`server.Deps.TunnelURL func() string`**: the hook for task 11 (never nil; `""` while no tunnel is known).

For later tasks:

- **Shared refresh script** `src/web/static/refresh.js` (organizer page reuses it): load it with
  `<script type="module" src="/static/refresh.js"></script>` (define the `scripts` block). Every element with
  `data-refresh-url="/path/fragment"` and `data-refresh-seconds="N"` gets the fragment fetched every N s and swapped
  into its `innerHTML`, then fires a `refreshed` event on the element (listen to it to re-run page code). A failed fetch
  or non-2xx answer keeps the old content. Serve the fragment with `h.renderPart(w, lang, "page", "part", data)`, and
  render it inside the page with `{{template "part" .X}}`.
- **Browser test helper** `src/internal/apptest`: `NewDeps(t)` (empty contest in `t.TempDir()`, embedded web, `testlog`
  logger, no tunnel; `server_test`'s `newDeps` now calls it), `Record(t, deps, payloads...)`,
  `Serve(t, router, deps) baseURL` (any router on a random `127.0.0.1` port, stopped at test end) and
  `Browser(t, timeout) ctx` (headless Chrome tab; Chrome from `CHROME_PATH`, else chromedp's lookup; fails the test
  with a clear message if Chrome cannot start). Example: `src/server/screen_browser_test.go`. Run with
  `CHROME_PATH=/home/mofle/.local/chrome/chrome go test ./...`. To drive the tunnel router in a browser, serve it with
  `apptest.Serve(t, server.NewTunnelRouter(deps), deps)` (the tunnel router does not care which listener it is on).
