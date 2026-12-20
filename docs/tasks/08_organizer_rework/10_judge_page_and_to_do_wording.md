Status: done; depends on: none; "Numéro" on the judge page, "Comptage" and "PIN des juges" everywhere, the to-do words, no "élément", dates spelled out
Labels:

# 10: Judge page and to-do wording

**Goal:** the words judges and the organizer read on the contest day are settled with the organizer, in French and
English.

## Done when
- Each wording below has the organizer's choice, in French and English, written in this task's **Outcome** for the
  build tasks to apply, and any new term in `GLOSSARY.md`.

## Approach
A conversation with the organizer: needs the `grilling` skill (and `domain-modeling`, since the terms are glossary
terms). Judges are trained on the judge page's words, so changes there are deliberate.

Wordings (moved from `08_organizer_rework/05_in_round_redesign` and the L14 finding of
`08_organizer_rework/02_ux_review`):
- The judge page says "participant" for a team's number, though a participant is now a person (`GLOSSARY.md`):
  `judge.number_button` "Participant ›" and `judge.waiting_title` "En attente d'un participant ({n})" in
  `src/web/translations/fr.json`. Candidates: "Équipe ›" / "En attente d'une équipe ({n})", or "N° ›" / "En attente
  d'un numéro ({n})".
- The to-do tags and buttons of the prototype: "Ni arrivée ni décompte", "Décider…", "Ajouter…", the grouped line
  "Solo : 23 équipes encore à décompter", "Sans manche".
- L14: "Arrivée des juges" (judges join) reads as the judges' finish; "Heure du portable" (laptop time) reads as the
  phone's time in Swiss French; "écran géant" in the log vs "grand écran" elsewhere; "Code PIN" vs "PIN"; "élément" /
  "item" is not a glossary term; dates in ISO ("le 2027-03-14").

## State
Done.

## Open questions
-

## Outcome
The organizer's choices (2026-12-20), FR / EN. The build tasks apply them: the judge page's in
`08_organizer_rework/05_in_round_redesign/05_judge_page_wording`, the to-do's in `02_rounds_view`, L14 in each view
(`05_in_round_redesign/TASK.md`).

Judge page:
- `judge.number_button` "Numéro ›" / "Number ›"; `judge.waiting_title` "En attente d'un numéro ({n})" / "Waiting for
  a number ({n})". Why: the judge assigns a badge number ("Tapez le numéro du badge"); "Équipe" reads oddly for a
  solo, "N°" is cryptic on a button.

To-do list (rounds view):
- Tag of a team with no result: "À compter" / "To count" (was "Ni arrivée ni décompte"): expected work, not an error.
- Grouped line: "Solo : 23 équipes encore à compter" / "Solo: 23 teams still to count".
- Buttons: a flag line "Décider…" / "Decide…"; the grouped line "Voir les équipes" / "Show teams" (it unfolds, adds
  nothing itself); each unfolded team "Ajouter un comptage" and "Ajouter une arrivée" / "Add a count" and "Add a
  finish".
- Unknown numbers: tag and filter "Sans manche" / "No round", kept.

Everywhere (L14):
- "Arrivée des juges" / "Judges join" becomes "Connecter les juges" / "Sign judges in": "arrivée" means a finish.
- "Ordinateur" for the laptop, never "portable" (a phone in Swiss French): "Heure de l'ordinateur" / "Laptop time".
- "Grand écran" everywhere, never "écran géant": "Clé du grand écran créée".
- "PIN des juges" / "Judge PIN" as the term, judge page included; "PIN" alone where the context is clear ("PIN
  incorrect", "Nouveau PIN"); never "Code PIN". A deliberate change to a word judges see.
- "Comptage" for a count everywhere, never "décompte": judges are trained on "Comptage" and the organizer talks to
  them. Added to `GLOSSARY.md` (Count).
- No "élément" / "item": name the kind where it is known ("Historique de cette arrivée" / "de ce comptage",
  "Rétablir cette arrivée", log "Arrivée acceptée" / "Comptage accepté"); both where both are meant (judges table
  column "Arrivées et comptages" / "Finishes and counts", "Arrivée ou comptage inconnu" / "Unknown finish or count").
- Dates spelled out: "14 mars 2027" / "14 March 2027"; "le" only inside a sentence ("Démarrée à 10:02 le 14 mars
  2027"), not when the date stands alone (the contest title: "{name}, 14 mars 2027"). Inputs are
  `08_organizer_rework/12_date_fields_in_french`.
