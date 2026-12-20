Status: todo; depends on: 08_organizer_rework/03_setup_storage, 08_organizer_rework/04_setup_tooling, 08_organizer_rework/05_in_round_redesign
Labels:

# 06: Prune the design document

**Goal:** `docs/design.md` holds only what the code cannot say, as briefly as possible, so it does not drift from the
implementation.

## Done when
- `docs/design.md` keeps only:
  - the problem the app solves, for whom, and the conditions it must survive (unreliable venue internet, volunteer
    judges on their own phones, about 200 teams);
  - the strategy and why: phones stamp and keep everything offline and resend safely; the laptop never refuses and
    flags instead; the event log for the running contest and the editable setup apart from it; the tunnel with the
    local network as backup;
  - constraints and rejected options not visible in the code (no install, no running cost, no npm; what is out of
    scope);
  - anything else the organizer confirms is worth keeping.
- What the code already says is gone: screen-by-screen behaviour, field lists, event kinds, flag tables, package
  tables, timings, test lists. Where a reader needs a pointer to the code, one line names the package or file.
- The decisions in `08_organizer_rework/DESIGN.md` that are still not obvious from the code are folded in, in a line
  each, or dropped.
- Links into `docs/design.md` from open tasks (`tasks.sh refs` does not see them: grep for `design.md`) and from
  `CLAUDE.md` still point at sections that exist. Links from done tasks may break, since those tasks get deleted.
- The organizer has read the result.

## Approach
Done last in the rework, so it prunes the final state. For each section: is this in the code, or would a reader of the
code wonder why? Keep only the second, in as few lines as possible.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
