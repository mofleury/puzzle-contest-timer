Status: done; depends on: none; every open point settled, the subtasks run without the user
Labels: wayfinder:grilling

# 07: Open points, settled with the user

**Goal:** every decision the other subtasks need from the user is made and written down, so that an agent can carry each
of them out without asking.

## Done when
- Each question below, and each one it leads to, is answered by the user.
- The answers and their reasons are in `DESIGN.md` of this folder, or in the subtask when they concern only that one.
- The other subtasks have no open question left, and their **Done when** and **Approach** match the answers.
- New or sharpened terms are in `GLOSSARY.md`.
- The user has confirmed that the subtasks can run without them.

## Approach
A grilling session with the user, with the `grilling` and `domain-modeling` skills. Facts are looked up in the code, never
asked. Where an interface is in question, bring one or two sketches in Go or JavaScript to react to.

## Question
What the agents would otherwise have to ask or guess:

All subtasks:
- How they run: the order, one after the other or some in parallel, in this working tree or in others.
- What the user still sees: approval of each commit, or a review at the end; where the commits go.
- What an agent does when a decision here proves wrong: stop, or take the closest choice and note it.
- Which visible changes are accepted, bugs found on the way included.

Subtask 01, the finish or count as it now stands:
- Its name in the code and the glossary: "item" is used in the code but is not a glossary term.
- One type for finishes and counts, or two; what it holds; what becomes of `State.Finishes`, `Counts` and `Decisions`.

Subtask 02, decisions:
- The day of a finish added by hand (the proposal is in the subtask).
- The shape of a decision and of what undoes it; where IDs are made; whether the Store still records a decision that
  did not go through the rules; whether adding a finish or count and correcting a start go the same way.

Subtask 03, what is left to do:
- The name of the result and of its lines, and what a line holds.
- Whether the clock is handed to `server`, so that page tests choose the time too.

Subtask 04, the to-do list module:
- The cut between the module and `rounds.js`, and what to do if it does not come out simpler.
- Enter in a field without its own button: the same on the Rounds and Log pages, or different as now.

Subtask 05, setup edits:
- Which edits move, and what the tests use in place of `WithTeam`.
- Whether names imported from a CSV lose their double spaces, as typed names do.

Subtask 06, event kinds:
- Whether each kind states its facts itself, or one table lists them.
- What the log shows when a chain of corrections and the laptop times disagree.

## State
Done.

## Outcome
The answers are in `DESIGN.md`, the subtasks and `GLOSSARY.md` (Report). The user confirmed on 2026-12-22 that the
subtasks run without them. Found on the way: a typed time lands on the wrong day around midnight in three places
(subtask 02).
