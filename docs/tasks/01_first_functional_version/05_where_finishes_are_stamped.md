Status: done; depends on: 01_first_functional_version/03_offline_storage_on_phones; the judge's phone clock stamps every finish, the judge may adjust it before confirming, the organizer corrects starts and finishes
Labels: wayfinder:grilling

# 05: Where finish times are stamped

## Question

Is a finish's time stamped by the laptop when the request arrives, or by the phone at the tap, corrected by a clock offset measured against the laptop? Decide the time source, the accuracy accepted, and whether the judge can adjust a time before confirming.

## Outcome
Terms are in GLOSSARY.md (Finish, Judge tap time, Finish time).

Time source:
- The judge's phone clock stamps every finish at the tap, online or offline, through the same path. No offset is
  measured to correct it.
- Accuracy accepted: ±1 s. Times are shown to the second; anything finer is meaningless for this contest.

Clock check (a warning, not a correction):
- Every laptop reply carries the laptop's time. The phone compares it with its own clock, allowing for half the round
  trip. Over 1 s apart, the judge view shows a lasting banner asking the judge to turn on automatic date and time.
- Each finish carries the gap measured at that moment, and the organizer view shows the gap per judge, so the
  organizer knows whose times to check.

Judge adjustment:
- Before confirming only, the judge may adjust the time: −5 s / −1 s / +1 s buttons, or typing a time of day. Once
  confirmed, only the organizer changes it.
- The phone sends the judge tap time and, if adjusted, the adjusted time.

Which time counts (the finish time): the organizer's correction if any, else the judge's adjusted time, else the judge
tap time. Every value stays in the event log; the organizer view shows the judge tap time next to any adjusted or
corrected time.

Round start: stamped by the laptop when the organizer presses Start. The organizer can correct it with a new event
(for example `round_start_corrected`, with the new time and a note), never an edit. The round's elapsed times, clock
and time limit are recomputed from the corrected start.

Time limit (amends [Guessed contest rules](04_guessed_contest_rules.md)): since times can move after the fact (judge
adjustment, start correction, a phone clock that is off), the laptop accepts and logs every finish. A finish past its
round's time limit is left out of the ranking and flagged in the organizer view, for the organizer to accept.
