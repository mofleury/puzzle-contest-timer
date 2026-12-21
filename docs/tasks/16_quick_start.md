Status: active; depends on: none
Labels:

# 16: Quick start and demo CSV

**Goal:** someone landing on the GitHub repository tries the app in about five minutes: download, start, import demo
teams, run a round, record a finish from a phone, see the big screen.

## Done when
- A `README.md` at the root: what the app is (one paragraph, a screenshot), then the quick start in English: download
  from the latest release, first start (SmartScreen / Gatekeeper's unsigned-app warning in two lines each), open the
  organizer page, import the demo rounds then teams CSV, start a round, join as a judge from a phone on the same
  Wi-Fi, record a finish, open the big screen, export. Then links to `docs/developer_setup.md` and the licence.
- The quick start runs without an ngrok account: the app runs without the tunnel by default, and the
  tunnel is mentioned as the next step for real venues.
- A demo rounds CSV (`docs/demo/rounds.csv`, `round;pieces;time limit (minutes)`, a few rounds) and teams CSV
  (`docs/demo/teams.csv`, `round;team name;participant`, a dozen teams, some with several participants, each of those
  with a team name), downloadable from the README and shipped in each release zip.
- A test imports the demo rounds then teams through the server's import routes (CSV parsing, then
  `contest.PlanRoundsImport` and `contest.PlanImport`) without refusals, so a format change cannot silently break them.
- Someone who did not build the app follows the README on a fresh machine and gets to the big screen without help.

## Approach
The quick start is for strangers, in English, five minutes; the organizer guide (task 06) is for the organizer, in
French, the whole contest day. Write this one first: the guide can start from its outline. The release zips are packed by
`release.sh` (the executable, `LICENSE`, `THIRD_PARTY_NOTICES.txt`): this task adds the demo CSVs to them.

## State
Done and released in v0.2.0 (its zips hold `demo/`): `docs/demo/rounds.csv` (Solo, Pairs, Teams) and `teams.csv` (12 teams), the test
`TestTheQuickStartDemoFilesImport` in `src/server/importrounds_test.go`, `release.sh` zipping `docs/demo` as `demo/`,
`README.md` with `docs/images/judge_phone.png` and `big_screen.png` (headless Chrome on the app running the demo data, the
phone signed in as a judge and recording two of the finishes).
Left: the fresh-machine check by someone who did not build the app, the macOS step included.

## Open questions
- Whether an in-app "load demo teams" action later replaces the download (new UI, both languages): not for now, a
  new task if wanted.
- Whether the README needs a French version: no, the organizer guide (task 06) is the French document.

## Outcome
(filled when done)
