Status: done; depends on: none; judges and devices: a dashboard (B); log: list and detail with a tab per round (C)
Labels:

# 08: Prototypes of the judges and devices view and the log

**Goal:** the layout of the two other in-round views settled with the organizer on throwaway prototypes, before
`08_organizer_rework/05_in_round_redesign` builds them: judges and devices, and the log.

## Done when
- A judges-and-devices prototype (`prototype` skill, UI branch, a few variants) is checked with the organizer: the
  tunnel up, reconnecting and off (with its setup), the local network, the judge PIN and its renewal, the judges' QR
  codes, judges with a clock gap, a silent one and one signed out, sign-out, the big screen on this laptop and on
  another device.
- A log prototype is checked the same way, with the way in that matters: from a number in a to-do line, the ranking or
  the team panel to that team's history; and the full log with its filters, newest first.
- Both sit in the shared header and the frame of `07_prototypes` (`DESIGN.md`), follow `UX_GUIDELINES.md`, in French.
- What the organizer settled is in `DESIGN.md` with the reasons; questions for the build go into 05.
- The prototypes are committed on branch `prototype/organizer-views`, named in this task's Outcome.

## Approach
Same as `08_organizer_rework/07_prototypes`: static HTML, fake data in memory. Start with judges and devices (the
start of the day and the place the header's status leads to). The review's findings L6, L12 to L15 and the
screenshots of today's pages (`02_ux_review`) are the starting point.

## State
Done.

## Open questions
-

## Outcome
Both prototypes checked with the organizer on 2026-12-20, on branch `prototype/organizer-views`, in
`prototypes/organizer_views/` (`?variant=A|B|C`):
- `judges_devices_PROTOTYPE.html`: steps of the day, dashboard, two columns. Picked: the dashboard (B), then one QR
  code at a time with a choice of route, routes in the same order everywhere, a colour per network.
- `log_PROTOTYPE.html`: one filtered list, team sheet, list and detail. Picked: list and detail (C), then a tab per
  round and the sender in a column of its own.

Decisions and reasons in `DESIGN.md` (Judges and devices is a dashboard; The log is a list with a detail panel, a tab
per round); questions for the build in `08_organizer_rework/05_in_round_redesign`. How the logs are split by round is
the organizer's coming task.
