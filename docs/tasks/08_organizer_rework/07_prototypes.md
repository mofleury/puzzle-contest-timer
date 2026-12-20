Status: todo; depends on: none
Labels:

# 07: Prototypes of the rounds view and the setup pages

**Goal:** the layout of the redesigned organizer views settled with the organizer on throwaway prototypes, before any
build: the rounds view for `08_organizer_rework/05_in_round_redesign`, the setup pages for
`08_organizer_rework/04_setup_tooling`.

## Done when
- A rounds-view prototype (`prototype` skill, UI branch: a few radically different variants, switchable) is checked
  with the organizer, with two rounds running in parallel, one not started and one past its time limit, flags of each
  kind, unknown numbers, and teams with neither a finish nor a count.
- A setup prototype of the editing flow is checked the same way: contest, rounds, participants, teams and their
  rounds, the CSV import with its preview, badges; with a long setup (100+ teams) and long names, in French.
- Both use the shared header of `DESIGN.md` (In-round views by job) and follow `UX_GUIDELINES.md`.
- What the organizer settled is written in `DESIGN.md`, with the reasons; questions left for the builds go into 04
  and 05.
- Each prototype is committed on a throwaway branch, out of master, and the branch named in this task's Outcome.

## Approach
Static HTML with fake data in memory is enough: no storage, no server logic (the prototype skill's rules). Start with
the rounds view: it sets the header and the frame the setup pages fit into. The review's findings
(`08_organizer_rework/02_ux_review`, Outcome) and screenshots of today's pages are the starting point.

## State
Not started.

## Open questions
- Rounds view: two running rounds side by side, or tabs that each show their state and open flags?
- Rounds view: how much ranking, since the big screen shows it: the top few, or the full list folded?
- Rounds view: where unknown-number flags (no round) go: in every running round's to-do, or a place of their own?
- Setup: one page with sections, or a page per thing (rounds, participants, teams)?

## Outcome
(filled when done)
