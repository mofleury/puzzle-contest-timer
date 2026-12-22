Status: done; depends on: none; the contest's rules are in contest, the to-do list's in a module
Labels:

# 30: Deepen the contest package

**Goal:** the contest's rules are answered by `contest`, through few entry points tested directly; `server` reads
requests, words the answers and formats the pages. From the architecture review of 2026-12-22.

## Scope
- In: `07_open_points` first, then the six refactorings (01 to 06), which agents carry out without the user.
  What the organizer and the judges see stays the same, except where a subtask says otherwise.
- Not now: splitting `log.go` or `setuppages.go` by size, moving the judge batch into `contest`, merging the two CSV
  imports, one shared way to answer a form. They move code more than they deepen it.
- Leave alone, already deep: `contest.Store`'s locking and writes, `contest.Build`, the flag assessment and ranking
  logic, the import plans, `contests`, `eventlog`, `setupfile`, `tunnel.Runner`, the judge page's reducer and sender.

## Pivots

## State
Done on the branch `deepen-contest`, to be reviewed and merged by the user.

## Outcome
Each subtask's Outcome says what was built. Found on the way and left as tasks of their own: 31 (the judges page counts
cancellations), 32 (impossible typed values), 33 (focus lost on refresh).
