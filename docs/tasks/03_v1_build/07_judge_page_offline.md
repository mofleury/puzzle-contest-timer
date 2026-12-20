Status: done; depends on: 03_v1_build/06_judge_page_online; service worker trusting only app responses, resend triggers, unreachable and clock lines in the issues footer, fake ngrok proxy tests
Labels: ready-for-agent

# 07: Judge page, offline

**Goal:** the judge page keeps working through network cuts and laptop restarts: an offline reload through the tunnel, automatic resending, the "N not sent" counter, the clock check and the issues footer.

## Done when
chromedp tests:
1. Offline (emulated): the finish is saved, "1 non envoyé"; an offline reload is served by the service worker and
   still signed in; back online, it is sent.
2. Laptop restart with items queued: restart on the same data folder, the items are sent, each logged once.
3. Revoked judge: items stay queued; a new sign-in resends them.
4. A **fake ngrok proxy** in front of the server: the warning page (HTTP 200, `ngrok-error-code`) for GETs without
   `ngrok-skip-browser-warning`, an ngrok-style error page (404, `ngrok-error-code`) while the server is stopped;
   neither is ever cached, and the judge page still reloads offline.

Also: resend triggers (page load, a new action, `online`, the page becoming visible, every 5-10 s while visible and
something is unsent, **Envoyer**); nothing is sent when the outbox is empty; the clock check (gap beyond 1 s, allowing
for half the round trip) and the laptop-unreachable line in the issues footer.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Service worker](../../design.md#service-worker), [Messages and sending](../../design.md#messages-and-sending),
[Timing](../../design.md#timing) (clock check), [Screens](../../design.md#screens) (issues footer).

The service worker's app-header check comes from the tunnel and offline prototype: branch
`prototype/tunnel-and-offline`, commit `7b0641c`, its service worker (excerpt in this folder's `TASK.md`). Tell the
app's responses from ngrok's by headers, never by body text. Scope: the judge page's path only.

## State
Built, uncommitted. `go vet ./...` and `CHROME_PATH=~/.local/chrome/chrome go test -count=1 ./...` pass; the judge page
browser tests passed 3 runs in a row, the offline ones 5 more. Waiting for review.

## Open questions
-

## Outcome
Built. Decisions taken are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) (lines marked 07).

- **Service worker** (`src/web/static/judge/sw.js`, served at `/judge/sw.js`, scope `/judge/`): the install keeps the page
  and its 7 files (modules, css; the judge texts are inside the page) in cache `judge-v1`, failing if one is not the
  app's; activate deletes every other cache, then `clients.claim()`; `skipWaiting()`. GETs under `/judge/` (not
  `sw.js`) go network first with a 4 s timeout and `ngrok-skip-browser-warning`; a response is kept and trusted only
  when it is 200, carries `X-Puzzle-Timer: 1` and no `ngrok-error-code`; otherwise the cached copy answers (by path:
  the fragment never reaches a request). The API (`/api/judge/`) is outside the scope's paths and never cached.
  `app.js` registers it when `window.isSecureContext` (the tunnel's HTTPS, the laptop itself), so never on the plain
  HTTP local network.
- **Resending** (`app.js`): page load, each new action, `online`, `visibilitychange` to visible, **Envoyer**, and a
  retry 7 s after each send while something is unsent, the page is visible and the judge is not signed out. Nothing is
  sent with an empty outbox. API calls time out after 10 s (`api.js`).
- **Issues footer**: the clock line ("⚠ Horloge décalée de N s : activez l'heure automatique") when the last measured
  gap is beyond 1 s (half the round trip allowed; every app reply measures it, also the contest data GET); the
  unreachable line ("📵 Ordinateur injoignable : tout est gardé ici") from a failed send or contest data GET until the
  next reply from the app; the signed-out line of task 06. New reducer action `unreachable`, selectors `clockOff`,
  `clockGapSeconds`, `laptopUnreachable`. Keys `judge.clock_off`, `judge.laptop_unreachable` in both languages. The
  header's "N non envoyés · Envoyer" / "Tout est envoyé ✓" was already done by task 06.
- **Test helpers** (`src/internal/apptest`): `NewDepsIn(t, dataDir)` (a restart opens the same folder again);
  `StartServer` with `Stop`/`Start` on the same port (same origin, so same IndexedDB and service worker);
  `NewFakeNgrok(t, appURL)`: a reverse proxy giving the warning page (200, `ERR_NGROK_6024`) to GETs without the skip
  header or the click-through cookie, the error page (404, `ERR_NGROK_3200`) while `SetAppStopped(true)` or when the
  app cannot be reached, `SetLaptopClockAhead` rewriting `laptop_time`, and `Requests(path)` counting what reached the
  app.
- **Tests** (`src/server/judgepage_offline_browser_test.go`, chromedp at 360 x 740): the four Done-when cases (offline
  reload served by the worker and still signed in, then sent on `online`; laptop restart on the same data folder,
  each item logged once; revoked judge resending under the new sign-in; through the fake ngrok: warning page clicked
  through, cache holds only app responses, reloads with the app stopped, a reload without the click-through cookie
  still gets the page from the app), plus nothing sent over 12 s with an empty outbox, each trigger within 3 s of a
  failed send and the timer alone, the clock line with the laptop 3 s ahead (and the finish carrying about -3000 ms,
  the confirm key above two footer lines), and the reducer's new rules. Offline: Chrome's emulation is set on the
  page and on the service worker's own session, and the laptop is stopped as well (see the decision).

The Solo check and the Rehearsal must still verify on real phones, through the real ngrok:
- after the warning page, the worker installs and the page reloads in airplane mode and with the app stopped (never
  ngrok's error page), on Android Chrome and on iPhone Safari (iOS may drop a worker's cache after weeks unused, and
  its private mode has none);
- the outbox goes out by itself when the network or the laptop comes back, within about 7 s with the page open, and
  on unlocking the phone (`visibilitychange`);
- the clock line with the phone's automatic time turned off and the clock moved by a few seconds;
- the footer lines and the keypad on the smallest phone at hand, in French;
- on the local network (plain HTTP) the page works while open but cannot reload offline, as designed.
