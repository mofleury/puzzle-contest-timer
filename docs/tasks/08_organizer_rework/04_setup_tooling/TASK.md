Status: done; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/05_in_round_redesign/01_shared_frame, 08_organizer_rework/07_prototypes; Setup is five sub-tabs: contest and rounds, teams and participants by list and panel, CSV round trip with a preview, badges
Labels:

# 04: Setup tooling

**Goal:** the organizer sets up and changes the contest's participants, teams and round entries easily, by hand or by
spreadsheet.

## Scope
- In: the setup pages (`DESIGN.md`, The setup is a page per thing), the CSV round trip, badges, inside the shared
  header of `08_organizer_rework/05_in_round_redesign/01_shared_frame`; the setup findings of
  `08_organizer_rework/02_ux_review` (S2 in 01, S3 in 03; S1 and S4 go to
  `08_organizer_rework/05_in_round_redesign/03_judges_and_devices`).
- Not now: the judge PIN, QR codes and big screen links, which move to judges and devices.

Every subtask: in English and French, following `UX_GUIDELINES.md`; `./test.sh` passes, with chromedp tests of its
main flows.

## Pivots
- 2026-12-20: split into subtasks (pages, CSV, badges); waits on the shared frame only, not the whole in-round
  redesign; its open questions moved to `08_organizer_rework/11_setup_details` and
  `08_organizer_rework/12_date_fields_in_french`.

## State
Done.

## Outcome
- `/setup` (contest and rounds), `/setup/teams`, `/setup/participants`, `/setup/import`, `/setup/badges`
  (`setuppages.go`, `setup.html`, `setup.js`; CSV in `importcsv.go` and `contest/csvimport.go`; automatic numbers in
  `contest/numbers.go`). Each subtask's Outcome lists its strings.
- The judge PIN, QR codes and big screen links moved to `/judges` (`05_in_round_redesign/03_judges_and_devices`).
- Still to ask the organizer once they try the pages (01's open question): whether adding a participant from inside
  the team panel is wanted.
- Decisions taken without the organizer: `08_organizer_rework/DECISIONS_TO_REVIEW.md`.
