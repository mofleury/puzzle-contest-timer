Status: done; depends on: none; several contests kept, one open, chosen from a menu under the header's name
Labels:

# 10: Multiple contests

**Goal:** the app keeps several contests (a practice contest, next year's contest) and the organizer opens one at a
time, without moving data folders by hand.

## Done when
- One folder per contest under the data folder (its `setup.json`, backups and `events.jsonl`); `config.json` stays
  shared.
- The contest's name in the organizer header opens a menu to open, create and delete a contest (deleting asks for
  the contest's name).
- The judge page, the big screen and the judge API serve the open contest: URLs, QR codes and the fixed ngrok address
  unchanged. Phones switch contest safely: they carry the contest ID (built in task 08).
- `./test.sh` passes.

## Approach
Settled with the organizer (2026-12-20, in the organizer rework's setup details, task 08): several contests kept, one open
at a time. Several contests running at once was set aside: the contest in every URL, a QR code per contest, judges
signed in to two contests on one phone, for a case a contest day does not need. Judges, sign-ins, the judge PIN and
the screen key are already per contest (in its event log). Until this is built, a practice contest is another data
folder.

**UI, chosen on a prototype (2026-12-21, branch `prototype/multiple-contests`):** a menu under the contest's name in
the header, like a workspace switcher. The other variants were a select with a manage dialog and a page of its own. The menu
takes little room in the header, and its arrow (▾) shows the name is something to click. The menu lists the contests
(✓ on the open one, date, rounds, teams, a "round running" badge), deletes inline and ends with a new contest form.
Kept from the prototype:
- Leaving a contest with a running round asks first: the judges' phones move to the other contest, lose what they
  had not sent and sign in again.
- After a switch, a notice says the judges' QR codes changed (the judge PIN is per contest).
- The open contest cannot be deleted; deleting another asks to type its name.
- Creating a contest opens it on Setup.

**Design (settled with the organizer, 2026-12-21):**
- Layout: `data/contests/<folder>/` per contest; `data/contests.json` names the open one, so a restart reopens it.
  The folder is named at creation from the contest's name plus a short random suffix (`entrainement-k3f9`) and never
  renamed: a folder copied to a USB stick stays recognizable.
- The judge PIN and the screen key stay per contest, as they are: nothing to build. After a switch, judges sign in
  again and a big screen through the tunnel needs the new link; neither is expected to stay open across contests.
- The judge page needs no change: the contest ID check (task 08) stays. Closing the tab does not clear the phone's
  storage, and the rehearsal and the contest use the same phones at the same address: an unsent rehearsal finish
  would otherwise be sent to the real contest, its number landing on a real team.
- One storage package for that layout (list, create, open, delete, current); it reuses `eventlog` and `setupfile` on
  the contest's folder. Creating saves a first setup, so the contest ID exists from the start.
- No "no contest open" state: the first launch creates an empty contest and opens it; the open contest cannot be
  deleted.
- Server: `Deps.Store` becomes a source of the current store; each handler takes it once per request, so a request
  never mixes two contests. Stores opened during a run stay open until shutdown: a judge batch in flight during a
  switch lands in its own contest's log.
- The setup Undo is per contest, so it can never apply one contest's setup to another.
- Stale organizer tabs: every admin form carries the contest ID, checked on the localhost router's POSTs; a form of
  another contest is refused with a notice. Without it, a tab left on contest A posting "delete team 12" after a
  switch would delete B's team 12.
- No migration of an existing single data folder: nobody has run a contest with the app yet.

## State
Done.

## Open questions
(none)

## Outcome
- `src/contests`: the storage of `data/contests/<folder>/` and `data/contests.json` (the open contest). The first
  launch makes an empty contest, so one is always open; stores stay open after a switch.
- `src/server`: handlers take the open contest's store once per request (`Deps.Contests`); the setup Undo is per
  contest; `contestmenu.go` and `contestmenu.js`: the menu, its routes (localhost only), the running-round dialog, the
  notice after a switch, the stale-tab overlay.
- Changed from the design: stale tabs are caught by the header status refresh (the open contest's ID), not by a
  contest field checked on every form: one place instead of 22 forms, at the cost of about 2 s after a switch.
- `docs/design.md`: one contest open at a time; judges sign in again after a switch.
