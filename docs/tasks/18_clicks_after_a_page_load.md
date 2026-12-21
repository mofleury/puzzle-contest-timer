Status: todo; depends on: none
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
Not started.

## Open questions
-

## Outcome
(filled when done)
