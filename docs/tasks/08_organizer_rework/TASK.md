Status: active; depends on: 03_v1_build
Labels:

# 08: Organizer rework

**Goal:** the organizer sets up and runs a contest comfortably. The contest's setup (contest, participants, teams,
who plays in each round) lives in an editable store of its own with good tooling. The event log keeps only what
happens while rounds run. The contest-day views are organized by the organizer's jobs.

## Scope
- In: the setup model and its storage, the setup tooling (pages, CSV, badges), a UX review of the organizer views
  and the redesign of the in-round views it calls for.
- Not now: the judge page and the big screen, unless the setup change touches the data they receive.

## Settled with the organizer (2026-12-20)
- A participant can appear several times in a contest: in several teams, for different rounds.
- No migration: the app has never been used for a contest, so the setup events can simply go away.
- The setup can be edited while a round runs, within the rules of `docs/design.md` (Setup and its edits): a team can
  be added mid-round, to fix the setup in an emergency (2026-12-20; this line first said the opposite).

## Pivots
- 2026-12-20: 05 becomes a redesign of the in-round views (was: fixes), prototype first: the review found that
  Live mixes every job of the day, which no list of fixes solves.
- 2026-12-20: 04 and 05 split into subtasks; their open questions became decision tasks 09 to 12, so the decisions are
  taken before the builds that need them; 04 waits only on 05's shared frame, so the setup pages and the in-round views can be built in parallel.
- 2026-12-20: the Practice round is dropped (11): training runs in a practice contest. Switching contests could send
  a phone's old outbox to the new one, so 13 (contest ID on phones) is added; keeping several contests is
  `10_multiple_contests`, after 08.

## State
01 to 05 and 07 to 13 done. 06 active: `docs/design.md` pruned, the decisions of the former `DESIGN.md` folded into
it (Setup and its edits, Organizer views) and `DESIGN.md` removed; waits for the organizer to read the result.

## Outcome
(filled when done)
