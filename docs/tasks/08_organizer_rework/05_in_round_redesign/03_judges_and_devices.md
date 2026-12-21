Status: done; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame, 08_organizer_rework/09_to_do_list_behaviour; /judges is three tiles above the judges, a full-window sign-in display and one QR code per route; the tunnel setup is a dialog
Labels:

# 03: Judges and devices

**Goal:** the dashboard for getting judges in and keeping the devices running (`DESIGN.md`, Judges and devices is a
dashboard).

## Done when
- Three status tiles (tunnel, local network, big screen), each with its state and main action; the tunnel's setup in
  a dialog from its tile, its form laid out cleanly (L15).
- The judges table (name, route, last message, clock gap, items, sign-out) and the judge PIN; Sign-out and New PIN ask
  for confirmation and say what happens to the phones (L6, S4 of the review).
- The full-screen display to turn toward judges: one QR code, a route choice in the settled order and colours, the PIN
  as a fallback, who has joined. The same single code with route choice for the big screen.
- The last message shows as a time ago; no "silent judge" status (`DESIGN.md`, Judges and devices is a dashboard).
- `./test.sh` passes, with chromedp tests of the display, a route switch, and a confirmed sign-out.

## Approach
Takes the judges panel and QR codes from Live, the judge PIN and the big screen's links from Setup, and the tunnel
setup page into its dialog (S1 of the review).

## State
Done. Before the build, the orchestrator settled the open choices:
- the route recorded at sign-in;
- the big screen's state from its fetches;
- dialogs switched by a script;
- the tunnel slot leading to its tile;
- Setup's PIN, screen codes and "Open the big screen" removed;
- Live left with the activity under Log;
- signed-out judges hidden;
- the wording.

## Open questions
-

## Outcome
Built:
- `src/server/judgespage.go`: the routes, each answered by the localhost router only.
  - `GET /judges` is the view; `GET /judges/tunnel` is the same view with the tunnel dialog open.
  - Fragments `GET /judges/part/tiles`, `/judges/part/table` and `/judges/part/joined` are refreshed every 2 s.
  - Form posts: `POST /judges/pin` and `POST /judges/{id}/sign-out` (moved, now redirecting to `/judges`), and
    `POST /judges/tunnel` (Save and test, answered with the view and the dialog open).
  - It also holds `newJudgesView` (moved from `organizer_views.go`, now with the route and the last message as a
    time ago) and the per-route QR codes `routeCodes` (internet first, then each local address, the current one
    marked).
- `src/web/templates/judges.html`:
  - the three tiles: `#tunnel`, `#local-network`, `#screen`;
  - the judges panel (`#judges`, rows `#judge-<id>`) with the PIN, New PIN… and Sign judges in;
  - dialogs: `pin-dialog`, `sign-out-<id>` per row, `judges-display` (fills the window), `screen-dialog` and
    `tunnel-dialog` (the old tunnel setup page; fields stacked, full width, L15).
- `src/web/static/judges.js`: buttons open their dialog; the route buttons show one code at a time; a closed dialog
  gives the focus back, so the refresh is not held up.
- `style.css` has a "Judges and devices" block (internet `#1e3a8a`, local `#14532d`, codes and buttons).
- Route at sign-in:
  - `contest.JudgeSignedIn` and `contest.Judge` have `Route` (`contest.RouteInternet` / `contest.RouteLocal`).
  - It is set by the router that took the sign-in (`handlers.route`): empty on localhost and in older logs.
  - Documented in `docs/design.md` (Events).
- Big screen state:
  - `server.ScreenSightings` in `Deps.Screens` (in memory, nil-safe) notes each `/screen/` and `/screen/ranking`
    fetch by route.
  - The tile says "Showing · <route> · N s ago" within 30 s, else "Not showing".
- Header: Judges and devices → `/judges`; the tunnel slot → `/judges#tunnel`; clocks → `/judges#judge-<id>` or
  `/judges#judges`.
- Removed:
  - `tunnel_setup.html` and `GET/POST /tunnel-setup`;
  - Live's judges section, tunnel line, big screen link and QR codes;
  - `screenLinks` (`screen_links.go` is now `qrcodes.go`) and `redirectSetup`;
  - on Setup's Contest and rounds tab: the judge PIN section, "Big screen on another device" and "Open the big
    screen" (`setup.html`, `setuppages.go`).
- Live (`/live`) keeps only the recent activity, titled "Recent activity", with the header's Log view current.
- `docs/design.md` updated: Organizer views, Listeners and access, Tunnel, Front-end stack, Tests.
- Tests:
  - `src/server/judgespage_test.go`: route at sign-in shown in the table, time ago and no silent status, both
    confirmations, internet first with one code shown, the big screen tile, Setup emptied of what moved.
  - `src/server/judgespage_browser_test.go` (chromedp at 1024 px):
    - the display fills the window, one code, who has joined, a route switch with the local code in dark green;
    - a sign-out kept, then confirmed;
    - the view fitting in French with three tiles on a row, and the tunnel dialog from its tile with a wide
      address field.
  - `src/contest/judges_test.go`: the route survives the log and reaches the state.
  - Existing tests moved from `/live`, `/tunnel-setup` and `/setup` to `/judges`.

Findings: L6 (sign-out confirmed), L15 (tunnel form), S1 (the day's PIN, codes and big screen in one view) and S4
(New PIN confirmed) are fixed.

New strings (FR / EN), keys `judges.*`:
- Tiles:
  - "Tunnel" / "Tunnel".
  - "Les téléphones atteignent cet ordinateur par internet, à l'adresse {address}." / "Phones reach this laptop over
    the internet, at {address}."
  - "La connexion à ngrok est coupée ; elle revient d'elle-même. Les juges continuent : leurs envois partent dès son
    retour. Si cela dure, passez au réseau local." / "The connection to ngrok is down; it comes back on its own.
    Judges carry on: what they send goes as soon as it is back. If it lasts, switch to the local network."
  - "Les téléphones ne peuvent atteindre cet ordinateur que par le réseau local. Configurez le tunnel pour qu'ils
    passent par internet." / "Phones can reach this laptop only over the local network. Set up the tunnel for them
    to come over the internet."
  - "Configurer le tunnel…" / "Set up the tunnel…".
  - "Réseau local" / "Local network", "Actif" / "Active", "Aucun réseau" / "No network".
  - "Le secours sans internet : les téléphones et cet ordinateur sur le même Wi-Fi. Ouvrez une de ces adresses sur un
    téléphone pour tester :" / "The backup without internet: phones and this laptop on the same Wi-Fi. Open one of
    these addresses on a phone to test it:".
  - "Grand écran" / "Big screen".
  - "Le classement en direct, sur le second écran ou un autre appareil." / "The live ranking, on the second screen
    or another device."
  - "Ouvrir sur cet ordinateur" / "Open on this laptop", "Sur un autre appareil…" / "On another device…".
  - "Scannez ce code avec l'appareil branché au projecteur. Le réseau local d'abord ; internet en dernier recours." /
    "Scan this code with the device driving the projector. The local network first; the internet as a last resort."
  - "Affiché" / "Showing", "Pas affiché" / "Not showing".
- Judges:
  - "Juges ({count} connectés)" / "Judges ({count} signed in)", "Juges (1 connecté)" / "Judges (1 signed in)".
  - "PIN des juges" / "Judge PIN", "Nouveau PIN…" / "New PIN…", "Connecter les juges" / "Sign judges in".
  - Columns: "Juge" / "Judge", "Dernier envoi" / "Last message", "Écart d'horloge" / "Clock gap", "Arrivées et
    comptages" / "Finishes and counts".
  - "par internet" / "over the internet", "par le réseau local" / "over the local network", "connecté à {time}" /
    "signed in at {time}".
  - "il y a {seconds} s" / "{seconds} s ago", "il y a {minutes} min" / "{minutes} min ago", "Rien reçu" / "Nothing
    yet".
  - "réglez l'heure automatique du téléphone" / "set the phone's time to automatic".
  - "Déconnecter…" / "Sign out…".
- Sign-out and New PIN dialogs:
  - "Déconnecter {name} ?" / "Sign {name} out?"
  - "Son téléphone ne peut plus rien envoyer avant une nouvelle connexion. Ce qu'il n'a pas encore envoyé reste sur le
    téléphone et part une fois reconnecté." / "Their phone can send nothing until they sign in again. What it has not
    sent yet stays on the phone and goes once they are back."
  - "Laisser connecté" / "Keep signed in", "Déconnecter {name}" / "Sign {name} out".
  - "Changer le PIN des juges ?" / "Change the judge PIN?"
  - "Les codes QR changent : montrez-les à nouveau aux juges qui arrivent. Les juges déjà connectés le restent." /
    "The QR codes change: show them again to judges still to come. Judges already signed in stay signed in."
  - "Garder {pin}" / "Keep {pin}", "Changer le PIN" / "Change the PIN".
- Display and route buttons:
  - "Par internet" / "Internet", "Par internet (tunnel inactif)" / "Internet (tunnel off)", "Réseau local" / "Local
    network", "Réseau local · {address}" / "Local network · {address}".
  - "Juges : scannez ce code" / "Judges: scan this code".
  - "Tapez seulement votre nom. Le PIN est déjà rempli." / "Type only your name. The PIN is already filled in."
  - "Sans appareil photo : PIN {pin}" / "No camera: PIN {pin}".
  - "{count} juges connectés : {names}" / "{count} judges signed in: {names}".
  - "Aucun juge connecté pour l'instant." / "No judge signed in yet."
  - "Fermer" / "Close".
- Added on the way, not in the approved list: "Juges (1 connecté)" / "Judges (1 signed in)" (the heading's
  singular) and "1 juge connecté : {names}" / "1 judge signed in: {names}".
- Reused: `admin.screen_other_device` (dialog title), `admin.screen_tunnel_help` (under the big screen's internet
  code), `admin.screen_no_network`, `admin.no_judges`, `admin.judge_pin_none`, `tunnel_setup.*`.

Removed keys (left unused):
- `admin.screen_link`, `admin.screen_other_device_help`, `admin.screen_local`, `admin.screen_tunnel`;
- `admin.judges`, `admin.judge_pin`, `admin.new_pin`, `admin.new_pin_help`;
- `admin.col_judge`, `admin.col_signed_in`, `admin.sign_out`;
- `live.col_last_message`, `live.col_clock_gap`, `live.col_items`;
- `admin.tunnel_setup_link`, `admin.judge_qr`, `admin.judge_qr_help`, `admin.judge_qr_tunnel_off`,
  `admin.judge_qr_local`;
- `tunnel_setup.test_local`, `tunnel_setup.test_local_help`.

For later tasks:
- 06 (retire Live): what is left of Live is `organizer.html` (the activity), `livePage`, `livePart` and the activity
  view in `organizer_views.go`.
- A sign-in through localhost (tests, the laptop itself) has no route.
- The big screen's state is lost on a restart until a screen fetches again (2 s on the local network, 10 s through
  the tunnel).
