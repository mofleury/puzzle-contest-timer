Status: todo; depends on: 03_v1_build/03_rebuild_and_ranking
Labels: ready-for-agent

# 04: Flags and organizer decisions

**Goal:** the rebuild computes the six flags with their provisional rules and applies every organizer decision, latest wins.

## Done when
Rebuild tests:
- Each of the six flags (`dup`, `unknown`, `late`, `counted`, `hasFinish`, `early`) is raised by the facts it describes
  and ranks the item by its provisional rule; a count next to a late finish that is not accepted is not flagged.
- Each decision event acts as described and clears the flag it resolves: `finish_discarded`, `count_discarded`,
  `finish_restored`, `count_restored`, `finish_number_corrected`, `finish_time_corrected`, `item_accepted`,
  `finish_added`, `count_added`.
- An accepted late finish ranks after every finisher within the limit, and any count for the team is ignored.
- Latest wins per kind of decision on an item, by laptop time, whatever the order of the events in the log.
- A judge's cancel removes the finish whatever was decided about it before.
- Flags clear when the facts change: a start correction brings a late finish within the limit; `team_added` makes an
  unknown number known. A number correction onto a team that already finished raises `dup`.
- The state exposes, per item, its flag code and the values a judge's phone needs to word it (for example the number,
  the other judge and the time for `dup`).

## Approach
Read `CODING_CONVENTIONS.md` first.

Design: [Event log and flags](../../design.md#event-log-and-flags), especially the flag table and the ordering rules.

Flags are computed on every rebuild, never stored. Each decision carries the ID of the item it acts on, the laptop
time and an optional note.

## State
Built, uncommitted. `go vet ./...` and `go test -count=1 ./...` pass. Waiting for review. The start-correction case
is tested with a later `round_started`, since `round_start_corrected` comes with Contest setup (02): once both are
merged, switch that subtest of `TestFlagsClearOrAppearWhenTheFactsChange` to the correction event.

## Open questions
-

## Outcome
Built in `contest/decisions.go` (decision events) and `contest/flags.go` (flags and the shared assessment);
`contest/ranking.go` now ranks under the provisional rules; tests in `contest/flags_test.go`. Decisions taken are in
[DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md).

- Decision events (JSON keys): `finish_discarded`, `finish_restored`, `finish_number_corrected` (+ `number`),
  `finish_time_corrected` (+ `time`) carry `finish_id`; `count_discarded`, `count_restored` carry `count_id`;
  `item_accepted` carries `item_id`; all carry an optional `note`. `finish_added` (finish_id, number, time, note) and
  `count_added` (id, number, pieces, mode, note) store items like the judge kinds, with judge `contest.Organizer`
  (`"organizer"`); IDs are made by the caller.
- Their `apply` only stores into `State.Decisions[itemID]` (`ItemDecisions{Discarded, Number, Time, Accepted}`, each a
  `Decision[T]{Made, At, Note, Value}`): per kind, the latest by laptop time. Judge messages stay stored by ID.
- Derived over the whole state: `LiveFinishes(state)` (not cancelled, not discarded, with `CorrectedNumber` and
  `CorrectedTime` filled in; `Finish.Time()` = correction, else adjusted, else tap; `Finish.CurrentNumber()`),
  `LiveCounts(state)` (not discarded, by phone time).
- Flags (task 05's batch reply, task 09's flag list and CSV): `Flags(state) []Flag` (all open flags, by round, item time,
  item ID), `RoundFlags(state, roundID)` (`""` gives the unknown numbers), `FlagByItem(state) map[string]Flag`.
  `Flag{Code, Item ("finish"|"count"), ItemID, RoundID, Number, Judge, Time, Elapsed, TimeLimit, LimitEnd, Other}`,
  `Other` = `FlagOther{Item, ItemID, Judge, Time, Elapsed, Pieces, Mode}`: the item that counts instead (earlier
  finish for `dup`, counting finish for `hasFinish`, counting count for `counted`). Codes: `contest.FlagDup`,
  `FlagUnknown`, `FlagLate`, `FlagCounted`, `FlagHasFinish`, `FlagEarly`. `Judge` values are sign-in IDs (or
  `organizer`): the batch endpoint maps them to names.
- `Ranking(state, roundID)` (task 08's big screen, task 09's export): on-time finishers, then accepted late finishers
  (`RankedTeam.LateAccepted`), then counted non-finishers, then the unranked; flagged items follow their provisional
  rule. Flags and ranking read the round start only through `Round.Start()`, so 02's start correction plugs in.
