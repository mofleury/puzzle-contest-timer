Status: done; depends on: none; the Number filter redirects to the tab holding the number, a team's round first
Labels:

# 25: The log's Number filter finds a team of any round

**Goal:** a number typed in the log's Number filter finds that team whatever round tab is open.

## Done when
- Typing the number of a team of another round opens that round's tab, filtered on the number, its team in the detail
	panel.
- A number of no team stays on the open tab when that tab lists events with it; otherwise it goes to the tab that
	does ("No round" first, then the rounds in order); with no event anywhere, it stays, as today.
- Browser test: typing a Duo team's number on the Solo tab.

## Approach
- Today the filter searches the open tab only: the detail panel shows the team typed (task 24), but the list stays
	empty for a team of another round, which reads as "no event".
- `src/server/log.go` (`logPage`) redirects to the tab the rule picks, keeping the other filters; `log.js` puts the
	focus back in the field after the reload.
- Decided: jump to the team's round tab, same as a link to the team does (`numberURL`). `log.js`'s 400 ms pause stays:
	while typing `12`, a pause after `1` may jump to team 1's tab first, the page reloading anyway.
- Why the "no team" rule looks at events: a mistyped number (99) corrected to a team's (5) leaves its event on team 5's
	tab, still carrying 99, which the filter finds there today; a number of no team going to "No round" always would
	leave that tab for an empty one. An event of a team's number corrected to another team's stays on the other team's
	tab, not shown when that number jumps to its own team's tab: it is about the other team now.

## State
Done.

## Outcome
- `logPage` (`src/server/log.go`) redirects (303) when the tab `numberTab` picks is not the open one, keeping the other
	filters; `eventFacts.tab()` replaces the `roundOf` closure.
- Tests: `TestTheNumberFilterOpensTheTabHoldingThatNumber` (`log_test.go`), the browser test
	`TestTypingADuoTeamsNumberOnTheSoloTabOpensTheDuoTab`; the case `?round=r2&only=2` left the filters test, now a
	redirect.
