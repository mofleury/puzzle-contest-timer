Status: todo; depends on: none
Labels:

# 17: Judge clears the phone

**Goal:** a judge can clear the records their phone keeps (waiting taps, sent and unsent finishes, cancels and
counts), for example before joining a new contest, so the old records no longer show or get sent.

## Done when
- The judge page has a clear action, folded away from the frequent actions (UX guidelines: advanced tools stay
  folded), in English and French.
- It says how many records will be cleared, and how many of them are not sent yet, before clearing them. Records not
  sent yet need an explicit confirmation, because they exist nowhere else.
- After it, the phone shows no records and sends nothing old; the sign-in, the language and the clock gap stay.
- The clearing is saved on the phone before it is shown as done (like every judge action, `store.js`).
- `./test.sh` passes.

## Approach
Already there: when the laptop's contest ID differs from the one the phone's records belong to, the phone deletes
them on its own and says how many (`contest_seen` in `src/web/static/judge/judge.js`, `seeContest` in `app.js`,
task 08). This task adds the manual version of that reset: a new action in the judge reducer that keeps the clock gap
and the contest ID, like `contest_seen` does.

## State
Not started.

## Open questions
- When is the automatic reset not enough? Candidates: the same contest started over or reused for a practice run
  (same contest ID), a phone lent to another judge, clearing before the laptop is reachable.
- Does clearing also sign the judge out, or keep the sign-in?
- Is the action anywhere outside the judge's own phone (the organizer clearing a judge from the judges page)? Probably
  not: the laptop already holds its own copy of what was sent.

## Outcome
(filled when done)
