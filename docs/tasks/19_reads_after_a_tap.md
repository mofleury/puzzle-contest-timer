Status: done; depends on: none; every judge tap waits until the page has done its action
Labels:

# 19: Reads after a tap on the judge page

**Goal:** no judge page test reads what a tap shows before the page has rendered it, so these tests stop failing now
and then.

## Done when
- In `judgepage*_browser_test.go`, a check right after `p.click`, `p.keys` or `p.tab` waits for what it checks
  (`waitFor`) when the tap goes through the page's action queue (`dispatch` in `web/static/judge/app.js`). Taps that
  render at once, such as the "tap again to confirm" of `arm`, need no change.
- `./test.sh ./server/ -count=3` passes.

## Approach
Found in task 18: `TestJudgeFixesAndDeletesOwnFinishesAndWaitingTaps` failed once reading the pad right after
Corriger. `dispatch` runs actions one at a time, after saving to IndexedDB the ones before; the tap's click returns
before the render. About 10 such reads remain (`grep` a `p.text(` or `eval[` line right after a tap), e.g. the count
screen's team name and derived pieces, the tap time on the pad, the waiting rows.

## State
Done.

## Open questions
-

## Outcome
Instead of a `waitFor` at each read, `phone.click` (and so `keys`, `tab`, `recordFinish`) waits until the page has
done the tap's action: `dispatch` in `web/static/judge/app.js` keeps the number of actions not yet done in `#app`'s
`data-pending` (nothing in the app reads it; the judge sees no change). Task 18's waits in
`judgepage_browser_test.go` are plain checks again. The no-waiting-taps check after `tab("finish")` passed on Ma
liste too: the Terminé screen is now checked first. `./test.sh ./server/ -count=3` passes.
