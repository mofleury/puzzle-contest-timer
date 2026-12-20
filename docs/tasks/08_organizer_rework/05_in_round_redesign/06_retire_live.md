Status: todo; depends on: 08_organizer_rework/05_in_round_redesign/02_rounds_view, 08_organizer_rework/05_in_round_redesign/03_judges_and_devices, 08_organizer_rework/05_in_round_redesign/04_log_view
Labels:

# 06: Retire Live

**Goal:** the Live page and what only it used are gone, and every in-round finding of the UX review is accounted for.

## Done when
- The Live page, its template, routes, handlers, translations and tests are removed; its address leads to the rounds
  view.
- Live's activity feed and what only it used are gone, as listed in `05_in_round_redesign/04_log_view` **Outcome**
  (merge notes); the `/history/...` redirects, `historyItemURL` and `historyTeamURL` go once nothing links to them.
- The log's kind filter names an accepted item neutrally ("Acceptée" / "Accepted"), not "Finish accepted" for counts
  too (found when merging 04).
- Each finding L1 to L15 of `08_organizer_rework/02_ux_review` is fixed, or written down in
  `08_organizer_rework/05_in_round_redesign` **Outcome** as not fixed, with the reason.
- `./test.sh` passes.

## Approach
A walk through a contest day on the running app (`run` skill) at 1024 and 1600 px, in French and English, against the
list of findings.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
