Status: todo; depends on: 04_move_sources_to_src, 03_v1_build/12_solo_check, 08_organizer_rework
Labels:

# 06: Organizer guide

**Goal:** Emi gets the app running on her own laptop and through a contest day from a guide written for her, without a
developer at hand.

## Done when
- A release build for her laptop exists (Windows, and macOS Intel and Apple Silicon if her laptop is a Mac), made by
  one documented command, unsigned.
- A guide (French first, English kept; a doc or a PDF she can keep) covers: downloading the app and the first start
  (Windows SmartScreen, or macOS Gatekeeper's "unidentified developer" and how to open it anyway); where the data
  folder and `config.json` live and how to back them up; the ngrok account and the tunnel setup page; the firewall
  prompt (Windows) or the incoming-connections prompt (macOS); setting up the contest, rounds, teams (CSV), badges;
  the day itself (start rounds, the judges' QR code, the big screen, flags, export); what to do when the tunnel fails
  (the switch to the local network) or the laptop restarts; keeping the laptop awake and on power.
- The Solo check's lessons are in it.

## Approach
Written after the Solo check, from what actually happened there. The judge card and the training script are the
Rehearsal's outputs, not this guide's.

## State
Not started.

## Open questions
- Is Emi's laptop a Mac? If so, the v1 decision "runs on the organizer's Windows laptop only" changes: macOS builds
  (cross-compiled, pure Go so no extra toolchain), and ideally the Solo check or the Rehearsal run on a Mac too
  (firewall prompt, Gatekeeper, keeping it awake differ).

## Outcome
(filled when done)
