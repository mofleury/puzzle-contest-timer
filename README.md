# Puzzle contest timer

Times and ranks a jigsaw puzzle contest. It runs on the organizer's laptop: judges record finishes from their
phones, the organizer checks them, and a big screen shows the live ranking. English and French.

<p>
  <img src="docs/images/judge_phone.png" height="320" alt="A judge's phone: the FINISH button and the finishes it recorded">
  <img src="docs/images/big_screen.png" height="320" alt="The big screen: the live ranking of the round">
</p>

## Quick start

1. Download the zip for your system from the [latest release](https://github.com/mofleury/puzzle-contest-timer/releases/latest)
   and unzip it.
2. Start `puzzle-contest-timer`. The app is not signed, so the system warns you the first time:
   - Windows: SmartScreen, click **More info**, then **Run anyway**. When the firewall asks, allow private networks,
     or phones cannot reach the laptop.
   - macOS: the app is blocked. Open **System Settings › Privacy & Security** and click **Open Anyway**.
   - Linux: `chmod +x puzzle-contest-timer` first.
3. The admin page opens in the browser. In **Setup › Import and export**, import `demo/rounds.csv`, then
   `demo/teams.csv`, from the zip (or download [rounds.csv](docs/demo/rounds.csv) and [teams.csv](docs/demo/teams.csv)).
4. On **Rounds**, start the round **Solo**.
5. On **Judges and devices**, click **Sign judges in**. Scan the QR code with a phone on the same Wi-Fi as the laptop,
   type a name and join.
6. On the phone, tap **FINISH**, type a team number (Solo's teams are 101 to 106) and confirm. The finish appears on
   **Rounds**.
7. On **Judges and devices**, under **Big screen**, click **Open on this laptop**.
8. On **Rounds**, **Export as CSV** downloads the round's ranking.

The app keeps its data in a `data` folder next to the executable.

Phones on another network, such as mobile data, need the tunnel: an [ngrok](https://ngrok.com) account, set up from
**Judges and devices**.

## More

- Building and testing: [docs/developer_setup.md](docs/developer_setup.md)
- Licence: [MIT](LICENSE)
