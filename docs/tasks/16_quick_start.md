Status: todo; depends on: 15_release_workflow, 13_csv_format_review, 14_contest_without_tunnel
Labels:

# 16: Quick start and demo CSV

**Goal:** someone landing on the GitHub repository tries the app in about five minutes: download, start, import demo
teams, run a round, record a finish from a phone, see the big screen.

## Done when
- A `README.md` at the root: what the app is (one paragraph, a screenshot), then the quick start in English: download
  from the latest release, first start (SmartScreen / Gatekeeper's unsigned-app warning in two lines each), open the
  organizer page, import the demo CSV, start a round, join as a judge from a phone on the same Wi-Fi, record a
  finish, open the big screen, export. Then links to `docs/developer_setup.md` and the licence.
- The quick start runs without an ngrok account: the contest is set to run without the tunnel (task 14), and the
  tunnel is mentioned as the next step for real venues.
- A demo teams CSV (`docs/demo/teams.csv`, a few rounds, a dozen teams, some with several participants) in the
  format settled by task 13, downloadable from the README and shipped in each release zip.
- A test imports the demo CSV through `contest.PlanImport` without refusals, so a format change cannot silently
  break it.
- Someone who did not build the app follows the README on a fresh machine and gets to the big screen without help.

## Approach
The quick start is for strangers, in English, five minutes; the organizer guide (task 06) is for the organizer, in
French, the whole contest day. Write this one first: the guide can start from its outline. The release zip's contents
are task 15's: this task adds the demo CSV to them.

## State
Not started.

## Open questions
- Whether an in-app "load demo teams" action later replaces the download (new UI, both languages).
- Whether the README needs a French version.

## Outcome
(filled when done)
