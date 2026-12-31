# Puzzle contest timer

Times and ranks a jigsaw puzzle contest from the organizer's laptop. Judges record finishes from their phones, the
organizer steps in when something looks wrong, and a big screen shows the contestants how much time they have left. In
English and French.

<p>
  <img src="docs/images/judge_phone.png" height="320" alt="A judge's phone: the FINISH button and the finishes it recorded">
  <img src="docs/images/big_screen.png" height="320" alt="The big screen: one countdown shared by two rounds, another round's, and the ranking of a round that is over">
</p>

## What it is built around

- **Everything runs on one laptop.** The app is a single executable for Windows, macOS or Linux, and keeps the contest's
  data in a folder next to it.
- **Judges use their own phones.** They scan a QR code, type their name and are ready. One big button records a finish;
  the team's number comes after, so several teams can finish at once.
- **Network cuts are expected.** The phone takes the time at the tap and keeps the finish until the laptop has received
  it, so a cut delays the results but does not change the times. A shared Wi-Fi is enough, even without internet.
- **The organizer has the last word.** Entries that need adjusting are kept and shown to the organizer, who decides. Each
  decision can be undone, and the original stays in the log.

It is designed for a contest of up to about 200 teams and 5 judges, with rounds that may run at the same time.

## A contest from start to end

1. **Prepare.** Create the rounds (pieces, time limit) and the teams, solo or not, by hand or from a spreadsheet (CSV).
   Print the badges: each team has a number.
2. **Start.** Judges sign in with the QR code, then the organizer starts the round. The big screen counts down the time
   left.
3. **Record.** When a team completes its puzzle, a judge taps **FINISH** and types the number on its badge.
4. **Count.** At the time limit, judges count the pieces of the teams that did not finish; these are ranked by pieces
   placed.
5. **Publish.** The organizer verifies the results, adjusts them if needed, and exports them as CSV. The big screen
   shows the ranking.

## Quick start

A five-minute tour with demo teams: one laptop, one phone, the same Wi-Fi.

### Install

1. Download the zip for your system from the [latest release](https://github.com/mofleury/puzzle-contest-timer/releases/latest)
   and unzip it.
2. Start `puzzle-contest-timer`. The app is not signed, so the system warns you the first time:
   - Windows: SmartScreen, click **More info**, then **Run anyway**. When the firewall asks, allow private networks,
     or phones cannot reach the laptop.
   - macOS: the app is blocked. Open **System Settings › Privacy & Security** and click **Open Anyway**.
   - Linux: `chmod +x puzzle-contest-timer` first.

The admin page opens in the browser. The app keeps its data in a `data` folder next to the executable.

### Try a round

1. In **Setup › Import and export**, import `demo/rounds.csv`, then `demo/teams.csv`, from the zip (or
   download [rounds.csv](docs/demo/rounds.csv) and [teams.csv](docs/demo/teams.csv)).
2. On **Judges and devices**, click **Sign judges in**. Scan the QR code with a phone on the same Wi-Fi as the laptop,
   type a name and join.
3. On **Rounds**, start the round **Solo**.
4. On the phone, tap **FINISH**, type a team number (Solo's teams are 101 to 106) and confirm. The finish appears on
   **Rounds**.
5. On **Judges and devices**, under **Big screen**, click **Open on this laptop**.
6. On **Rounds**, **Export as CSV** downloads the round's ranking.

## Connecting the phones

| Route | What it needs |
|---|---|
| **Local network** (always on) | Phones and laptop on the same Wi-Fi |
| **Tunnel** (optional) | Internet on the laptop and the phones (mobile data works), and a free [ngrok](https://ngrok.com) account |

The app has native support for ngrok: paste your account details, and it opens and tests the tunnel.
Either way, phones reconnect automatically after an interruption.

## More

- Why it works this way: [docs/design.md](docs/design.md)
- Building and testing: [docs/developer_setup.md](docs/developer_setup.md)
- Licence: [MIT](LICENSE)
