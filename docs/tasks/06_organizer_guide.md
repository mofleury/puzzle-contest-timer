Status: todo; depends on: none
Labels:

# 06: Organizer guide

**Goal:** Emi gets the app running on her own laptop and through a contest day from a guide written for her, without a
developer at hand.

## Done when
- She downloads the app for her laptop from a GitHub Release (Windows, macOS Intel and Apple Silicon, Linux,
  unsigned; the version shows in the organizer pages' footer).
- A guide (French first, English kept; a doc or a PDF she can keep) covers: downloading the app and the first start
  (Windows SmartScreen, or macOS Gatekeeper's "unidentified developer" and how to open it anyway); where the data
  folder and `config.json` live and how to back them up; the ngrok account and the tunnel setup page; the firewall
  prompt (Windows) or the incoming-connections prompt (macOS); setting up the contest, rounds, teams (CSV), badges;
  the day itself (start rounds, the judges' QR code, the big screen, flags, export); what to do when the tunnel fails
  (the switch to the local network) or the laptop restarts; keeping the laptop awake and on power.
- The Solo check's lessons are in it.

## From the design document
Moved here from `docs/design.md` (2026-12-21): the preparation and the day are this guide's subject.

Before the contest:
1. **Solo check**: the organizer alone with one Android phone, at home (done 2026-12-20, see **Solo check lessons**).
2. **Rehearsal**: 30 minutes with a helper on an iPhone, what one Android phone cannot show, and a dry run of the
   training (`07_rehearsal`). Outputs the judge card and the training script.
3. **Training** at the venue on the day, 15 minutes, in a practice contest, through the tunnel: it doubles as the
   go/no-go for the tunnel. Judges then sign in to the real contest; their phones delete the training's outbox.

The **judge card** (half a page, French and English) covers the training situations, "stay in this browser tab; if
closed, reopen the link or scan the QR code again", what "N not sent" means, and the three-step switch to the local
network:
1. Each judge checks the "N not sent" counter on the tunnel page.
2. If it is not zero, the judge reads those finishes from their own list and the organizer adds them by hand.
3. The judge scans the local network QR code.

On the day: keep the laptop on mains power with sleep turned off, keep a paper list, export CSV regularly and copy the
data folder to a USB stick during breaks.

## Solo check lessons
Carried over from the Solo check (task 03/12, deleted), done 2026-12-20 with the Windows build from `dist/windows`
and an Android phone. All eight steps passed: tunnel setup and the Windows firewall prompt (allow private networks),
joining by the tunnel QR code (ngrok's warning page once), airplane mode and an offline reload, the app stopped while
the phone was offline, the switch to the local network with the card's three steps, the big screen on both routes,
each of the six flags triggered and resolved, and a long unattended tunnel run (its duration and tunnel state history
were not written down).

One failure, not a bug in the app: at first the tunnel route showed the old prototype page, because the prototype's
service worker was still installed on the phone for the same ngrok domain. Clearing the domain's site data fixed it
(Chrome: Site settings → All sites → the domain → Delete & reset). Only phones that opened the prototype are
affected.

## Approach
The README's quick start is a five-minute English tour for strangers; this guide can start from its outline.
Written after the Solo check, from what actually happened there. The judge card and the training script are the
Rehearsal's outputs, not this guide's.

To check while writing, as it needs an ngrok account: that ngrok's endpoints page lists the account's address, as the
tunnel setup dialog says (the domains page is its fallback link).

## State
Not started.

## Open questions
- Settled 2026-12-21: macOS is supported (Emi's laptop is likely a Mac; `build.sh` builds it). Still open: whether
  the Solo check or the Rehearsal runs on a Mac too (firewall prompt, Gatekeeper, keeping it awake differ).

## Outcome
(filled when done)
