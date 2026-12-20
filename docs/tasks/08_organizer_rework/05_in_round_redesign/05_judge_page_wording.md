Status: done; depends on: 08_organizer_rework/10_judge_page_and_to_do_wording; judge page says Numéro / Number and PIN des juges, no participant, no Code PIN
Labels:

# 05: Judge page wording

**Goal:** the judge page no longer says "participant" for a team's number: a participant is now a person
(`GLOSSARY.md`).

## Done when
- `judge.number_button`, `judge.waiting_title` and any other judge string naming a team's number as a participant use
  the words of `08_organizer_rework/10_judge_page_and_to_do_wording`, in French and English.
- The judge page says "PIN des juges" / "PIN", never "Code PIN" (same task's Outcome).
- `docs/design.md` (Judge page and offline, Screens) and the judge page tests follow.
- `./test.sh` passes.

## Approach
Translations only (`src/web/translations/`); grep the judge page's strings and tests for "participant" and "Code PIN".

## State
Done.

## Open questions
-

## Outcome
Four judge strings changed (`judge.number_button`, `judge.waiting_title`, `judge.signin_pin`, `judge.signin_wrong_pin`, FR and EN where they named participant or Code PIN); the browser test and `docs/design.md` (Screens) follow.
