Status: todo; depends on: none
Labels:

# 31: The judges page counts cancellations as reports

**Goal:** the "Finishes and counts" column of Judges and devices counts finishes and counts only.

## Done when
- A finish a judge fixed on their phone (a cancel, then a new finish) adds what the user decides below, not one for the
  cancel; a test shows it.
- `./test.sh` passes.

## Approach
- `newJudgesView` (`server/judgespage.go`) adds one for each `FinishCancelled`. Found while doing task 30, by reading.

## State
Not started.

## Open questions
- Does a cancelled finish still count, being something the judge sent, or only the one that replaced it?

## Outcome
(filled when done)
