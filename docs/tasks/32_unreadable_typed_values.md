Status: todo; depends on: none
Labels:

# 32: Impossible typed values are refused

**Goal:** a time or number that cannot be right is refused, not turned into another value.

## Done when
- On the judge page, a typed time such as 25:99 is refused like any unreadable time, not rolled over to another time.
- In the setup forms, a number too large to be read is refused; a test shows it, or this file says it already was.
- `./test.sh` passes.

## Approach
- `parseTimeOfDay` (`web/static/judge/app.js`) checks the format only.
- `formInt` (`server/setuppages.go`) ignores the error of `strconv.Atoi`, which gives the largest integer for a number
  too large. Found by reading during task 30, not reproduced. `numberOr` (`server/organizer.go`) does it right.

## State
Not started.

## Open questions

## Outcome
(filled when done)
