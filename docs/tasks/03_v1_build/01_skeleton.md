Status: todo; depends on: none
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
Not started.

## Open questions
-

## Outcome
(filled when done)
