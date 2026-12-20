Status: done; depends on: none; Go module, event log, contest store, three routers, tunnel interface with a fake, embedded web files and EN/FR translations
Labels: ready-for-agent

# 01: Skeleton

**Goal:** the app starts and serves a placeholder admin page on localhost, logs events to disk and reads them back on restart, and runs the three listeners with their own routers.

## Done when
- `go build` produces one executable; `go test ./...` passes with no Chrome needed for this task's tests.
- Started, it serves a placeholder admin page on `127.0.0.1`, in English and French through translation keys.
- An event logged through the single data-change entry point is on disk (written and synced) before the call
  returns, and is in the rebuilt state after a restart on the same data folder (a test restarts on a temporary
  folder).
- The setup event kinds (contest created, round added, team added, round started) are in the `contest` rebuild, so
  later tasks can build a contest in tests without the admin forms.
- HTTP tests: admin routes answer 404 on the local network router and on the tunnel router.
- The tunnel router is served through the tunnel interface; a fake tunnel serves it on a localhost listener in tests.
- A `-dev` flag serves templates and static files from disk; otherwise they are embedded.

## Approach
Read `CODING_CONVENTIONS.md` first.

Design: [Event log and flags](../../design.md#event-log-and-flags) (events, on disk), [Listeners and access](../../design.md#listeners-and-access),
[Front-end stack](../../design.md#front-end-stack) (packages, embedding, translations), [Tunnel](../../design.md#tunnel) (the interface only;
ngrok comes in Tunnel and setup).

This task sets the patterns the others follow: the Go module and the five packages (`eventlog`, `contest`, `server`,
`tunnel`, `web`), the event format on disk, the entry point every data change goes through, one router per listener,
the translation files, test helpers writing to a temporary folder. Keep each piece minimal.

Organizer events are ordered by their laptop time, never by file position or file names: pick a format that keeps
that easy. The local port is 8080 for now; `config.json` comes with Tunnel and setup.

## State
Built, uncommitted. `go vet ./...` and `go test ./...` pass; the binary served the admin page on `127.0.0.1:8080` (EN
and FR), answered 404 for `/` on the local network address, and `-dev` served from `./web`. Waiting for review.

## Open questions
-

## Outcome
Built: `src/go.mod` (module `github.com/mofleury/puzzle-contest-timer`, Go 1.27, standard library only), `src/main.go` at the
root (`go build` gives `puzzle-contest-timer`), and the packages below. Decisions taken are in
[DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md).

| Package | What it holds |
| --- | --- |
| `eventlog` | `Open(dir) (*Log, []json.RawMessage, error)`, `(*Log).Append(json.RawMessage)` (writes one line, syncs), `Close`. Knows nothing about event meaning. |
| `contest` | `Event{At, Payload}`, the payload kinds, `Encode`/`Decode`, pure `Rebuild([]Event) State`, and `Store`, the data-change entry point. |
| `server` | `Deps{Store, Web, Log}`, `NewLocalhostRouter`, `NewLocalNetworkRouter`, `NewTunnelRouter`, `LocalPort`, `Serve`, `ServeTunnel`, language choice. |
| `tunnel` | `Tunnel` interface (`Listen(ctx) (net.Listener, error)`, `State() State` with `Up`/`Reconnecting`/`Off` and a reason) and `Fake`. |
| `web` | `templates/` (`layout.html` + one file per page), `static/style.css`, `translations/en.json` and `fr.json`, embedded; `New(files, reload)`, `Render`, `Translate`, `Static`. |
| `src/internal/testlog` | `New(t)`: a `*slog.Logger` that writes to the test output and fails the test on an error record. |

Patterns later tasks follow:

- **Event format on disk**: `data/events.jsonl` next to the executable, one line per event:
  `{"at":"2026-12-20T09:00:00.123Z","kind":"team_added","data":{"number":1,"names":"Anna","round_id":"r1"}}`. `at` is
  the laptop time stamped by the store; JSON keys are snake_case; durations carry their unit (`time_limit_seconds`).
- **Data-change entry point**: `store.Record(payload) (Event, error)` stamps `time.Now()`, appends through
  `eventlog` (synced), then rebuilds the state; it returns only once both are done, so a handler can acknowledge
  after it. `store.State()` returns a snapshot that must never be modified. Nothing else changes data. Open at start
  with `contest.Open(log, lines, time.Now)`.
- **Adding an event kind** (in `src/contest/events.go`): a struct with JSON tags, `Kind() string` returning the snake_case
  name, and `apply(state *State, at time.Time)`; add it to `payloadKinds`; add a case to
  `TestEveryEventKindSurvivesTheLog` through the test's events. `apply` never refuses: anything odd becomes state the
  flags read. Setup kinds so far: `contest_created`, `round_added`, `team_added`, `round_started` (the start is the
  event's `at`; a second one is ignored). The rebuild sorts all events by `at` (stable); judge messages, whose order
  must not matter, will need their own ordering inside the rebuild.
- **Routers**: one `http.ServeMux` per listener, built in its `New…Router(deps)` function with Go 1.22 patterns
  (`"GET /{$}"`). Routes every listener serves go in `addShared`; admin routes are registered only in
  `NewLocalhostRouter`, so the phone routers answer 404 by construction. Handlers are methods on `handlers` (which
  embeds `Deps`); render a page with `h.render(w, pickLang(w, r, "en"), "page", data)`. The judge page will pass
  `"fr"` as its default. The localhost and local network routers share the `:8080` socket through `LocalPort`; the
  tunnel router is served with `ServeTunnel(ctx, tunnel, router, log)`. `main` does not start a tunnel yet: that comes
  with `config.json` in Tunnel and setup.
- **Translations**: every UI string is a key in both `src/web/translations/en.json` and `fr.json` (flat, dotted keys
  like `admin.no_contest`), with named placeholders `{name}`. In templates: `{{t "admin.contest" "name" .Name "date"
  .Date}}`; in Go: `deps.Web.Translate(lang, key, "name", value…)`. An unknown key, an unknown placeholder or a
  missing value is an error (the page answers 500 and logs it, so a test fails). A test keeps both files' keys and
  placeholders in sync. `{{lang}}` gives the page's language.
- **Pages**: a page is `src/web/templates/<page>.html` defining `title` and `content`, rendered inside `layout.html`.
  Static files are under `/static/`. `-dev` reads `./web` from the working directory (run from the repo root) on every
  request.
- **Test helpers**: tests write only to `t.TempDir()`. `src/server/server_test.go` has `newDeps(t)` (store in a temporary
  folder, embedded web, `testlog` logger), `record(t, deps, payloads…)`, `get(t, router, path, headerName, value…)`
  and `assertPage`. `src/contest/contest_test.go` has `setupEvents()`/`setupState()` and `openStore(t, dir, now)` for
  restarts. A pure rebuild test builds `[]contest.Event{{At: …, Payload: contest.TeamAdded{…}}}` and calls
  `contest.Rebuild`. Pass `testlog.New(t)` wherever code takes a logger.
