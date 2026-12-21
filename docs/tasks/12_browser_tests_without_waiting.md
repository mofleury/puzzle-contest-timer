Status: active; depends on: none
Labels:

# 12: Browser tests without waiting

**Goal:** the browser tests stop waiting on the app's real timers, which take about 40 of the 62 s they run today.

## Done when
- The app's timers are settable from the tests, with today's values unchanged when nothing sets them: the server
  passes them in (e.g. a field of `server.Deps`, reaching the pages in their HTML), and tests set short values. At
  least:
  - the judge page's retry after a failed send (`retryAfterMs`, 7 s, `web/static/judge/app.js`);
  - the judge page's "tap again to confirm" timer (3 s, `arm` in `app.js`);
  - the big screen's refresh (`server/screen.go`, 2 s and 10 s);
  - the rounds view's to-do list refresh (`todoRefreshMs`, `web/static/rounds.js`);
  - the wrong-PIN delay (`failedSignInDelay`, 1 s, `server/judgeapi.go`).
- No browser test sleeps a fixed time (`chromedp.Sleep`, `time.Sleep` beyond polling) longer than about 1 s;
  `TestNothingIsSentWhileTheOutboxIsEmpty` (12 s today) and `TestQueuedItemsResendOnEachTrigger` (8 s) wait on the
  short test values instead.
- The judge page's sending decisions (which triggers send, retrying after a failure, staying quiet when the outbox is
  empty) are a pure module with an injected clock, tested case by case the way `TestJudgeReducerInTheBrowser` tests
  the reducer: one page, many cases, a fake clock. The browser tests keep one test per trigger for the wiring.
- The browser tests together take under 25 s (`./test.sh -count=1`, the second `server` line), and pass 3 runs in a
  row.

## Approach
Measured 2026-12-21 (`./test.sh -count=1 -json`): 34 browser tests take 62 s, everything else 6 s; a light browser
test takes 0.2 to 0.6 s with Chrome's start. The slowest wait on timers: `TestNothingIsSentWhileTheOutboxIsEmpty`
12.5 s, `TestQueuedItemsResendOnEachTrigger` 8.3 s, `TestBigScreenClockTicksAndNeverJumpsOnARefresh` 5.8 s,
`TestDecidingAFlagGreysItsLineWithUndoUntilTheNextReload` 4.6 s, `TestJudgeFixesAndDeletesOwnFinishesAndWaitingTaps`
4.0 s, `TestAnOutboxOfAnotherContestIsDeletedAtSignInAndNeverSent` 2.8 s, three rounds-view tests 2.3 s each.

The browser tests share one Chrome and drive pages through `src/server/browser_test_helpers_test.go` (`openPage`,
`eval`, `waitFor`, ...); each test has a browser context of its own. After that change, one full run failed in the
browser phase with its output lost, and 5 runs since passed: if a browser test turns flaky, suspect the shared Chrome.

Tests stay sequential: parallel tests were ruled out by the organizer, since a race they bring is hard to tell from a
flaky test.

A timer that only a test changes is a test seam, not a setting: it is not in `config.json` and the organizer never
sees it.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
