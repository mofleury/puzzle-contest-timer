Status: todo; depends on: none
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
- The browser tests of a package share one Chrome, started once (e.g. in `TestMain`, or lazily by the first test),
  each test getting a fresh tab and closing it. Today `apptest.Browser` starts a Chrome per test (34 starts). The
  skip under `-short` stays (`test.sh` relies on it).
- `CODING_CONVENTIONS.md` **Tests** has one line pointing to that file for browser tests.
- `./test.sh -count=1` passes, and the browser tests pass 3 runs in a row (`./test.sh ./server/ -run Browser -count=3`
  and the other browser test names).

## Approach
Found by a retrospective of the organizer rework's subagents (task 08): the three helper sets live in the same package
`server_test`, so their names collided (`evaluate` and `do` were renamed `run` and `act` in the setup pages' tests),
and four agents grepped `~/go/pkg/mod/github.com/chromedp/chromedp@*` for function signatures, two writing throwaway
`zz_*_test.go` files only to take screenshots. Some helpers are phone-specific (`signIn`, `recordFinish`, `keys`):
keep them as methods of a phone type built on the shared helpers.

Run it when no other task is editing the browser tests: the rename touches every one of them.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
