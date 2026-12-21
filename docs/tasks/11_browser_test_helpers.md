Status: done; depends on: none; one helper file, one shared Chrome with a browser context per test
Labels:

# 11: Browser test helpers

**Goal:** one set of chromedp helpers that every browser test in `src/server/` uses, so agents writing a browser test
find what they need in one file instead of in the chromedp module cache.

## Done when
- One file, e.g. `src/server/browser_test_helpers_test.go`, holds the browser helpers: opening a page (phone or laptop
  viewport, language), running actions, evaluating JavaScript into a typed value, waiting for a condition with a
  readable failure message, clicking, typing, and saving a screenshot to a path.
- `judgepage_browser_test.go` (`phone`), `organizer_browser_test.go` (`laptop`, `evalIn`) and
  `setuppages_browser_test.go` (`setupBrowser`, `run`, `act`, `waitFor`) use it; the duplicates are gone. The other
  `*_browser_test.go` files use it too.
- The browser tests of a package share one Chrome, started lazily by the first test and stopped by the package's
  `TestMain`, each test getting a fresh browser context (its own storage, service workers and caches) and closing it. Today `apptest.Browser` starts a Chrome per test (34 starts). The
  skip under `-short` stays (`test.sh` relies on it).
- `docs/developer_setup.md` **Test and build** points to that file for browser tests.
- `./test.sh -count=1` passes, and the browser tests pass 3 runs in a row (`./test.sh ./server/ -run Browser -count=3`
  and the other browser test names).

## Approach
Found by a retrospective of the organizer rework's subagents (task 08): the three helper sets live in the same package
`server_test`, so their names collided (`evaluate` and `do` were renamed `run` and `act` in the setup pages' tests),
and four agents grepped `~/go/pkg/mod/github.com/chromedp/chromedp@*` for function signatures, two writing throwaway
`zz_*_test.go` files only to take screenshots. Some helpers are phone-specific (`signIn`, `recordFinish`, `keys`):
keep them as methods of a phone type built on the shared helpers.

Run it when no other task is editing the browser tests: the rename touches every one of them.

Decided 2026-12-21 with the organizer:
- A browser context per test, not only a tab: tabs of one context share localStorage (the judge outbox), service
  workers and caches, and a test server's port can repeat. `setOffline` lists only its own context's service workers.
- Every page the helpers open records uncaught JavaScript errors and fails the test on any, as the phone does today.
- No language option: the tests read French; added when a test needs it.
- The pointer to the helpers goes in `docs/developer_setup.md`, not `CODING_CONVENTIONS.md`: it is about writing
  tests, not a rule.
- `text` takes a CSS selector everywhere; the laptop's `text(js)`, `is`, `count` become `eval[T]`.

## State
Done.

## Open questions
-

## Outcome
- `src/server/browser_test_helpers_test.go`: `TestMain`, the shared Chrome (`sharedChrome`, lazy, stopped by
  `TestMain`), `browserPage` (`openPage`, `do`, `eval[T]`, `run`, `text`, `waitFor`, `waitWithin`, `click`,
  `typeInto`, `screenshot`). Every page fails its test on an uncaught JavaScript error (no test had one).
  `apptest.Browser` and `apptest.Phone` are gone.
- `phone` and `laptop` embed `browserPage`; `openLaptop` serves both the rounds and the judges views. The setup
  pages', log, header, screen and walk tests use the page directly. The setup tests' `waitFor` labels were dropped:
  the failure prints the condition and the page text.
- `setOffline` keeps to the service workers of its own browser context.
- Time: no gain to speak of (66 s for the browser tests, 62 s before): Chrome's start was cheap, the time is the
  app's timers (task 12). Light tests take 0.2 to 0.8 s.
- One full run failed in the browser phase with no output kept; 3 browser runs and 2 full runs after it passed. If
  a browser test turns flaky, suspect this change first.
