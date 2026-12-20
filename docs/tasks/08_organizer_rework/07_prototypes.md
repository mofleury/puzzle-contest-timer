Status: done; depends on: none; rounds view: one to-do list (variant C); setup: a page per thing (variant B)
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
Done.

## Open questions
-

## Outcome
Both prototypes checked with the organizer on 2026-12-20, on branch `prototype/organizer-views`, in
`prototypes/organizer_views/` (single HTML files, fake data, French, `?variant=A|B|C`):
- `rounds_view_PROTOTYPE.html`: columns, tabs, one to-do list. Picked: one to-do list (C). What matters during a
  round is stepping in when something needs the organizer; a live feed of judges' messages was considered and not
  wanted.
- `setup_PROTOTYPE.html`: one page with sections, a page per thing, by round. Picked: a page per thing (B), with
  participants added in their own tab (the last commit on the branch).

The decisions and their reasons are in `DESIGN.md` (The rounds view is one to-do list; The setup is a page per
thing). Questions for the builds are in `08_organizer_rework/05_in_round_redesign` and
`08_organizer_rework/04_setup_tooling` (Open questions). Not checked on the prototypes: widths below 1024 px, the
English UI, a French browser's date fields.
