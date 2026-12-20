Status: todo; depends on: none
Labels:

# 01: Shared frame

**Goal:** every organizer page has the same header: the contest, the four views (Rounds, Judges and devices, Log,
Setup), the language, and the status (`DESIGN.md`, In-round views by job).

## Done when
- One header template used by every organizer page, Live and today's Setup, history and log pages included until
  their subtasks replace them.
- The four views are reachable from it; a view not built yet leads to the page that holds its job today.
- Actions (open the big screen, print badges) are not mixed with the view links (L4).
- The header keeps its size: one row at 1024 px, the status a fixed-size area that never reflows (L3), "Set up the
  tunnel" once.
- The status shows the open to-do count, the tunnel off, and a judge's clock gap, each leading to where it is handled.
- `./test.sh` passes, with a chromedp test of the header at 1024 and 1600 px.

## Approach
The frame the other views fit into, so built first. A silent judge is not a status (`DESIGN.md`, Judges and devices is
a dashboard).

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
