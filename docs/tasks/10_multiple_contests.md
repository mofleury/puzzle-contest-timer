Status: todo; depends on: 08_organizer_rework
Labels:

# 10: Multiple contests

**Goal:** the app keeps several contests (a practice contest, next year's contest) and the organizer opens one at a
time, without moving data folders by hand.

## Done when
- One folder per contest under the data folder (its `setup.json`, backups and `events.jsonl`); `config.json` stays
  shared.
- A page to create, open and delete a contest (deleting asks for confirmation, giving the contest's name).
- The judge page, the big screen and the judge API serve the open contest: URLs, QR codes and the fixed ngrok address
  unchanged. Phones switch contest through `08_organizer_rework/13_contest_id_on_phones`.
- `./test.sh` passes.

## Approach
Settled with the organizer (2026-12-20, in `08_organizer_rework/11_setup_details`): several contests kept, one open
at a time. Several contests running at once was set aside: the contest in every URL, a QR code per contest, judges
signed in to two contests on one phone, for a case a contest day does not need. Judges, sign-ins, the judge PIN and
the screen key are already per contest (in its event log). Until this is built, a practice contest is another data
folder.

## State
Not started.

## Open questions
- Moving an existing single data folder into the new layout, if a contest was run before this is built.

## Outcome
(filled when done)
