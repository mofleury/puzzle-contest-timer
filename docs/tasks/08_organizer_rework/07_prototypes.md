Status: active; depends on: none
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
Rounds view settled with the organizer (2026-12-20): variant C, one to-do list (`DESIGN.md`, The rounds view is one
to-do list). Prototype: `prototypes/organizer_views/rounds_view_PROTOTYPE.html` on branch
`prototype/organizer-views`, three variants (`?variant=A|B|C`), fake data, French only, ticking clocks and in-memory
decisions with Undo; opening a line with `&open=f3,m12` in the URL is for screenshots. Next: the setup prototype, on
the same branch, inside C's header (contest, Manches / Juges et appareils / Journal / Préparation, status, FR/EN).

## Open questions
- Setup: one page with sections, or a page per thing (rounds, participants, teams)?

## Outcome
(filled when done)
