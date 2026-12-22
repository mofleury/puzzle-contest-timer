Status: todo; depends on: none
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
Not started; `07_open_points` comes first. What decides the order of the others, beyond `depends on`:
- Subtasks 1, 2 and 6 all change `contest/decisions.go`, and 1 and 6 `server/log.go`: one at a time.
- Subtask 3 changes `server/rounds.go`, which 1 also touches in one place.
- Subtask 4 is JavaScript and its tests; no other subtask changes `rounds.js`.
- Subtask 5 changes `server/setuppages.go`, which the badge work (`29_badges_on_label_sheets`) also changes: commit
  that first.

## Outcome
(filled when done)
