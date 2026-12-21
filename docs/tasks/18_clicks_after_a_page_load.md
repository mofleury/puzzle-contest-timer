Status: done; depends on: none; every browser test clicks through the retrying click
Labels:

# 18: Clicks after a page load

**Goal:** no browser test clicks an element that a page load can replace under it, so the tests stop failing now and
then with "Could not find node with given id".

## Done when
- The browser tests click through the retrying `click` of `src/server/browser_test_helpers_test.go`, not
  `chromedp.Click` in `p.do(...)`, wherever the click can follow a navigation or a form post
  (`setuppages_browser_test.go` has about 15; `walk_fixes_browser_test.go` one).
- `./test.sh ./server/ -count=3` passes.

## Approach
Found in task 12: `TestLogTabFilterAndDetailPanelWorkInTheBrowser` failed once because a filter's form post was still
loading the new page when the test clicked; Chrome drops the node IDs of the old document. Its clicks now use `click`,
which tries again on a "node" error; it passed 10 runs in a row after. A condition met while the new page is still
loading (the URL changes at commit) is the usual cause: `document.readyState === "complete"` in the wait is another
way out.

## State
Done.

## Open questions
-

## Outcome
- All 16 direct `chromedp.Click` calls (15 in `setuppages_browser_test.go`, 1 in `walk_fixes_browser_test.go`) now go
  through `click`; only the helper calls `chromedp.Click`. Few were truly exposed: most followed `chromedp.Navigate`,
  which waits for the load, or stayed in one page (dialogs, suggestions). The exposed ones followed a form post or a
  reload, `#import-confirm` first. All moved, so the tests have one way to click.
- The setup and walk tests passed 10 runs in a row; the browser tests passed 3 runs in a row and a full run.
- Found on the way, another race: `TestJudgeFixesAndDeletesOwnFinishesAndWaitingTaps` read the pad right after
  tapping Corriger and failed once (`""`, want `1`): the judge page renders an action once the actions queued before
  it are saved. Its three reads after a tap now `waitFor` what they check. The same pattern is left in other judge page
  tests: task 19.
