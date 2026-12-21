Status: todo; depends on: 08_organizer_rework
Labels:

# 14: A contest without the tunnel

**Goal:** the organizer can say a contest runs on the local network only, so the header's tunnel slot does not stay
red all day for a tunnel nobody wants.

## Done when
- A setting of the contest says whether it uses the tunnel (on by default); the organizer changes it on Setup's
  Contest and rounds tab, or from the tunnel tile of Judges and devices.
- Without the tunnel: the header's tunnel slot shows a neutral state ("Sans tunnel" / "No tunnel", grey) that still
  leads to the tunnel tile; the tunnel is not started; the judges' display and the big screen's codes offer only the
  local network.
- `./test.sh` passes, with a test of the header in both states.

## Approach
Raised by the organizer when reviewing `08_organizer_rework/DECISIONS_TO_REVIEW.md` (2026-12-21): the status slot is
always shown, red when the tunnel is off.

## State
Not started.

## Open questions
- Is it a setting of the contest (in the setup, travels with the data folder) or of the laptop (`config.json`, beside
  the tunnel's own settings)? Lean: the contest, since a practice contest at home and the real one may differ.
- Wording of the setting and the slot.

## Outcome
(filled when done)
