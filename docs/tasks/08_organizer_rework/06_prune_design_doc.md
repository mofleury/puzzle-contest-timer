Status: done; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/04_setup_tooling, 08_organizer_rework/05_in_round_redesign; docs/design.md keeps the problem, the strategy and the reasons, 448 lines to about 170, no pointer to the code
Labels:

# 06: Prune the design document

**Goal:** `docs/design.md` holds only what the code cannot say, as briefly as possible, so it does not drift from the
implementation.

## Done when
- `docs/design.md` keeps only:
  - the problem the app solves, for whom, and the conditions it must survive (unreliable venue internet, volunteer
    judges on their own phones, about 200 teams);
  - the strategy and why: phones stamp and keep everything offline and resend safely; the laptop never refuses and
    flags instead; the event log for the running contest and the editable setup apart from it; the tunnel with the
    local network as backup;
  - constraints and rejected options not visible in the code (no install, no running cost, no npm; what is out of
    scope);
  - anything else the organizer confirms is worth keeping.
- What the code already says is gone: screen-by-screen behaviour, field lists, event kinds, flag tables, package
  tables, timings, test lists. No pointer to the code: no file, package or function names, which drift (organizer,
  2026-12-21).
- The decisions in `08_organizer_rework/DESIGN.md` that are still not obvious from the code are folded in, in a line
  each, or dropped.
- Links into `docs/design.md` from open tasks (`tasks.sh refs` does not see them: grep for `design.md`) and from
  `CLAUDE.md` still point at sections that exist. Links from done tasks may break, since those tasks get deleted.
- The organizer has read the result.

## Approach
Done last in the rework, so it prunes the final state. For each section: is this in the code, or would a reader of the
code wonder why? Keep only the second, in as few lines as possible.

## State
Pruned 2026-12-21 (448 lines to 197); `08_organizer_rework/DESIGN.md` folded in and removed. Waits for the
Organizer's answers (2026-12-21): macOS is supported (a helper's laptop is likely a Mac): the doc says Windows or
macOS. Offline support is on in every configuration; losing unsent items when a judge switches route is accepted:
written in Judge page and offline. "Not in v1" removed.
organizer to read the result. To check against the new file:

- Kept, shortened: Problem and conditions (was Goal and users; the users table dropped, the conditions kept);
  Contest model (numbers tell the round, unique names, the hundreds and why, badges one at a time and why, placed
  pieces the organizer's rule); Setup and its edits (why the setup left the log, the lock rules and why, one file and
  one log and why, the data folder copyable and restart safe); Timing (who stamps what, no offset, adjust before
  confirming only); Flags (computed, cleared by facts or decisions); Judge page and offline (outbox, accepted storage
  loss, contest ID, `getRandomValues`, no polling, no Home Screen icon, the service worker's ngrok rules); Listeners
  and access (trust, shared PIN, no lockout, screen key, separate origins); Tunnel (fixed domain, backup route, the
  interface, restart as escape hatch, config, free plan limits, the three-step switch); Front-end stack (no npm, the
  Preact fallback); Tests and rehearsal (no ngrok in tests, the three steps before the contest, the judge card, the
  day); Not in v1; Open with the organizer.
- Added: Strategy, the four principles of the Done when, in a line or two each.
- Folded from `DESIGN.md`, a line each: setup apart from the log and why; no file per round, no files per kind;
  in-round views by job and why; the rounds view as one to-do list, its stillness, the grouped teams with no result,
  each with the options set aside; setup a page per thing, participants only in their tab, a team edit never
  dropped; judges and devices (one QR code, route order, colours, no silent-judge status); the log's tabs and sender
  column.
- Dropped, now pointers to the code: the users table; team name display and the export's columns; CSV rules
  (`contest/csvimport.go`); the edit-rule table (`checkEdit` in `contest/setup.go`); ranking rules
  (`contest/ranking.go`); count derivation; finish time precedence (GLOSSARY); clock check details; event kinds
  (`contest/events.go`, `judge.go`, `decisions.go`); on-disk file details (`setupfile`, `eventlog`); rebuild ordering
  rules (comments in `contest/state.go`, `decisions.go`, `judge.go`); the flag table (`contest/flags.go`); every
  organizer view screen by screen, URLs, refresh timings, Undo events; message fields, results per item and send
  triggers; judge screens and wording; the listeners table; PIN and token details; the tunnel's setup dialog and
  tile states; the stack's per-page scripts, QR library, CSS and `-dev` flag; the package table (stale: no
  `setupfile`, `config`); the automated test list.
- Links fixed: `09_finish_before_start` (Flags no longer lists flags: it now points at `contest/flags.go`);
  `08_organizer_rework/TASK.md` State (no more `DESIGN.md`). `07_rehearsal` (Tests and rehearsal) and
  `08_organizer_rework/TASK.md` (Setup and its edits) still resolve. `CLAUDE.md` has no link into `docs/design.md`.

## Open questions
- The doc contradicts the code, text kept for now: "Not in v1: builds for other platforms than the organizer's
  Windows laptop" (and "(Windows)" in Problem and conditions), while `build.sh` builds Windows, macOS (arm, Intel)
  and Linux. Is macOS in v1 now (see `06_organizer_guide`)?
- The doc says the service worker is registered "only through the tunnel (HTTPS)"; `app.js` registers it in any
  secure context, so also on the laptop's `127.0.0.1`. Which is right?
- Removing `DESIGN.md`: right, or keep it until 08 closes? `DECISIONS_TO_REVIEW.md` still says reviewed entries move
  to `DESIGN.md` or `docs/design.md`; untouched here, so they would now go to `docs/design.md`.
- Worth keeping, or drop too: the judge card and day-of checklist (not code, but maybe better in `07_rehearsal` and
  the organizer guide); the three-step switch to the local network; "Open with the organizer" (rounds may already
  overlap in the code).
- Dropped but maybe wanted: the judge screens' rules with a reason (TERMINÉ stays one tap, the keypad never moves),
  the time fields as text rather than the browser widget (reason in `12_date_fields_in_french`), the big screen
  showing no flag markers.

## Outcome
- `docs/design.md` pruned to what the code cannot say, with no pointer into the code (organizer, 2026-12-21); the
  decisions of 08 that the code does not explain folded in, a line each.
- Moved out: the rehearsal plan, the judge card and the day-of checklist to `06_organizer_guide`; the judge-screen
  rules (one tap, the keypad never moves) and text date fields to `UX_GUIDELINES.md`. Removed: "Not in v1" and
  "Open with the organizer".
- The organizer read it and answered its questions (2026-12-21): macOS supported; offline support on in every
  configuration, unsent items lost when a judge switches route accepted.
