Status: done; depends on: none; the flow holds; Fix and Cancel split, judge page in French, keypad never moves, issues in a footer
Labels: wayfinder:prototype

# 14: Judge page flow prototype

## Question

Does the judge page's flow hold up under pressure? A clickable HTML mock on the organizer's phone (no server, fake
team list) of the tap, waiting list, number entry, own list and count screens from
[Offline judge design](06_offline_judge_design.md), tried on the difficult situations of the training in
[Test and rehearsal plan](11_test_and_rehearsal_plan.md): several teams finishing at once, a typo in a number (cancel,
the tap returns to the waiting list), a tap at the wrong moment (adjust the time, delete a waiting tap), a count at the
time limit, and "N not sent". What changes in the screens, and a first draft of the judge card.

## Outcome
Prototype: `prototypes/judge_flow/judge_flow_PROTOTYPE.html` on branch `prototype/judge-page-flow` (local only,
never merged): the judge page with a fake laptop and the eight training situations called out in real time. Its
`Judge` module is a pure reducer the build can lift. Tried by the organizer on their phone; screens checked in headless
Chrome at 360 px wide, in French. Details in the comments below.

The flow of [Offline judge design](06_offline_judge_design.md) holds under the training situations of
[Test and rehearsal plan](11_test_and_rehearsal_plan.md). What changes:

Flow:
- **Fix and Cancel** on each of the judge's own finishes. **Fix** opens the number pad on the finish, its number and
  time filled in; **Enregistrer** queues a cancel of the old finish and a new finish with the same judge tap time,
  together; ‹ Retour changes nothing. **Cancel** (Supprimer, two taps) is for a team that was not done: no tap comes
  back. No new message kind. Replaces "to fix a number, cancel: the tap goes back to the waiting list".
- A tap does **not** open the number pad (taps during a rush stay one tap each); the number pad has its own
  "+ TERMINÉ" for a tap while typing. After confirming, the pad **moves to the next waiting tap**, oldest first.
- A recount replaces the count on the phone (the laptop flags "already counted"); counts have no Fix or Cancel.
- Deleting a waiting tap and cancelling a finish ask for a second tap on the same button (3 s), never a dialog.

Screens (French first; English kept as a second language):
- Tabs **Terminé (n waiting)**, **Comptage**, **Ma liste**. Header: clock, judge name, "N non envoyés · Envoyer" or
  "Tout est envoyé ✓".
- On screen, "participant" stands for the team's number ("En attente d'un participant", "Participant ›"); the domain
  terms stay Team and Number. Big button **TERMINÉ**; **Corriger** / **Supprimer** (never "Annuler", read as closing
  a dialog).
- **The keypad never moves**: the name line above it has a fixed height ("?" for an unknown number); every warning
  sits below it, and while one shows the confirm key reads **Valider quand même**.
- **Issues in a footer** above the tabs, only when there is one, one line each: "⚠ Horloge décalée de 4 s : activez
  l'heure automatique", "📵 Ordinateur injoignable : tout est gardé ici". While it shows, the keys get shorter so
  Valider stays above it.
- Count screen: no intro line; placeholders say what to do ("Tapez le numéro", "Tapez les pièces posées/restantes").
- In Ma liste a flag runs full width under its item, Corriger / Supprimer on a line below.
- Flags come from the laptop as codes (`unknown`, `dup`, `late`, `early`, `hasFinish`, `counted`) with their values,
  worded on the phone in its language.

Judge card: a first draft in French and English is in the prototype (its simulator, "Judge card"), already using
Corriger / Supprimer; the rehearsal revises it.

Left for later (from the [UX_GUIDELINES.md](../../../UX_GUIDELINES.md) check): long names cut with "…", "rétablir"
as a button, the phone's time picker for "Saisir l'heure", empty states that say what to do, wording alternatives for
TERMINÉ / temps en attente / Supprimer.

## Comments
- 2026-12-20: Prototype built: `prototypes/judge_flow/judge_flow_PROTOTYPE.html` on branch `prototype/judge-page-flow`
  (commit `6c2f110`, local only, never merged). One file, no server, nothing stored. The judge page on top (Finish,
  waiting list, number pad with time adjust, Count, My list, "N not sent", clock and offline banners), a fake laptop
  that flags, and below a simulator: eight training situations called out in real time in a yellow bar, each with a
  check, network and clock controls, two flow options to compare (number pad right after a tap; go to the next
  waiting tap after confirming), the full state, and a first draft of the judge card. Proposed in the mock, not yet
  decided: cancelling a finish brings its tap back *with* its adjustment; counts are not cancelled, a recount replaces
  the count (flagged "already counted" on the laptop); delete and cancel ask for a second tap instead of a dialog.
  Waiting on the organizer's run on their phone.
- 2026-12-20: Run feedback: cancelling a finish opened the number pad, which felt like a new tap. Changed (commit `cff9a5f`): the tap only goes back to the waiting list, as [Offline judge design](06_offline_judge_design.md) says, with a message; the judge card says to give it the right number or delete it.
- 2026-12-20: Run feedback: cancel serves two intents. Split (commit `90f29b1`): **Fix** opens the number pad on the
  finish with its number and time filled in; **Save fix** queues a cancel of the old finish and a new finish with the
  same judge tap time, together; ‹ Back changes nothing, so no tap is left hanging. **Cancel** is for a team that was
  not done: the finish is cancelled and no tap comes back. No new message kind. (Amends the "to fix a number, cancel:
  the tap goes back to the waiting list" rule of [Offline judge design](06_offline_judge_design.md).)
- 2026-12-20: The contest's judge page will be in French. Translated (commit `658287a`): judge page, training calls
  and judge card, with an FR/EN switch; French is the default. On screen, "participant" replaces "number" (Participant
  ›, En attente d'un participant); the glossary keeps Team and Number. Big button TERMINÉ; Corriger / Supprimer
  (not "Annuler", which reads as closing a dialog). Flags come from the laptop as codes (unknown, dup, late, early,
  hasFinish, counted) worded on the phone. Checked at 360 px wide: French fits buttons, keypad and tabs; what broke
  was height, with both banners pushing Valider below the fold, in both languages: banners cut to one line each
  ("⚠ Horloge décalée de 4 s : activez l'heure automatique", "📵 Ordinateur injoignable : tout est gardé ici"),
  keypad tightened. Still tight: the Count screen with the "counting early" warning on a 680 px-high screen. In My
  list the flag now runs full width, Corriger / Supprimer on a line below.
- 2026-12-20: Run feedback: the keypad moved when warnings appeared. Changed (commit `7d654e9`): the name line above the
  pad has a fixed height (an unknown number shows "?"), every warning sits below the pad, and the confirm key reads
  "Valider quand même" whenever a warning shows, so the cue stays under the thumb even if the warning is below the
  fold. Measured at 360 px: the pad's top no longer moves on either screen.
- 2026-12-20: Checked against [UX_GUIDELINES.md](../../../UX_GUIDELINES.md) (the ux-review steps). Applied (commit
  `81834d6`): the clock and offline messages moved from the header to a **footer above the tabs** that appears only when
  there is an issue (a fixed status line was rejected: it costs space all the time); while it shows, the keys get
  shorter so Valider stays above it, and nothing above the keypad moves. The Count screen lost its intro line (Valider
  was below the fold at 680 px high). Count placeholders say what to do ("Tapez le numéro", "Tapez les pièces
  posées"). Kept as is: the 🗑 icon on waiting taps next to "Supprimer" buttons elsewhere (the icon fits tight rows).
  Left aside: long names cut with "…" (rare), "rétablir" as a link, the browser prompt for "Saisir l'heure", empty
  states saying what to do, the mixed-scope top row of the number screen, wording options for TERMINÉ / temps en
  attente / Supprimer.
