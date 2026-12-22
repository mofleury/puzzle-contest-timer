Status: done; depends on: none; phones stamp finishes on the laptop's clock, and a time possibly corrected with a wrong gap is flagged
Labels:

# 39: The judges' clock gap is corrected automatically

**Goal:** a phone whose clock is ahead or behind still gives right finish times, and nobody has a clock to set. Asked
after the first demo to Emi: what to do about a gap, and what "-1 s" meant, was confusing.

## Done when
- The judge page shows the laptop's time and stamps finishes with it, whatever the phone's own clock says; a time the
  judge adjusts or types is on that clock too.
- A finish made offline is corrected with the last gap measured.
- The log keeps, for each finish, the phone's own time and the gap applied. Finishes logged before this change keep their
  times.
- The judge page no longer asks to turn on automatic date and time for a gap that is corrected.
- Judges and devices says the gap in words, "phone 1 s behind, corrected", never as a signed number; the header raises no
  alert for it.
- A gap over 1 minute, or one that moved by more than 1 s between two measures, is pointed out to the organizer. Below
  that, neither the judge page nor the header warns.
- A finish possibly stamped with a wrong gap (the phone's clock changed while offline) gets a new flag, "uncertain time":
  it still counts in the ranking, and the organizer accepts it, corrects its time or discards it from the to-do list.

Covered by tests, a phone ahead, a phone behind and a clock changed while offline included; `./test.sh` passes.

## Approach
- The gap is already measured on every reply (`clockGap` in `src/web/static/judge/judge.js`): phone minus laptop, so
  negative means the phone is behind. It is sent with each finish (`clock_gap_ms`) and nothing applies it.
- Correct each tap with the gap known at the tap, once: a later measure does not move a time already shown to the judge.
- The measure is off by up to half the round trip: a slow reply should not replace a better measure.
- A clock changed while the page is open shows as `Date.now()` and `performance.now()` drifting apart. Changed while the
  page is closed and offline, it shows only at the next contact, as a gap unlike the one applied.
- This reverses "No clock offset is applied" in `docs/design.md`, **Timing**: update it with the reason, and
  `GLOSSARY.md`, **Judge tap time** ("the judge's phone clock").
- Best done before `07_rehearsal`.

## State
Done 2026-12-22.

## Open questions
None. The thresholds and the flag were settled with the user on 2026-12-22.

## Outcome
- The phone stamps each tap once with the gap it knows, and measures the gap again before sending the finish (an empty
  batch, when no reply came since the tap). Two gaps more than 1 s apart, beyond their errors, give the flag.
- Logged with each finish: `phone_tap_time`, whose absence means a finish of the old kind, `clock_gap_error_ms` and
  `next_clock_gap`, beside `clock_gap_ms`.
- Counts are stamped on the laptop's clock too, with nothing more logged and no flag.
- `performance.now()` is used only to time round trips: it may stop while a phone sleeps, so it cannot tell a clock change.
- A judge's row does not call an uncertain time "flagged": it says the finish is received and the organizer checks it.
- Left out: a phone set to another time zone shows and reads times of day in its own zone, as before.
