Status: todo; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame, 08_organizer_rework/09_to_do_list_behaviour, 08_organizer_rework/10_judge_page_and_to_do_wording, 08_organizer_rework/12_date_fields_in_french
Labels:

# 02: Rounds view

**Goal:** the main view of the contest day: round cards above one to-do list for all rounds (`DESIGN.md`, The rounds
view is one to-do list).

## Done when
- Round cards: name, clock and stage, open to-do count; Start with a confirmation that says it cannot be undone (L5);
  Ranking after the start, in a side panel with Export, a flag mark on a row leading to its to-do line, history
  reached from the team's number, not links on every row (L7).
- The to-do list: every round's flags, the unknown numbers, and once a round's time limit is reached its teams with
  no result grouped in one line per round that unfolds; in the order of `DESIGN.md` (The rounds view is one to-do
  list): unknown numbers, then each round's flags oldest first, then its teams with no result; filter by round.
- Each line decides in place in its own panel with its own note; actions on the other item of a flag set apart;
  destructive actions look destructive (L8); add a count or a finish from a line or a team, the time preset to now
  (L11), without leaving the view; time fields as text, 24 h, as `08_organizer_rework/12_date_fields_in_french`
  decided (not `type="time"`, which shows AM/PM in an English browser).
- A decision that succeeds greys its line in place, saying what was decided, with Undo on the line, until the next
  refresh; one refused keeps what was typed and shows the error next to it (L1).
- The live refresh updates the list while a decision panel is open, keeping that line and what is typed in it (L9).
- Checked with 60+ teams in a round and 40 of them with neither a finish nor a count: the list stays workable, the
  flags still in view. Two running rounds workable at once (L2).
- The words of `08_organizer_rework/10_judge_page_and_to_do_wording`.
- `./test.sh` passes, with chromedp tests of start, deciding a flag, Undo, and adding a count.

## Approach
Replaces Live's flags, ranking, start, export and add by hand. Split again if large (cards and ranking, then the to-do
list).

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
