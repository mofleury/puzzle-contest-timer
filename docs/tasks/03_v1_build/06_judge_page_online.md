Status: done; depends on: 03_v1_build/05_judge_signin_and_batch_api; judge page with sign-in from the QR URL, tap, waiting list, number pad, Corriger and Supprimer, Comptage, Ma liste with worded flags, FR and EN
Labels: ready-for-agent

# 06: Judge page, online

**Goal:** a judge joins from the QR URL and records finishes and counts on their phone, fixes or cancels their own finishes, and sees what the laptop thought of each item, in French and English.

## Done when
chromedp tests against the real server:
1. Join from the QR URL (`/judge/#pin=…`): type a name, signed in, fragment removed from the address bar. Re-opening
   the QR URL when already signed in keeps the sign-in and the outbox.
2. Tap, number, confirm, shown as **sent**; an unknown number warns but can be confirmed (**Valider quand même**).
3. **Corriger** changes the number and keeps the judge tap time; **Supprimer** leaves no waiting tap; a waiting tap
   can be deleted (second tap on the same button).
4. Comptage with the placed/remaining toggle.
5. **sent, flagged** with the reason worded on the phone, in Ma liste.

Also: the screens of the design work at 360 px wide in French; the judge page defaults to French with English
available; every action is saved in IndexedDB before the judge is told it is recorded.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Judge page and offline](../../design.md#judge-page-and-offline) (what the phone keeps, messages, screens).

Lift the pure `Judge` reducer of the judge page flow prototype: branch `prototype/judge-page-flow`, commit `81834d6`,
the `Judge` module of the prototype's HTML file (its decision-rich parts are in this folder's `TASK.md`). Drop its
`autoOpen` setting (a tap never opens the pad); `nextAfterConfirm` is always on. IDs from `crypto.getRandomValues()`.

Plain JavaScript modules and `render()` functions, no build step. Sending here covers page load, a new action and
the reply handling; the other triggers, the service worker and the issues footer come in Judge page, offline.
Create the shared chromedp test helper if it does not exist yet.

## State
Built, uncommitted. `go vet ./...` and `CHROME_PATH=~/.local/chrome/chrome go test -count=1 ./...` pass. Waiting for
review.

## Open questions
-

## Outcome
Built. Decisions taken are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) (lines marked 06).

- **Routes** (`src/server/judgepage.go`, in `addShared`, so on all three routers, open): `GET /judge/` renders
  `src/web/templates/judge.html` (a standalone page, not in `layout.html`) with the `judge.*` texts of both languages as
  JSON in `<script id="judge-texts">`; `GET /judge/<file>` serves `src/web/static/judge/<file>`. New `Web.Texts(lang,
  prefix)` gives a language's texts by key prefix.
- **Modules** (`src/web/static/judge/`, plain ES modules, no build):
  - `judge.js`: the pure reducer lifted from the prototype (`initial(saved)`, `reduce`, selectors such as `unsent`,
    `current`, `liveFinishFor`, `isReplaced`; `persisted`/`persistedChanged` say what must be saved). No `autoOpen`;
    after confirming, the pad always moves to the oldest waiting tap. Times are epoch ms of the phone. Extra action
    `clock` (gap from a contest-data reply).
  - `store.js`: IndexedDB `puzzle-judge`, one `kv` store: `judge` {waiting, outbox, clockGap}, `signIn` {token,
    judgeId, name}, `contest` {data, dataVersion}, `lang`. Saves resolve on transaction complete (strict durability).
  - `api.js`: `signIn`, `fetchContest`, `sendBatch` (items → wire format of task 05's contract), each sending
    `ngrok-skip-browser-warning` and throwing unless the reply carries the app header.
  - `i18n.js`: `makeTexts(all, lang)` → `t(key, {named})`, `tn(key, n)` (`_one`/`_other` keys), time formats, `esc`.
  - `view.js`: `renderApp(state, ui)`, `renderSignIn(form, ui)`, `flagText(flag, ui)` (flag codes and values worded on
    the phone), `contestView(data)` (team/round lookups, elapsed from the round start else time of day).
  - `app.js`: wiring. `dispatch` runs actions in order and saves the persisted part before showing it (on a failed
    save: a "nothing was kept" toast and no change). Taps go through `data-act` attributes; deleting a waiting tap and
    Supprimer arm the button for 3 s; renders wait for the finger to lift; the clock and "pris il y a" tick in place.
  - `judge.css`: phone styles from the prototype; fits 360 px in French.
- **Sign-in**: `#pin=` in the fragment → only the name is asked; without it, name and PIN. Stored, then the fragment is
  removed (`history.replaceState`; also on `hashchange`). Reopening the QR URL when signed in keeps the sign-in and the
  outbox.
- **Sending** (`send()` in `app.js`): the whole unsent outbox (`not_sent` and `signed_out` items, in order) with the
  last `data_version`; triggers here: page load (after a GET of the contest data), each new finish, fix, cancel or
  count, the header's **Envoyer**, and again after a reply if items were made during the send. Results set each
  item's status and flag; new `data` is stored. `signed_out` results or a 401 show the sign-in prompt in the issues
  footer; items stay queued and go out after signing in again.
- **Tests** (`src/server/judgepage_browser_test.go`, chromedp at 360 x 740, UTC, failing on any uncaught page error): the
  five Done-when cases, the PIN typed without the QR code, the pad moving to the oldest tap, saving before showing
  (IndexedDB checked, and a failing IndexedDB shows nothing as recorded), English switch kept over a reload, nothing
  past 360 px on each screen, the reducer's rules run in the browser on `/judge/judge.js`, and an HTTP check that the
  three routers serve the page and modules. `apptest.Phone()` sets the 360 x 740 viewport.

For task 07:
- **Service worker**: add `src/web/static/judge/sw.js` (served at `/judge/sw.js`, so its default scope is `/judge/`) and
  register it at the end of `app.js` only when `location.protocol === "https:"`. Every page file is under `/judge/`;
  the API is under `/api/judge/` (never cache it).
- **Resend triggers**: call `send()` in `app.js` from `online`, `visibilitychange` (visible) and a 5-10 s timer while
  visible and `Judge.unsent(state).length > 0`. `send()` already does nothing with an empty outbox or while a send
  is running.
- **Issues footer**: `ui()` in `app.js` builds `issues` (`{text, act?, button?}` lines) that `renderApp` shows above
  the tabs, shrinking the keys (`#app:has(.issues)` in `judge.css`). Add the clock line from `state.clockGap` (set by
  every reply, half the round trip allowed) and the unreachable line from `state.lastFailAt`/`lastReplyAt`
  (`send_failed` is dispatched when a fetch fails or a non-app reply comes).
