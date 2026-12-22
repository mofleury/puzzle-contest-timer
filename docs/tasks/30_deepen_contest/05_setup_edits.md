Status: done; depends on: 30_deepen_contest/07_open_points; the setup edits with a rule are operations of Setup
Labels:

# 05: Setup edits as operations of the setup

**Goal:** the setup edits that carry a rule are operations of `contest.Setup`, used by the pages and the tests alike.

## Done when
- These are in `contest`: saving a team (new or existing, automatic number, a member given twice, fields left out),
  deleting a round with its teams, and refusing to delete a participant who is in a team.
- The rounds import deletes a round's teams through the same operation as the Setup page.
- Test fixtures build teams through the production operation, with a helper in a small `contesttest` package that adds
  the participants, then calls `SaveTeam`; `Setup.WithTeam`, which only tests call, is gone from
  production code.
- The rules are tested in `contest`; page tests remain for forms, drafts, notices and Undo.
- `saveTeam` checks its `next` address with the same local-path check as the other pages.
- Edits of one field with no rule stay in their handler.
- Participant and team names lose their extra spaces, typed or imported. Names already saved change only when edited or
  imported again. Round names stay as they are: the rounds import matches them with their spaces.
- Pages otherwise unchanged; `./test.sh` passes.

## Approach
- Today the edits are closures in `server/setuppages.go`, from `saveContest` to `deleteTeam`; `doSaveTeam` is the
  heaviest. `contest/roundsimport.go` has its own deletion of a round's teams.
- The operations: `SaveTeam`, `DeleteRound`, `DeleteParticipant`. The other edits, deleting a team included, stay in
  their handlers.
- `WithTeam` names a team of several after its members, which no page does; it is used in 8 test files.
- Refused drafts, notices and Undo stay in `server`.

## State
Done.

## Open questions

## Outcome
- `contest/setupedits.go`: `SaveTeam(TeamEdit)`, `DeleteRound`, `DeleteParticipant`, methods of `Setup` that give the
  next setup and leave the one they are called on as it is. `Store.ChangeSetup` still checks every setup. Tests beside.
- `contest/setup.go`: `CleanName`, the one rule for extra spaces, also behind `SameName` and the matching of the import.
- `contest/csvimport.go`: names in the file are cleaned, and so are the saved names of the participants and teams it
  finds. A team is listed as changed when what the preview shows of it changes, so a cleaned name always appears. A team
  that differs only by spaces keeps its members' order.
- `contest/roundsimport.go` deletes rounds through `DeleteRound`.
- `internal/contesttest`: `WithTeam(setup, number, roundID, names...)` for fixtures; `Setup.WithTeam` is gone.
- `server/setuppages.go` only reads forms, words notices and keeps drafts; `next` goes through `localPath`.
- `docs/design.md` (Contest model) has the rule on spaces.

Choices and differences from the sketch:
- `TeamEdit` takes the number as typed text, since empty (automatic) and unreadable (refused) are part of the rule; a nil
  number or round was left out.
- The deletions also give what they removed, which the notice names.
- `RoundIndex` and `ParticipantIndex` are public: the handlers that rename a round or participant use them too.
- `contesttest.WithTeam` panics instead of taking a `testing.T`, which several fixtures do not have.
- A saved participant name keeps its case when an import cleans it, as before.
- A refused team comes back with its name as typed, spaces included, as before.

For later subtasks:
- The import preview shows a cleaned name in full in its HTML, but a browser draws several spaces as one: such a line
  reads the same on both sides of the arrow. Left as it is, since no change of the page was planned.
