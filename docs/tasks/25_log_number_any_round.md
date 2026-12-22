Status: todo; depends on: none
Labels:

# 25: The log's Number filter finds a team of any round

**Goal:** a number typed in the log's Number filter finds that team whatever round tab is open.

## Done when
- Typing the number of a team of another round opens that round's tab, filtered on the number, its team in the detail
	panel; a number of no team stays on the tab, as today.
- Browser test: typing a Duo team's number on the Solo tab.

## Approach
- Today the filter searches the open tab only: the detail panel shows the team typed (task 24), but the list stays
	empty for a team of another round, which reads as "no event".
- `src/server/log.go` (`logPage`) could redirect to the team's round tab, as `numberURL` builds it; keep the other
	filters and the focus in the field (`log.js`).

## State
Not started; found while building task 24.

## Open questions
- Which behaviour (not decided; the recommendation is 1, with its "No round" case):
	1. Jump to the tab of the team's round, filtered on the number; a number of no team whose events are on the "No
		round" tab goes there. Same as a link to the team does. While typing `12`, a pause after `1` may jump to team
		1's tab first (the page reloads anyway); a longer pause than `log.js`'s 400 ms makes it rarer.
	2. List the team's events whatever the tab: the highlighted tab then misleads.
	3. Say it in the empty list, "Team 22 is in Duo", with a link: nothing moves by itself, one more click each time.

## Outcome
(filled when done)
