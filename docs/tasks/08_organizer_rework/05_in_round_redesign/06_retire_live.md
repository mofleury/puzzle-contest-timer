Status: done; depends on: 08_organizer_rework/05_in_round_redesign/02_rounds_view, 08_organizer_rework/05_in_round_redesign/03_judges_and_devices, 08_organizer_rework/05_in_round_redesign/04_log_view, 08_organizer_rework/05_in_round_redesign/07_fix_walk_findings; Live is gone (/live leads to /); L1 to L15 fixed but for L8's two parts, written down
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
Part 1 done: Live is gone and `/live` answers 302 to `/`.
- Removed: `organizer.html` (the header status fragment is now rendered from the `rounds` page), `livePage`, `livePart`,
  the activity view (`activityView`, `activityRow`, `newActivityView`, the `kind*` constants, the two limits), the
  `/history/item/{id}` and `/history/team/{n}` redirects, `historyItemURL`, `historyTeamURL`, 12 `live.*` keys (en and
  fr), the `.activity*` and `.arrived-late` CSS, and their tests (`TestActivity*`, the redirects test).
- The log's kind filter lists an acceptance as "Accepted" / "Acceptée" (`log.filter.item_accepted`); the rows keep
  "Finish accepted" / "Count accepted".
- `docs/design.md` (Organizer views) no longer describes Live.
- Tests: `TestLiveRedirectsToTheRoundsView`, `TestKindFilterNamesAnAcceptanceNeutrally`,
  `TestRestoreGoesBackToTheLocalPathOfTheForm`.

Part 2: the walk on the running app (7 teams in 2 rounds, Solo started with 3 finishes, 2 counts, 3 open flags and an
unknown number) at 1024 and 1600 px, in French and English: `06_screenshots/` (`<view>_<lang>_<width>.png`; views
rounds, judges, log, log-detail, setup, setup-teams, setup-participants, setup-import, setup-badges). Nothing fixed.

| Finding | Where it shows now | Evidence | Verdict |
|---|---|---|---|
| L1 refused form loses input, error far away, no feedback | Decide and add-by-hand panels of the rounds view (fetch, no reload) | `TestARefusedDecisionKeepsWhatWasTypedAndSaysWhyBesideIt`, `TestEachDecisionSaysWhatWasDecidedAndItsUndoPutsItBack`, `TestARefusedFetchAnswersWithItsMessageAndLogsNothing` | fixed: the error shows beside the form, typed text kept, a decision says what was decided with Undo |
| L2 Live 4000 px column, flags and ranking never together | `/` | `rounds_en_1024.png`, `rounds_fr_1600.png`, `TestABigRoundAtItsTimeLimitKeepsTheFlagsInView` | fixed: cards then the to-do list fit one screen; the ranking opens from its card |
| L3 header three rows, counter reflows, tunnel twice | every page header | `rounds_*`, `TestHeaderKeepsOneRowAndItsStatusKeepsItsSize`, `TestEveryOrganizerPageHasTheSameHeaderWithItsViewCurrent` | fixed: one row, fixed-size status, no tunnel action in the header. Side effect seen: in French the tunnel status reads "Tunnel : in..." (cut) at 1024 and 1600 |
| L4 per-page navigation, Badges "Back" to Live | every page | `setup_fr_1024.png`, `setup-badges_en_1600.png`, `TestEveryOrganizerPageHasTheSameHeaderWithItsViewCurrent` | fixed: same four views on every page incl. Setup tabs and Badges; Print is a page button |
| L5 Start the round: one tap | round card | `rounds_en_1024.png`, `TestRoundsViewStartsARoundOnlyAfterItsConfirmation` | fixed: "Start the round..." opens a confirmation dialog |
| L6 Sign out without confirmation | `/judges` | `judges_fr_1024.png`, `TestSignOutAndNewPinAskFirstAndSayWhatHappensToThePhones`, `TestSigningOutAJudgeNeedsItsConfirmation` | fixed: "Sign out..." asks first and says what happens to the phone |
| L7 ranking rows: wrapped history links, "Flagged" plain text | ranking panel of a round | `TestRankingFlagMarkLeadsToItsToDoLine`, `TestRankingPanelOpensFromItsCardAndItsFlagMarkLeadsToTheLine`, `TestRankingShowsTheJudgeTapTimeNextToAnAdjustedOrCorrectedTime` | fixed: number is the link to the log, a flag mark leads to its line (checked on the fragment `/rounds/ranking/r1`) |
| L8 Decide forms: one note, look-alike buttons, mixed scopes, Add team leaves, Add count reloads | to-do line "Decide..." | `rounds.html` (`todo_flag`), `TestAddingACountToATeamStillToCount` | partly: other-item buttons are in their own `todo-other` block, destructive ones are `danger`, Add count is in the panel; but one note field still serves every button, and "Add this team" is still a link to Setup in a new tab |
| L9 refresh stops the flag list while a Decide is open | to-do list | `TestTheToDoListRefreshesWhileAPanelIsOpenKeepingWhatIsTyped` | fixed |
| L10 recent activity: prose, hard to scan, Restore only there | `/log` | `log_en_1600.png`, `log-detail_en_1600.png`, `TestAnEventShowsItsItemHistoryItsTeamAndRestoreWhereItIsDiscarded` | partly: a table with a sender column and Restore in the detail panel, but the list is visually broken (see L12) |
| L11 add finish by hand: empty time | team row of the "teams to count" line | `rounds.html` (`data-now`), `rounds.js:110` | fixed: the time field is filled with now when the panel opens; no test asserts it |
| L12 log: oldest first, tall rows, Filter button, titles | `/log` | `log_en_1024.png`, `log_en_1600.png`, `TestEachRoundTabListsItsEventsNewestFirstAndTheLastTabWhatHasNoRound`, `TestFiltersApplyAloneAndTogetherWithinATab`, `TestLogTabFilterAndDetailPanelWorkInTheBrowser` | partly: tabs, newest first, filters at once, one title all work; but at both widths the Detail column is cut to one character, the time cell is lower than the other cells of its row (rows ~55 px), and the list uses ~570 px with the rest empty. Cause to check: `.log-table` columns (30.5 rem fixed) leave the Detail column ~1 rem inside `minmax(0, 3fr)`; at 1600 `body.organizer main { max-width: 60rem }` is more specific than `.log-page { max-width: 100rem }` |
| L13 team history: columns not lined up | detail panel of `/log` | `log-detail_en_1024.png`, `log-detail_en_1600.png` | not fixed as seen: the history table's last column is one character wide (text wraps letter by letter) and its header overlaps ("What" / "Decision"); the tests do not catch it |
| L14 wording | all views | screenshots in both languages, `log.*` keys | fixed in the views walked ("Heure de l'ordinateur", "Comptage", "Juges et appareils", one title per page, "grand écran"). Not walked: the judge page (task 05) |
| L15 tunnel setup form | dialog from the tunnel tile | `TestJudgesViewFitsAt1024InFrenchAndOpensTheTunnelDialogFromItsTile` | fixed (not screenshotted: a dialog opened by a script) |

Seen on the way, not in the list: the log shows "Round started" with an empty sender and "Round start corrected" with
"organizer"; the judges table shows "+0.0 s" clock gap for a finish recorded with a 2.5 s gap (the seed's
`ClockGapMS` is not what the table reads: not investigated).

## Open questions
-

## Outcome
- Live is gone: `organizer.html`, its handlers, the activity view, its keys and styles, the `/history/...` redirects;
  `/live` answers 302 to `/`. The log's kind filter names an acceptance neutrally.
- The walk's table is in **State**. What it found broken (the log's layout, L12 and L13; the French tunnel slot cut,
  L3; the round start's empty sender) was fixed by `05_in_round_redesign/07_fix_walk_findings`. The orchestrator then
  fixed the log list saying "number ? → 18" for a correction (the list now reads the item's value before it; test
  `TestTheListSaysWhatACorrectionChangedFromAndTo`).
- Judged by the orchestrator: L1 to L7 and L9 to L15 fixed. L8 partly, by decision: one note per decision panel, sent
  with whichever button is pressed (one decision per panel); "Add this team" stays a link to the setup's new team
  panel, since the team panel assigns existing participants (`DECISIONS_TO_REVIEW.md`).
