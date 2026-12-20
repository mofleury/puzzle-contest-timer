Status: done; depends on: none; the tunnel and offline design holds on Android; iPhone Safari deferred to the rehearsal; the service worker must trust only responses carrying the app's header
Labels: wayfinder:prototype

# 13: Tunnel and offline prototype

## Question

Do the research inferences behind [Tunnel choice](08_tunnel_choice.md) and
[Offline judge design](06_offline_judge_design.md) hold on real phones (the organizer's Android, Emi's iPhone in
Safari)? A throwaway Go server through `ngrok-go` on the fixed dev domain, serving a page with a service worker and an
IndexedDB outbox, answers:
- Does `ngrok.Listen` with `WithURL` take the fixed dev domain?
- After ngrok's warning page is passed once, does the service worker register and cache the page, with
  `ngrok-skip-browser-warning` on its fetches, and never cache the warning page?
- With the phone offline, does the page reload from the cache, with the outbox intact?
- With the laptop app stopped, does a reload show the cached page and never ngrok's error page (ERR_NGROK_3200)?
- Is the outbox sent once the laptop is back?

If something fails: what changes in the tunnel or offline design before the build is planned.

## Outcome
Prototype: `prototypes/tunnel_offline/` on branch `prototype/tunnel-and-offline` (local only, never merged); its
README holds the checklist. Run on the organizer's Android in Chrome; the laptop-side checks with curl and the ngrok
API. Details in the comments below.

The design of [Tunnel choice](08_tunnel_choice.md) and [Offline judge design](06_offline_judge_design.md) holds. Every
question answered yes on Android:
- `ngrok.Listen` takes the fixed dev domain, with `WithURL` and even without it (`WithURL` stays in the config).
- After the warning page, the service worker registers and caches the page, its fetches send
  `ngrok-skip-browser-warning`, and the warning page is never cached.
- Phone offline: the page reloads from the cache with the outbox intact.
- Laptop app stopped: reload and reopening show the cached page, never ERR_NGROK_3200.
- Laptop back: the outbox is sent within 5 s without touching the phone, each item logged once.

Additions for the build (none changes a decision):
- ngrok's warning page comes with **HTTP 200**: the service worker caches and trusts only responses carrying a header
  the app sets on every response, and treats any `ngrok-error-code` header as not from the app. Never judge by body
  text.
- Tunnel state on the admin page follows the endpoint, not only the agent's connect events: a second copy of the app
  gets "endpoint is already online" while its agent reports connected; show that message.
- With a missing or wrong authtoken, `Listen` retries forever: **Save and test** needs its own timeout and reports
  the agent's error (ERR_NGROK_4018).
- A restart, clean or after a crash, gets the fixed domain back in about 0.5 s: restarting the app stays the escape
  hatch.
- Quota: ngrok counts connections (unlimited a month), not requests; the limits that matter are 1 GB out a month and
  100 connections to endpoints a minute. Corrects [Ngrok free plan today](01_ngrok_free_plan.md); no polling stays.

Not verified: iPhone Safari (Emi's iPhone was not available) and a locked phone sending on unlock. The rehearsal with
the iPhone runs the prototype's steps 2-5 on it, against the real app.

## Comments
- 2026-12-20: Prototype built: `prototypes/tunnel_offline/` on branch `prototype/tunnel-and-offline` (commit `3e1f031`,
  local only, never merged); its README holds the real-phone checklist. Waiting on the run with the organizer's
  Android and Emi's iPhone. Found while building: with a missing or wrong authtoken, `agent.Listen` never returns an
  error, it retries forever (ERR_NGROK_4018 through the event handler), so the setup page's **Save and test** needs
  its own timeout and must watch the agent's events.
- 2026-12-20: From the ngrok account's Limits page (free plan): 1 GB out a month, 4K HTTP/S connections a minute, 3
  online endpoints, 3 concurrent agents, 100 concurrent connections, 300 s idle timeout; all fit the plan. Two checks
  for the real-phone run: (1) stop the app and restart it at once: does the tunnel come back **up** on the fixed
  domain, or is the endpoint refused as still online? If refused, the admin page must say so rather than just **off**.
  (2) The page lists no 20,000 requests a month quota, only "Connections to HTTP/S endpoints per month: Unlimited"
  (a connection is not a request); after the run, see whether the Usage or Billing page counts requests. Keep the
  no-polling design either way.
- 2026-12-20: Checked from the laptop with the account's authtoken (curl, no phone), so checklist steps 1 and 6 are
  done:
  - Fixed domain: `Listen` without `WithURL` takes the account's dev domain (`unnoticed-energetic-prowess.ngrok-free.dev`),
    the same on every run. `WithURL` stays in the config anyway.
  - Warning page: a browser GET without `ngrok-skip-browser-warning` gets it as **HTTP 200**, `text/html`, header
    `ngrok-error-code: ERR_NGROK_6024`; so does a `Service-Worker: script` fetch of `sw.js`. A POST passes, and so does
    a non-browser user agent. So `res.ok` cannot tell the warning page from the app: the service worker must check a
    header only the app sets (the prototype's `X-Proto-App`), or the absence of `ngrok-error-code`.
  - App stopped (Ctrl-C or killed): ngrok answers at once with **404**, `ngrok-error-code: ERR_NGROK_3200`.
  - Immediate restart, after Ctrl-C or a crash (kill -9): the tunnel is back on the fixed domain in about 0.5 s; no
    "still online" refusal.
  - Second copy of the app while the first runs: `Listen` fails with "endpoint ... is already online", while the
    agent itself reports connected. The admin page's tunnel state must follow the endpoint, not only the agent's
    connect events, and show that message.
  - The ngrok API (api.ngrok.com) refuses the agent authtoken (ERR_NGROK_206): reading usage needs an API key.
- 2026-12-20: With the API key (ngrok CLI 3.39, `ngrok api`): the account has one reserved domain,
  `unnoticed-energetic-prowess.ngrok-free.dev`, created at sign-up (2026-12-20 08:59 UTC), which confirms the fixed
  domain. The API has no usage or billing resource (endpoints, tunnel sessions, domains, keys only), so checklist step 7
  (is anything counting requests?) can only be read on the dashboard's Usage and Billing pages.
- 2026-12-20: Step 7, from the dashboard's Usage page after the first Android run: no request counter. It counts
  "Connections to HTTP/S endpoints per month" (122 so far, unlimited) and data out (417 kB of 1 GB); rate limits are
  100 connections to endpoints a minute and 4K HTTP/S connections a minute. This corrects the 20,000 requests a month
  in [Ngrok free plan today](01_ngrok_free_plan.md). The no-polling design stays.
- 2026-12-20: Android (Chrome), first run: steps 2 and 3 work; going on and off plane mode sends the outbox. Still to
  confirm: step 4 with the laptop app stopped (not plane mode), step 5 without touching the phone and with it locked,
  and the cache entries.
- 2026-12-20: Android (Chrome), steps 4 and 5: with the laptop app stopped, the page still reloads from the cache and
  the new items stay **not sent**; restarting the app sends them within 5 s without touching the phone. The "from
  app? NO" on `/app.js` was a bug in the prototype's display check (it matched "ngrok" in app.js's own code), fixed on
  the branch (commit `7b0641c`); the service worker itself only caches responses carrying the app's header. Lesson:
  tell the app's responses from ngrok's by headers, never by body text.
