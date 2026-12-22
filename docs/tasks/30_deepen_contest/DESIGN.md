# Design of task 30

Settled with the user on 2026-12-22 (subtask 07). What concerns one subtask only is in that subtask.

## How the subtasks run

- One after the other, in the main working tree, in this order: 01, 02, 06, 03, 05, 04. Each in its own subagent; the
  main session reviews the changes and reruns `./test.sh` before the next. Why: 01, 02 and 06 share files, and 04, the
  one that may be dropped, holds nothing up when last.
- The main session commits each subtask on the branch `deepen-contest`: no push, no merge, `master` untouched. The user
  sees one summary at the end and decides on the merge.
- When a decision written here proves wrong:
  - an internal shape (a name, a field, a signature): take the closest choice and note it in the subtask;
  - anything visible, the log's file format, or a rule of `docs/design.md`: stop the subtask, set it `blocked`, go on
    with those that do not depend on it.
- Visible changes: only those a subtask names. A bug found on the way becomes a new task, unless the code being moved
  cannot sensibly keep it: then it is fixed with a test and listed in the final summary.

## Report

A finish or count is a **report** (`GLOSSARY.md`) in Go names, URLs, translation keys and docs, in place of "item". Why
not "result": the UI says "team with no result", and a duplicate is no result. The log file keeps its kinds and keys
(`item_accepted`, `item_id`), so that existing contests open; the judge page and what phones store keep theirs too.

One type for both kinds, since most callers handle both:

```go
report, ok := state.Report(id)

type Report struct {
	ID, Kind       string    // ReportFinish or ReportCount
	Judge, Version string
	Number         int       // as it now stands
	RecordedNumber int       // as first recorded
	Time           time.Time // finish time, or when it was counted
	TapTime        time.Time // finishes only
	TimeChanged    bool      // adjusted by the judge or corrected
	RecordedAt     time.Time // laptop time of the event that recorded it
	Pieces         int       // counts only
	Mode           string    // counts only
	Discarded, Cancelled, Accepted bool
}
```

`LiveFinishes` and `LiveCounts` return `[]Report` from the same source. `State.Finishes`, `Counts` and `Decisions`
become private: an uncorrected value cannot be read by mistake.

## The day of a typed time

Nobody types a date: the day is the one that puts the typed time closest to a reference.

| Typed time | Reference |
|---|---|
| Finish added or corrected | the middle of the round of its number: start + half the time limit |
| Same, number of no team or round not started | when it was recorded (`RecordedAt`); now, if being added |
| Round start corrected | the round's current start |
| Judge's typed time | the tap |

- Why: rounds may run past midnight. Today a start or finish at 00:02 corrected to 23:58 lands almost 24 hours late.
- Why the round rather than the laptop time of the event: a finish added by hand the next morning, or sent by a phone
  long offline, would get the wrong day; and a phone set to a wrong date can then be corrected.
- Example: start 22:00, limit 3 h, middle 23:30. 00:10 is the next day; 21:50 is the same evening, flagged as before the
  start.
- Limit: beyond a 24 h time limit the day is ambiguous. Accepted, with a warning where the limit is set; a date field
  for such rounds was set aside, to keep the forms bare.
