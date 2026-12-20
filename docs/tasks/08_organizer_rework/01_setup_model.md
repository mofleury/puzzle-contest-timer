Status: todo; depends on: none
Labels:

# 01: Setup model

**Goal:** a settled model of the contest's setup and of how it is stored apart from the event log, written down before
any code.

## Done when
- `GLOSSARY.md` defines the setup's terms: participant (a person, who can be in several teams) and team, and how a
  team is entered in a round. "Participant" is currently on the team's _Avoid_ list, so that list changes too.
- An ADR in `docs/` records the decision: the setup is a separate, editable document; the event log holds only what
  happens in rounds (starts, finishes, counts, corrections, judges). It also says what replaces "the state is
  everything its events say": state = setup + events.
- The rules for edits are written down:
  - when an edit is allowed: no round running; what about a round that has already finished?
  - what happens when an edit would contradict the log: a team that has finishes is removed, a number judges have
    already used is changed, a team moves to another round. Refused, or turned into a flag?
- It is decided whether setup changes leave a trace (an audit file, or nothing).
- `docs/design.md` is updated to match (the contest section, the event log section, the contest data the phones
  receive and its version).

## Approach
A grilling session with the organizer (`grilling`, `domain-modeling` skills). Read `docs/design.md`, the event kinds in
`src/contest/events.go` and the CSV import in `src/server/importcsv.go` first.

## State
Not started.

## Open questions
- Is the number a team's or a participant's? The badge carries it, and a participant in two rounds may want one badge.
- Is the CSV (spreadsheet round trip) the organizer's main tool, with the pages for small fixes, or the reverse?
- Which events still refer to the setup, and by what: the team's number, a round ID, a participant ID?

## Outcome
(filled when done)
