Status: done; depends on: none; docs/design.md states the current design by area, docs/inception.md deleted
Labels:

# 02: Replace the inception document

**Goal:** replace `docs/inception.md` with a clean document describing the project as decided, with no history of
earlier choices.

## Done when
- A new document states the current design: what the app does, who uses it, the stack, the tunnel, offline judges,
  timing and the data, taken from the decisions of [First functional version](01_first_functional_version/TASK.md).
- `docs/inception.md` is deleted, and links to it (the map's Notes, other docs) point to the new document or are
  removed.
- Superseded choices (React, HTTPS optional, a shared PIN, etc.) appear nowhere, not even as history; git keeps that.

## Approach
Written once the map is done, from its tickets' outcomes, before the map is deleted.

## State
Done.

## Open questions
-

## Outcome
`docs/design.md` states the design as decided by the map's tickets, organized by area: goal and users, contest
model, timing, event log and flags, judge page and offline, listeners and access, tunnel, front-end stack, tests and
rehearsal. It has no history. `docs/inception.md` is deleted. The map's Notes and the v1 build spec link to the
design document. Closed before the map ended, at the user's request: the design comes from the map's resolved
tickets.
