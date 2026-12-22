# Puzzle contest timing

Timing and ranking of a jigsaw puzzle contest: one shared clock, judges recording finishes, a live ranking.

## Language

### The contest

**Contest**:
The whole puzzle day, made up of one or more rounds.
_Avoid_: Event, competition, race

**Round**:
One puzzle competition within a contest: one puzzle, its teams, one start, a time limit and its own ranking.
_Avoid_: Race, heat, category, session

**Team**:
One or more participants solving one round's puzzle together, identified by their number; a solo entrant is a team of
one. The same people in another round are another team.
_Avoid_: Entrant, competitor, player

**Team name**:
The name a team is shown by, unique within its round; a team of one may have none and is shown by its participant's
name.
_Avoid_: Label, nickname

**Participant**:
A person taking part in the contest, known by name; they can be in several teams, one per round they play.
_Avoid_: Person, player, competitor, entrant

**Setup**:
The contest's name, its rounds, participants and teams, as the organizer prepares and edits them.
_Avoid_: Configuration, frame, registration

**Number**:
The short number that identifies a team (never a participant), unique within the contest and printed on its badge.
_Avoid_: Bib, ID, code

**Badge**:
The printed card showing a team's number, large, with its team name, its participants' names and its round.
_Avoid_: Bib, tag

### People

**Organizer**:
The person who runs the contest on the laptop: sets it up, starts the clock, fixes mistakes, exports results.
_Avoid_: Admin (except for the screens), host

**Judge**:
A helper who checks that a team's puzzle is complete and records the finish on their own phone.
_Avoid_: Timekeeper, scanner, marshal

**Judge PIN**:
The shared code of a contest that a judge enters, with their own name, to sign in.
_Avoid_: Password, event PIN, access code

### Reaching the laptop

**Tunnel**:
The public HTTPS address through which judges' phones reach the laptop over the internet; the main route when the
app uses it (a setting, off by default).
_Avoid_: Public URL, ngrok link

**Local network**:
The backup route: judges' phones reach the laptop directly over a Wi-Fi they share with it, without the internet.
_Avoid_: LAN mode, offline mode, hotspot

**Big screen**:
The display showing everyone in the room the time left in each running round, and the ranking of each round over, on the laptop's second screen or on another device.
_Avoid_: Leaderboard, display, projector view

### Timing

**Finish**:
The moment a judge taps Finish for a team whose puzzle is complete; the team's number is assigned afterwards.
_Avoid_: Scan, completion, result

**Judge tap time**:
The moment the judge taps Finish, on the laptop's clock: the phone's own time corrected, once, with the clock gap known at the tap; it never changes. Finishes recorded before phones corrected their times keep the phone's own time.
_Avoid_: Scan time, phone time, raw time

**Clock gap**:
How far a phone's clock is from the laptop's, said in words: phone ahead, or phone behind. In French: écart d'horloge.
_Avoid_: Offset, drift, a signed number

**Uncertain time**:
The finish time of a phone whose clock gap changed around the tap, so that it may have been corrected with the wrong one; it counts until the organizer decides. In French: heure incertaine.
_Avoid_: Wrong time, suspicious time

**Finish time**:
The time a finish counts with: the organizer's correction if any, else the time the judge adjusted before confirming, else the judge tap time.
_Avoid_: Result, end time

**Ranking**:
The order of the teams in a round: finishers by time, then non-finishers by pieces placed.
_Avoid_: Leaderboard, results table

**Time limit**:
The duration a round's teams have to solve the puzzle, counted from the round's start.
_Avoid_: Cut-off, deadline

**Pieces placed**:
How many pieces a non-finisher has put in place when the time limit is reached.
_Avoid_: Score, progress

**Non-finisher**:
A team that did not finish within the time limit and is ranked by pieces placed.
_Avoid_: DNF, unfinished team

**Count**:
What a judge records for a non-finisher at the time limit: the pieces placed, or the pieces remaining, whichever was easier to count. In French: comptage.
_Avoid_: Score, tally; in French, décompte

**Report**:
A finish or a count, when what is said holds for both, whoever recorded it and whether or not it still counts.
_Avoid_: Item, entry, record, result

**Flag**:
A mark on a report that needs the organizer's decision, such as a number already finished, a finish past the time limit or an uncertain time; flagged reports are kept, never refused.
_Avoid_: Error, rejection, warning

**Correction**:
An organizer's decision about a finish, a count or a round's start, such as discarding a duplicate or fixing a number, recorded as an event of its own; the original stays in the log.
_Avoid_: Edit, override, fix

**Version**:
A finish as its last time or number correction left it, or as first recorded; an acceptance covers one version only. A count has a single version.
_Avoid_: Revision, state

**Event**:
Something that happened during a contest and was recorded, such as a round's start or a finish; the contest's state is everything its events say.
_Avoid_: Log entry, record, fact
