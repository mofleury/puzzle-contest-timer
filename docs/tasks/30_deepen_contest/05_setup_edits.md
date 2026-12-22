Status: active; depends on: 30_deepen_contest/07_open_points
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
Not started.

## Open questions

## Outcome
(filled when done)
