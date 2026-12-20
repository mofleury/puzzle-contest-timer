Status: active; depends on: none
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
Judges and devices prototype in progress.

## Open questions
- Judges and devices: arranged for the start of the day (steps), as a dashboard of statuses, or judges and devices
  side by side?
- Log: a filtered list of events, or a team's timeline as the main view?

## Outcome
(filled when done)
