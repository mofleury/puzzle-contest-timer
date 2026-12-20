Status: done; depends on: none; one header on every organizer page: contest, four views, a three-slot status, language
Labels:

# 01: Shared frame

**Goal:** every organizer page has the same header: the contest, the four views (Rounds, Judges and devices, Log,
Setup), the language, and the status (`DESIGN.md`, In-round views by job).

## Done when
- One header template used by every organizer page, Live and today's Setup, history and log pages included until
  their subtasks replace them.
- The four views are reachable from it; a view not built yet leads to the page that holds its job today.
- Actions (open the big screen, print badges) are not mixed with the view links (L4).
- The header keeps its size: one row at 1024 px, the status a fixed-size area that never reflows (L3), "Set up the
  tunnel" once.
- The status shows the open to-do count, the tunnel off, and a judge's clock gap, each leading to where it is handled.
- `./test.sh` passes, with a chromedp test of the header at 1024 and 1600 px.

## Approach
The frame the other views fit into, so built first. A silent judge is not a status (`DESIGN.md`, Judges and devices is
a dashboard).

## State
Done. The orchestrator settled the open choices (status in three slots, where each link leads, "Set up the tunnel" in
Live's judges section, actions in the pages, short FR/EN switch, page titles kept in the content).

## Open questions
-

## Outcome
Built:
- `src/server/header.go`: `h.header(lang, r, view)` gives a page's `headerView` (contest, the four view links with the
  current one, the language links keeping the query, the status); `GET /header/status` is the status fragment
  (localhost only), refreshed every 2 s by `refresh.js`. `openToDo(state)` is the count the header shows: today the
  open flags.
- `src/web/templates/layout.html`: templates `app_header` (takes `.Header`) and `header_status`. Every organizer page
  (`organizer.html`, `admin.html`, `history.html`, `badges.html`, `tunnel_setup.html`) starts its content with
  `{{template "app_header" .Header}}`, has body class `organizer` and its old title as the first line of `main`.
- The status: three fixed-size slots, always links: "À faire : N" to `/#flags`; "Tunnel : actif / inactif /
  reconnexion en cours" (green, red, amber) to `/tunnel-setup`; "Horloges justes", "Horloge décalée : {name}" to that
  judge's row (`/#judge-<id>`), or "{count} horloges décalées" to `/#judges`.
- Links until the views exist: Rounds `/`, Judges and devices `/#judges` (Live's judges section; the tunnel setup page
  counts as this view), Log `/log` (history pages too), Setup `/setup` (badges too).
- Actions left the header: Live's judges section holds the tunnel line (with "Set up the tunnel", now always shown)
  and "Open the big screen"; Setup holds "Print badges" and "Open the big screen" under the contest's title.
- `/live/open-flags` and the old counter are gone; keys `nav.live`, `live.open_flags*`, `badges.back`,
  `history.back_live` removed; new keys `nav.rounds`, `nav.judges`, `header.*`.
- Tests: `src/server/header_test.go` (every page has the header with its view current and no action; status links),
  `src/server/header_browser_test.go` (one row of 3.5rem, nothing cut or overflowing, the status the same size with
  long texts, at 1024 and 1600 px in FR and EN, and its refresh). At 1024 px in French the header fits with room.
- `docs/design.md` (Organizer views) describes the header.

For later tasks:
- A new view plugs in by giving its page data a `Header headerView` field filled with `h.header(lang, r, viewX)`, using
  body class `organizer` and starting its content with `{{template "app_header" .Header}}`; when it replaces today's
  page, change its URL in `headerViews` (`header.go`) and the status slot targets (`/#flags`, `/#judges`,
  `/#judge-<id>`, `/tunnel-setup`) in `header_status`.
- 02 (rounds view) must make `openToDo` count what its to-do list counts (and decide how a grouped line counts).
- The status is fixed at 23rem; a slot text is cut with "…" and shown in full on hover.
