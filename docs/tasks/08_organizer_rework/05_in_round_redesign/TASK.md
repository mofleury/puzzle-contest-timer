Status: done; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/07_prototypes, 08_organizer_rework/08_prototypes_judges_and_log; the contest-day views by job: rounds at /, judges and devices at /judges, the log at /log, one shared header; Live gone
Labels:

# 05: In-round redesign

**Goal:** the organizer's views for the contest day are organized by job, following `DESIGN.md` (In-round views by
job): the rounds to run and settle, judges and devices, and the log for investigating. Live is gone.

## Scope
- In: the shared header and views, the rounds view, judges and devices, the log, the judge page's wording, and each
  in-round finding of `08_organizer_rework/02_ux_review` (L1 to L15), fixed or written down as not fixed with the
  reason.
- Not now: the setup pages (`08_organizer_rework/04_setup_tooling`, which fits into the shared frame of 01).

Every subtask: built as `DESIGN.md` settles, in English and French, following `UX_GUIDELINES.md`; `docs/design.md`
(Organizer views) describes its view; `./test.sh` passes, with chromedp tests of its main flows.

Where the findings go: L3, L4 in 01; L1, L2, L5, L7, L8, L9, L11 in 02; L6, L15 in 03; L10, L12, L13 in 04; L14 in
each view, with the words of `08_organizer_rework/10_judge_page_and_to_do_wording`; 06 checks the list.

## Pivots
- 2026-12-20: split into subtasks by view, and its open questions moved to decision tasks
  (`08_organizer_rework/09_to_do_list_behaviour`, `08_organizer_rework/10_judge_page_and_to_do_wording`), so the
  decisions can be taken while `08_organizer_rework/03_setup_storage` is finished, and the setup pages wait only on
  the shared frame. The Journal's tab question was dropped: `DESIGN.md` (One setup file and one event log) settles
  it. The missing brace of `.log-table pre` was fixed on its own.

## State
01 (shared frame) done: every organizer page has the shared header (L3, L4 fixed). The views 02 to 04 can now go.
02 (rounds view) done: `/` is the rounds view (L1, L2, L5, L7, L8, L9, L11); Live trimmed to `/live` (judges,
activity) until 03 and 04.
03 (judges and devices) done: `/judges` (L6, L15, S1, S4); Live keeps only the recent activity.

## Outcome
- Views: the rounds view at `/` (`rounds.go`, `rounds.html`, `rounds.js`), judges and devices at `/judges`
  (`judgespage.go`, `judges.html`, `judges.js`), the log at `/log` (`log.go`, `log.html`, `log.js`), each under the
  header of `header.go` / `layout.html`. Each subtask's Outcome lists its strings and files.
- Findings L1 to L15: all fixed but L8's two parts, not fixed by decision (06's Outcome): one note per decision panel,
  and "Add this team" leaves for the setup's team panel.
- New event kind `item_acceptance_withdrawn` (Undo of an acceptance) and a `route` on `judge_signed_in`
  (`docs/design.md`, Events).
- Decisions taken by the orchestrator without the organizer are in `08_organizer_rework/DECISIONS_TO_REVIEW.md`.
