Status: done; depends on: 01_first_functional_version/06_offline_judge_design; flags are computed, never stored; each organizer decision is its own event, ordered by laptop time; provisional rules rank flagged items until decided; item, team and full log views
Labels: wayfinder:grilling

# 10: Resolving flags

## Question

What can the organizer do with each kind of flag (number already finished, unknown number, finish past the time
limit, several counts for one team, count for a team with a finish, count before the time limit), which events record
those decisions, and how does the ranking treat a flagged finish or count until it is resolved? Also: does anything
depend on the order in which late events arrive, and how does the organizer view show finishes and counts that arrive
late, including the judges' clock gaps?

## Outcome
Terms are in GLOSSARY.md (Flag, Correction, Event).

Flags:
- A flag is computed each time the state is rebuilt from the event log, never stored: there is no "flag raised" or
  "flag resolved" event. It clears when the facts change (a start correction brings a late finish within the time
  limit, a team added makes a number known) or when the organizer records a decision about the flagged item.

Organizer decisions, each its own immutable event (no event carrying an aggregated or partial state):
- `finish_discarded`, `count_discarded`: the item stays in the log but no longer counts.
- `finish_restored`, `count_restored`: undo a discard.
- `finish_number_corrected`: moves a finish to another number.
- `finish_time_corrected`: as in [Where finish times are stamped](05_where_finishes_are_stamped.md).
- `item_accepted`: keeps a late finish or an early count as it is.
- `finish_added`, `count_added`: entered by hand by the organizer (paper list, a judge's word).
- `team_added`: a team registered on the day.
- Plus the existing `round_start_corrected`.
- Each carries the finish or count ID it acts on (where it has one), the laptop clock time at which it was made, and
  an optional free-text note.

Ordering:
- Judge messages: the rebuilt state does not depend on the order they arrived in. Ties break on phone time, then on
  the earliest finish; decisions point at IDs. A test rebuilds from shuffled orders of the same events and expects the
  same ranking.
- Organizer events: ordered by their laptop clock time, never by file position or filesystem timestamps (data may be
  copied and inspected later). For each kind of decision on an item, the latest wins: the latest number correction,
  the latest time correction, the latest of discard and restore.
- A judge's cancel always removes the finish, whatever the organizer decided about it before; those decisions stay in
  the history with no effect.

Each flag, its provisional rule (until decided) and the organizer's actions:
- **Number already finished**: the earliest finish time counts, the others are ignored. Discard one, or correct its
  number.
- **Unknown number**: in no ranking. Correct the number, add the team, or discard.
- **Finish past the time limit**: out of the ranking. Accept it (it then ranks as a finisher by time, after every
  finisher within the limit, and any count for the team is ignored), correct its time, or discard it (the team then
  needs a count).
- **Several counts for one team**: the latest by phone time counts. Discard the others, or add the organizer's own
  count.
- **Count for a team with a counting finish**: the finish counts, the count is ignored. Discard one of them. A count
  next to a late finish that is not accepted is the normal case and is not flagged.
- **Count before the time limit**: it counts, flagged, with no tolerance window. Accept or discard it.
- A correction can create a new flag (a number corrected onto a team that already finished); it is computed like any
  other.

Big screen: the provisional ranking, with no flag markers; it changes silently once the organizer decides.

Organizer page:
- A **flag list** per round, with the number of open flags in the page header. Each flag shows the item, the reason,
  the judge, the finish or count time, and its action buttons.
- A **recent activity** feed: each finish and count with its time and its arrival time; items arriving more than 30 s
  after they happened are marked "arrived late (+12 min)". The 30 s threshold is tuned at the rehearsal.
- A **judges** panel: name, last message time, latest clock gap (in red beyond 1 s), number of items.

Log inspection (read-only):
- **Item history**: every event touching one finish or count, in order, each with its time, who (judge or organizer),
  what changed (before → after) and which decision is current. Opened from a flag, a ranking row or the feed.
- **Team history**: the same for everything about one number; opened from a ranking row.
- **Full log**: every event, filterable by number, judge, round and event kind, each viewable as raw JSON. For
  analysis after the contest and debugging at the rehearsal.

CSV export: never blocked; it warns about open flags ("3 open flags") and adds a column marking flagged rows.
