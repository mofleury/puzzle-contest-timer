Status: todo; depends on: 08_organizer_rework/10_judge_page_and_to_do_wording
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
Not started.

## Open questions
-

## Outcome
(filled when done)
