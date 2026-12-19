# Puzzle Contest Timing App — Product Description

> Inception document. Imported on 2026-12-19 from the Claude Docs original (https://claude.ai/artifact/VBa7vYqtU2fBaFQz8HNQMF), revision 106. Suggestions still pending in the original are not included.

2026-12-19 · @Marc-Olivier

## Context and goal

The app times a jigsaw puzzle contest in Delémont: organizers start one shared clock, judges record each finish on their phone by tapping a button and entering the participant’s number, and the ranking updates live on a big screen.

- **Organizer**: Emi, who runs the contest. She asked for a QR-based timing system and had looked at Flash Chrono (paid) and a Google Forms workaround.
- **Problem**: off-the-shelf race-timing apps (Webscorer, Run Lap Tap) come close but are built for running races. Google Forms records submission time rather than scan time and is slow for judges.
- **Goal**: a single executable that the organizer double-clicks on any laptop (Windows, macOS or Linux). It serves the web app and opens its own ngrok tunnel for the judges, with no installation, no special hardware and no running cost.

## Users and roles

Four roles use the app; only organizers and judges sign in.

| Role | Device | What they do | Signs in |
| --- | --- | --- | --- |
| Organizer (admin) | Laptop (runs the app) | Creates the event, registers participants, prints numbered badges, starts the clock, fixes mistakes, exports results | Yes |
| Judge | Own phone (Android or iPhone) | Checks that a puzzle is finished, taps Finish, enters the participant’s number, confirms or cancels the entry | Yes |
| Participant | None | Wears a badge with their number; uses no device during the contest | No |
| Audience (big screen) | Projector or second screen on the laptop | Shows the running clock and the live ranking, read-only | No |

## Event flow

One contest runs from registration to exported results in nine steps.

1. **Before the day**: the organizer creates the event and its categories (solo, pairs, teams), then registers participants by hand or by CSV import.
2. **Badges**: the app prints one badge per participant with a short, large number (for example `42`).
3. **Set-up on site**: the laptop connects to the internet through a phone hotspot. The organizer starts the executable, which opens the ngrok tunnel itself and shows the public URL as a QR code on the big screen.
4. **Judges join**: each judge scans that QR code with their phone camera, opens the judge page and signs in.
5. **Start**: the organizer presses Start. The server records the start time, and the big screen shows the clock running.
6. **Finish**: a participant raises a hand, a judge checks the puzzle is complete and taps **Finish**. The server stamps the time at once.
7. **Assign**: the judge types the participant’s number, sees their name, and confirms. Typing time never counts in the result.
8. **Live ranking**: the big screen refreshes every two seconds or so.
9. **After**: the organizer reviews the results, corrects any errors and exports them as CSV.

## Functional requirements

The first version needs four screens: admin, judge, big screen and badge printing. QR scanning is optional; manual number entry is the default.

### Event setup (admin)

- Create an event with a name, a date and one or more categories.
- Add, edit and remove participants (name, category, optional team members); import them from CSV.
- Each participant gets a unique short number (for example `42`), printed large on their badge.
- Generate a printable page of badges. A QR code of the number can be added later if scanning is wanted.
- Invite or create judge accounts (a shared event PIN is enough for the first version).
- Show the judges’ URL as a QR code on the big screen so judges can join in one step.

### Timing (admin)

- Start the event clock with one button; the server time is the reference.
- Support one mass start for all participants. Several starts (one per category or wave) are a later option.
- Stop or close the event so that no further finishes are accepted.

### Finish entry (judge)

- A large **Finish** button records the finish time on the server the moment it is tapped.
- The judge then types the participant’s number; the page shows the name and category before the judge confirms.
- Several unassigned finishes can wait in a list, so a judge can tap Finish for two people in a row and assign numbers afterwards.
- After confirming, show the name and elapsed time in large type, with a vibration.
- Reject a number that already has a finish, and say so clearly.
- Let the judge cancel their own last entry within a short delay.
- Optional, later: scan a QR badge with the phone camera instead of typing the number (possible because ngrok serves HTTPS).

### Big screen (audience)

- Show the running clock in very large type, from the server start time.
- Show the live ranking per category: rank, name, elapsed time.
- Update automatically without a page reload.

### Results (admin)

- View all finishes with the judge who recorded them and the time, including finishes still waiting for a number.
- Correct a result (change, cancel, or add a time by hand), keeping a trace of the change.
- Export results as CSV.

## Non-functional requirements

Timing must come from the server, and the laptop and its tunnel must stay up for the whole contest.

- **Time source**: start and finish times are stamped by the laptop’s clock when the request arrives (`time.Now()` in Go), never taken from a phone clock.
- **Accuracy**: about one second is enough. The time is stamped when the judge taps Finish, so typing the number adds no delay.
- **Concurrency**: several judges record finishes at the same time; two finishes seconds apart must both be recorded correctly.
- **Scale**: up to a few hundred participants, a handful of judges, one or two screens. A single laptop and the free ngrok plan cover this.
- **Devices**: judge page works in current Chrome on Android and Safari on iOS; no app to install.
- **Portability**: one self-contained executable per platform (Windows, macOS on Intel and Apple Silicon, Linux), with no runtime, database or ngrok agent to install. Unsigned binaries trigger a one-time SmartScreen or Gatekeeper warning on first launch.
- **HTTPS**: provided by the ngrok tunnel. It is only strictly needed if QR scanning by camera is added later.
- **Network**: the laptop reaches the internet through a phone hotspot, and judges use their own mobile data or Wi-Fi; either may be weak. A judge page should queue a scan made offline and send it later with its original scan time, flagged for review.
- **Laptop**: the laptop is the single point of failure: keep it on mains power, turn off sleep, and run a full test with all judges before the start.
- **Fallback**: keep a paper list, regular CSV exports, and copy the data folder to a USB stick during breaks.
- **Privacy**: store only names and categories; delete participant data after the event if asked.

## Data model and persistence

The app keeps all state in memory and persists it as plain JSON files: no database. A contest holds at most a few hundred participants, so the whole dataset fits easily in memory.

### Files on disk

```
data/
  contest.json          contest, categories, participants (rewritten atomically)
  events/
    000001-started.json
    000002-finish_recorded.json
    000003-finish_assigned.json
    ...
```

- **`contest.json`** holds the set-up, edited before the contest. Each save writes `contest.json.tmp`, syncs it, then renames it over the old file.
- **`events/`** holds one file per log entry, never modified once written. The current state is rebuilt by replaying these files in order.
- Vocabulary: in code, `contest` is the puzzle contest and `event` is a log entry, to avoid one word for two things.

### Contest set-up (`contest.json`)

| Object | Fields | Notes |
| --- | --- | --- |
| `contest` | `name`, `date`, `categories`, `participants`, `judgePin` | One contest per data folder |
| `category` | `id`, `name` | Solo, pairs, teams |
| `participant` | `number`, `name`, `categoryId` | `number` unique; printed on the badge |

### Log entries (`events/`)

| Type | Fields | Effect on state |
| --- | --- | --- |
| `started` | `at` | Sets the contest start time |
| `finish_recorded` | `finishId`, `judge`, `at` | Adds a pending finish (no participant yet) |
| `finish_assigned` | `finishId`, `participant`, `judge` | Links the finish to a participant number |
| `finish_cancelled` | `finishId`, `judge`, `reason` | Removes the finish from the ranking |
| `finish_corrected` | `finishId`, `at`, `by`, `note` | Organizer overrides a time by hand |
| `closed` | `at` | No further finishes accepted |

Every entry also carries its sequence number `seq` and the server time `loggedAt`.

Elapsed time = finish `at` − contest start `at`, computed in memory. Corrections are new entries, never edits, so the folder is a complete audit trail.

### Writing rules

1. A single `sync.Mutex` guards the in-memory state, the sequence counter and every write, so two judges can never get the same number.
2. Each entry is written to `NNNNNN-type.json.tmp`, synced, renamed to its final name, then the `events/` folder is synced (needed on Linux and macOS for a new file to survive a power cut).
3. Only then is the in-memory state updated and the request answered.
4. At start-up, leftover `.tmp` files are deleted, the remaining files are sorted by name and replayed, and the counter resumes from the highest number.
5. Business rules the database used to enforce (one active finish per participant, no finish before start or after close) are checked in code before an entry is written.

SQLite would become worth it only for many contests over several years, complex queries, or several processes sharing the data.

## Technical direction

The working choice is a single Go executable that serves the React front end, keeps its state in memory with JSON files on disk, and opens its own ngrok tunnel. Go was chosen over Java (Spring Boot) because portability and a one-file install matter more than the developer’s familiarity with the stack.

*[Diagram: architecture · 3 clients, 1 app, 1 database]*

Every client talks only to the Go app, which is the single source of time. Judges’ phones reach it through the ngrok URL; the big screen and the organizer use the laptop directly.

| Layer | Choice | Why | Watch out for |
| --- | --- | --- | --- |
| Back end | Go, standard `net/http` | One static executable per platform; simple language for a Java developer | Less framework help than Spring: routing, validation and JSON by hand or with small libraries |
| Hosting | Organizer’s laptop, online through a phone hotspot | No cloud account, no cost, full control | Single point of failure: power, sleep, battery |
| Public access | ngrok free plan via the `ngrok-go` library, fixed dev domain | Tunnel opens from inside the app; no agent to install | Needs the ngrok auth token in a config file; warning page once per judge; 1 GB a month |
| Persistence | In-memory state, `contest.json` plus one JSON file per log entry | No database; readable, repairable, easy to back up | Atomic writes and folder sync must be done right |
| Front end | React, built and embedded with `go:embed` | Nothing to install or copy next to the binary | Keep pages light for phones on mobile data |
| Live updates | Polling every 2 seconds | Simple, works through any tunnel | Keep the ranking computation cheap |
| QR (optional) | `barcode-detector` polyfill or `@yudiel/react-qr-scanner` to scan; a Go QR library to print | Possible later, since ngrok serves HTTPS | Avoid `html5-qrcode`, unmaintained since 2023 |

### Build and distribution

- One build machine produces every binary by cross-compiling: `GOOS=windows GOARCH=amd64`, `GOOS=darwin GOARCH=arm64` and `amd64`, `GOOS=linux GOARCH=amd64`.
- The React build runs first and is embedded, so each release is one file of roughly 15–30 MB per platform.
- The app writes its `data/` folder next to the executable, opens the big-screen page in the default browser at start-up, and prints the public URL.
- A GitHub Actions workflow can build and attach all binaries to a release on each tag.

### How the ngrok tunnel works

The app, through the ngrok-go library, opens an outgoing connection to ngrok’s servers and keeps it open. Requests to the public URL travel down that connection straight into the app, so no port needs to be opened on the hotspot.

- **Domain**: the free plan gives one automatically assigned dev domain (such as `your-name.ngrok-free.app`) that stays the same across restarts ([ngrok free plan limits](https://ngrok.com/docs/pricing-limits/free-plan-limits)).
- **Duration**: free endpoints have no timeout, per the same page. Some third-party articles claim a 2-hour session cap since 2026, so test a full-length session before the day.
- **Warning page**: free plans show an anti-phishing interstitial to browsers; once accepted, a cookie hides it for 7 days ([ngrok limits](https://ngrok.com/docs/guides/other-guides/limits)). Each judge clicks through it once when joining.
- **Bandwidth**: 1 GB outgoing per month on the free plan ([ngrok licensing](https://ngrok.com/docs/guides/other-guides/licensing/)), far above what a few hundred finishes need.

### Fallbacks

- **Shared hotspot, no tunnel**: judges join the same phone hotspot as the laptop and open `http://<laptop IP>:8080`. Works without internet, but hotspots accept about ten devices and some isolate clients.
- **Cloudflare Tunnel**: stable and free with a domain on Cloudflare (about CHF 10 a year). Its no-account Quick Tunnels change URL on each start and do not support Server-Sent Events.
- **Cloud hosting**: the same Go binary in a container on Google Cloud Run, with the data folder replaced by a hosted store, if the laptop proves too fragile.

## Scope, open questions and alternatives

### Out of scope for the first version

- Online registration and payment.
- Native mobile apps; the judge page is a web page.
- Lap or checkpoint timing; there is one finish per participant.
- Partial scoring (pieces placed when time runs out), until the organizer confirms the rules.

### Open questions for the organizer

- How many participants, and which categories (solo, pairs, teams)?
- Is there a time limit, and how are participants who do not finish ranked?
- One start for everyone, or several rounds or waves?
- Is mobile data reliable at the venue, for the laptop’s hotspot and for the judges’ phones?
- Should the ranking show live on the big screen, or only at the end?
- How many judges, and do they use iPhones, Android phones or both?

### Existing alternatives considered

| Option | Fit | Limits |
| --- | --- | --- |
| Webscorer | Mass start, camera QR scan, several devices, live results | Some features need the paid PRO tier; free trial limited to 5 racers |
| Run Lap Tap | QR badges, judges join with a code, live link without an account | Seen on iOS only; live mode needs a paid pass (about $7) |
| RaceTime | Mass start, Android and web, team of timekeepers | No QR scanning in its documentation |
| Google Forms with pre-filled links | Free, no code, data lands in a Sheet | Records submit time, slow for judges, no checks, crude big screen |

Building the app is worth it if none of these fits the contest’s needs at a low enough cost.

