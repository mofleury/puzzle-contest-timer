Status: done; depends on: 01_first_functional_version/11_test_and_rehearsal_plan, 01_first_functional_version/13_tunnel_and_offline_prototype, 01_first_functional_version/14_judge_page_flow_prototype; one design document replaces the inception document, then a walking skeleton and vertical slices in a 03_v1_build parent, ending with the Solo check and the Rehearsal
Labels: wayfinder:grilling

# 12: Build task breakdown

## Question

How is the settled spec (every resolved ticket of this map) split into build tasks in `docs/tasks/`, ready for an agent
to pick up? Which tasks, in what dependency order, each with its **Done when** carrying the automated tests that
[Test and rehearsal plan](11_test_and_rehearsal_plan.md) assigns to it, ending with the HITL **Solo check** and
**Rehearsal** tasks. Where the decisions move to (a `DESIGN.md`) so the map can be deleted once handed off.

## Outcome
Decided with the user on 2026-12-20. The spec and the tickets themselves are written next, with `/to-spec` and
`/to-tickets`, from this outcome and the map's resolved tickets.

Where the decisions go:
- One design document, `docs/design.md`, replaces `docs/inception.md`. It states the current design organized by area
  (contest model, timing, event log and flags, judge page and offline, listeners and access, tunnel, front-end stack,
  tests), with no history. This also covers [Replace the inception document](../02_replace_inception_document.md).
  Build tasks link to its sections rather than restate them, so the map can be deleted once handed off.

Where the build tasks go:
- One parent task, `docs/tasks/03_v1_build/`, with one subtask per build task. Agent tasks are labelled
  `ready-for-agent`; the **Solo check** and the **Rehearsal** are labelled `ready-for-human`.

Slicing: a thin walking skeleton first, then vertical slices on a running app, so several can run in parallel after
the first. Each task's automated tests from [Test and rehearsal plan](11_test_and_rehearsal_plan.md) are its **Done
when**. In dependency order (→ depends on):
1. **Skeleton**: Go module, `go:embed` and `-dev`, EN/FR translation files, the event log on disk (synced before an
   acknowledgement), the three listeners and their routers (localhost, local network, the tunnel router behind the
   tunnel interface with a fake), a placeholder admin page. Done when: HTTP tests show admin routes answer 404 on both
   phone-facing routers.
2. **Contest setup** → 1: contest, rounds and teams on the admin page, round start and start correction, badge
   printing.
3. **Rebuild and ranking** → 1: event log → state → ranking for clean finishes and counts, independent of arrival
   order. Done when: rebuild tests, the shuffled-order test included.
4. **Flags and organizer decisions** → 3: the six flags with their provisional rules, every decision event, "latest
   wins". Done when: rebuild tests.
5. **Judge sign-in and batch API** → 2, 3: judge PIN, tokens, New PIN, sign-out, the batch endpoint, contest data.
   Done when: HTTP tests and the simulated-judges test.
6. **Judge page, online** → 5: tap, waiting list, keypad, Fix and Cancel, count, own list, flags worded from codes, in
   French and English; lifts the `Judge` reducer of the judge page flow prototype. Done when: chromedp cases 1, 2, 6,
   7, 8.
7. **Judge page, offline** → 6: service worker trusting only responses with the app's header, resend triggers, "N not
   sent", the clock check and the issues footer. Done when: chromedp cases 3, 4, 5 and the fake ngrok proxy.
8. **Big screen** → 1, 3: ranking fragments, the clock ticking in the browser, open on the local network, screen key
   and 10 s refresh on the tunnel. Done when: chromedp case 9 and the screen-key HTTP tests.
9. **Organizer page** → 4, 5: flag list with its actions, recent activity, judges panel, item, team and full log
   views, CSV export warning about open flags. If too big for one session, the log views split into their own task.
10. **Tunnel and setup** → 1, 5: `ngrok-go` behind the tunnel interface, the setup page with its own timeout,
    `config.json`, a tunnel state that follows the endpoint, judge QR codes (judge PIN in the fragment) for the tunnel
    and the local network. Done when: fake-tunnel tests.
11. **Solo check** (HITL) → 1-10.
12. **Rehearsal** (HITL) → 11; outputs the judge card and the training script.

Also decided:
- **Teams**: a CSV import (number, names, round; numbers assigned when the column is empty) next to a hand-entry form,
  in task 2. A team registered on the day is the `team_added` event.
- **Go package seams**, named in the design document: `eventlog` (the only code touching files), `contest` (pure
  rebuild: events → state, ranking, flags), `server` (one router per listener), `tunnel` (the interface, ngrok and a
  fake), `web` (templates and the judge page's JavaScript). Each task decides its packages' inner structure.
- **Prototype UX leftovers dropped**: the "left for later" items of [Judge page flow
  prototype](14_judge_page_flow_prototype.md) are not carried into the build; a fresh UX review comes later.
- **Prototypes**: build tasks cite the prototype branches by commit (`prototype/judge-page-flow` for the `Judge`
  reducer and the judge card draft, `prototype/tunnel-and-offline` for the service worker's header check). The
  untracked `prototypes/` folder is deleted once the map is handed off.
