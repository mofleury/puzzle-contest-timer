Status: todo; depends on: none
Labels: ready-for-human

# 07: Rehearsal

**Goal:** 30 minutes with Emi on an iPhone (maybe one more helper): what one Android phone cannot show, plus a dry run of the judge training.

## Done when
- First 15 min: a dry run of the training with Emi as the trainee, practice badges in a practice contest (another data
  folder) and the judge card. Times the training and tests the card on someone who did not design it. Situations:
  1. Scan the QR code, sign in.
  2. One plain finish.
  3. Several teams finishing at once: tap, tap, tap, then give each waiting tap its number.
  4. A typo in a number: **Corriger**. A team found not done: **Supprimer**.
  5. Tapped late: adjust the time before confirming. Tapped by mistake: delete the waiting tap.
  6. A count at the time limit, with the placed/remaining toggle.
  7. 30 s of airplane mode: "1 non envoyé ↻", then tap it to send.
  8. Leave one finish unsent, switch the laptop to the real contest, sign in again: the phone says the training's
     messages are deleted, and nothing reaches the real contest.
- Next 15 min, on the iPhone:
  1. Join by QR code in Safari through the tunnel: warning page once, then signed in.
  2. Airplane mode, 2 finishes, close the tab, reopen the URL offline: signed in, "2 non envoyés"; back online, sent.
     Lock the phone once during the outage.
  3. The app stopped while the iPhone is offline: a reload shows the cached page, never ngrok's error page.
  4. Two phones record the same number: **number already finished** on the second phone and in the flag list. Two
     phones count one team: **several counts**.
  5. Everyone switches to the local network with the card's three steps.
- Passes when every step works on the iPhone and the card needs no explanation beyond itself. A failure becomes a task
  before the contest; if Safari fails on the tunnel, iPhone judges go straight to the local network on the day.
- Outputs, committed: the revised **judge card** (half a page, French and English) and the **training script** for the
  venue (15 min, in a practice contest, through the tunnel; it doubles as the go/no-go for the tunnel).
- The "arrived late" threshold (30 s) checked against what the rehearsal shows.

## Approach
Human task. Plan: `06_organizer_guide` (From the design document).

The judge card's first draft (French and English) is in the judge page flow prototype: branch
`prototype/judge-page-flow`, commit `81834d6`, the simulator's "Judge card" section. The card covers the training
situations, "stay in this browser tab; if closed, reopen the link or scan the QR code again", what "N non envoyés"
means, and the three-step switch to the local network.

To look at on the iPhone, as the UX review (2026-12-22) used Chrome only: the judge page's layout in Safari, its clock
warning and its signed-out screen. Known: at 360×640 with two issue lines (clock off and laptop unreachable), the footer
covers the lower 15 px of the number screen's last row of keys.

## State
Not started. Waits until the organizer is satisfied with the app: the storage, participant management and
organizer UX work was the organizer rework (task 08, done). Before starting: if the iPhone ever opened the tunnel prototype, delete the ngrok domain's website data
(Settings → Safari → Advanced → Website Data). The prototype's service worker otherwise shows the old prototype page in
place of the judge page (found in the Solo check, see `06_organizer_guide`).

## Open questions
- Contest rules are still guesses to confirm with Emi: time limits and piece totals per round, whether rounds
  overlap, what counts as a placed piece.

## Outcome
(filled when done)
