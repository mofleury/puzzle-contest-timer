Status: done; depends on: none; the column counts the finishes and counts their judge did not cancel
Labels:

# 31: The judges page counts cancellations as reports

**Goal:** the "Finishes and counts" column of Judges and devices counts finishes and counts only.

## Done when
- A finish a judge fixed on their phone (a cancel, then a new finish) counts once, and one only cancelled does not count;
  a test shows it.
- `./test.sh` passes.

## Approach
- `newJudgesView` (`server/judgespage.go`) adds one for each `FinishCancelled`. Found while doing task 30, by reading.

## State
Done.

## Open questions
None. Decided by the user on 2026-12-22: a cancelled finish does not count, so the column shows what the judge stands
behind. One the organizer discarded still counts: the judge did send it.

## Outcome
`newJudgesView` counts the reports of the contest's state that are not cancelled; a cancel still updates the last
message. Test: `TestJudgesTableCountsWhatTheirJudgeDidNotCancel`.
