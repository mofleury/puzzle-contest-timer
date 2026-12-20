Status: todo; depends on: none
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
Not started.

## Open questions
-

## Outcome
(filled when done)
