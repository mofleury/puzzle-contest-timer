Status: done; depends on: none; the first start makes a contest named "Puzzle contest", the unnamed state is gone
Labels:

# 21: Default contest name

**Goal:** a contest always has a name, so the organizer can import rounds and teams on the first start without
naming the contest first.

## Done when
- At first start, the first contest gets a default name through the same path as a typed one, so its big screen key
  and judges' PIN exist at once; the Contest tab shows it, ready to rename.
- Naming a contest empty stays refused.
- The unnamed state is gone: the `no_contest` checks in `src/server` (imports, rounds, participants, judge sign-in),
  the `HasContest` branches of `setup.html`, `rounds.html` and `judges.html`, their texts in both languages and their
  tests.
- `./test.sh` passes, with a test that a first start opens a named contest with its screen key and PIN.

## Approach
Today `contests.Open` creates the first contest with `Create("")`; a name typed on the Contest tab goes through
`saveContestOn` (`src/server/setuppages.go`), which also logs the screen key and the PIN. A contest made from the
contest menu always has a name, so the first start is the only unnamed case. Proposed default: a fixed English name,
"Puzzle contest" (organizer to confirm): at first start no page has told the language, and naming it when the first
page opens would keep the unnamed state alive until then.

## State
Done; the organizer tried it.

## Open questions
-

## Outcome
- `contest.Store.Found` (`src/contest/found.go`) gives a contest its screen key, judges' PIN and name; the key and PIN
  generators moved there from the server. `contests.Create` and `contests.Open` (on the open contest) call it;
  `contests.DefaultName` is "Puzzle contest"; `Create("")` is refused.
- The setup rules refuse an empty contest name always. The server, templates and translations lost the unnamed case
  (`no_contest`, `HasContest`, `contests.unnamed`, `admin.title`, `setup.saved.contest_created`).
- Tests now read the contest's own screen key (`screenKeyOf`): a `ScreenKeyCreated` recorded later is ignored, the
  first key stays. A fresh contest's log starts with the key and PIN events.
- The rule is in `docs/design.md`.
