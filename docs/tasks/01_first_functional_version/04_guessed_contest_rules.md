Status: done; depends on: none; a contest has rounds, each with its own teams, start, time limit and piece total; finishers by time, then non-finishers by pieces placed
Labels: wayfinder:grilling

# 04: Guessed contest rules

## Question

Which contest rules does v1 assume? Time limit and what happens at it, piece counts for participants who do not finish, how ties are broken, categories, one mass start, number of judges and their phones. Fix the ranking rules from these guesses, and flag any guess with a critical impact on the design for the user to confirm with the organizer.

## Outcome
Guesses for v1, to adjust with the organizer later. Terms are in GLOSSARY.md (Contest, Round, Team, Time limit,
Pieces placed, Non-finisher).

Model:
- A **contest** is the whole day. It has a name and a date, nothing else.
- It holds one or more **rounds** (for example solo, pairs, teams of 4). Each round has one puzzle, its own piece
  total and time limit, its own teams, one mass start and its own ranking.
- The organizer starts each round separately. Rounds may overlap, and the big screen shows every running round's clock
  and ranking. (This replaces the inception document's single mass start and categories: there are no categories.)
- Every entrant is a **team** of one or more people, with one number and the people's names as free text. Team size
  is not modelled.
- A team belongs to exactly one round. A person in two rounds is in two teams with two numbers. Numbers are unique
  across the contest, so a number tells the judge's phone the round; the judge never picks a round.

Rules:
- At a round's time limit, judges record the count for each team that did not finish. The judge enters either the
  pieces placed or the pieces remaining, whichever is easier to count; the app derives the other from the piece total.
  What counts as placed is the organizer's rule, applied when counting.
- Ranking within a round: finishers by time, fastest first; then non-finishers by pieces placed, highest first. Equal
  values share a rank (1, 2, 2, 4). Times shown to the second. Teams with neither a time nor a count are listed last,
  unranked.
- A finish timed after its round's time limit is refused, unless the organizer adds it by hand. A finish made before
  the limit but received later (from an offline phone) is accepted: what counts is when the finish happened.
- No status for withdrawal or disqualification in v1: such a team has neither time nor count and is listed last.
- The big screen shows the live ranking throughout, adding non-finishers as their counts arrive.
- About 5 judges, mixed iPhone and Android, up to about 200 teams. Any judge can record any team; no zones.

To confirm with the organizer when convenient: the time limits and piece totals per round, whether rounds overlap,
and what counts as a placed piece. None blocks the design.

## Comments
- 2026-12-19: amended by [Where finish times are stamped](05_where_finishes_are_stamped.md): a finish past the time
  limit is no longer refused; it is accepted, left out of the ranking and flagged for the organizer to accept.
