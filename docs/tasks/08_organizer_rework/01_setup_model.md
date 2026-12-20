Status: done; depends on: none; participants and teams with team names in a separate editable setup; teams of started rounds keep their number and round; CSV is the full list of teams, one row per participant
Labels:

# 01: Setup model

**Goal:** a settled model of the contest's setup and of how it is stored apart from the event log, written down before
any code.

## Done when
- `GLOSSARY.md` defines the setup's terms: participant (a person, who can be in several teams) and team, and how a
  team is entered in a round. "Participant" is currently on the team's _Avoid_ list, so that list changes too.
- The task's `DESIGN.md` records the decision: the setup is a separate, editable document; the event log holds only what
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
Done.

## Outcome
Settled in a grilling session with the organizer (2026-12-20):
- `GLOSSARY.md`: **Participant**, **Team name** and **Setup** added; **Team** and **Number** refined ("participant" is
  off the team's _Avoid_ list).
- `08_organizer_rework/DESIGN.md`: the setup is an editable document with a rolling backup
  and no history; the log keeps round starts, judges' items, decisions, sign-ins, the judge PIN and the screen key.
- `docs/design.md`, **Contest model** and its new **Setup and its edits** section: the model, the table of what can be
  edited before and after a round starts, the CSV format and import rules, badges; **Event log and flags** and the
  judge's contest data updated to match.

Decisions the later tasks rely on:
- Participants match by name, ignoring case and extra spaces; homonyms are told apart in the name. A participant is in
  at most one team per round.
- Teams can be added at any time; members and team name can be edited at any time, even while the round runs; number,
  round and deletion are locked once the round has started. Setup edits during a round must reach the phones (data
  version).
- Rounds: fully editable or deleted with their teams (confirmation with the count) before they start, only the name
  after. Participants: deleted only when in no team. Contest name and date: always editable.
- CSV `number, round, team name, participant`, one row per participant in a team; an import replaces the whole list of
  teams after a preview, refused as a whole on any violation; rounds are never created by an import; a headers-only
  export when there are no teams.
- The team name (else the participants' names) is shown everywhere; the results export has a team name and a
  participants column; badges show the number large, the team name and round small.
- No migration: the v1 setup events go away.

Found on the way: the judge page says "participant" for a team's number ("Participant ›", "En attente d'un
participant"), which now clashes with the glossary; added to `08_organizer_rework/05_in_round_redesign`.
