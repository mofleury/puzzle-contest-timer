Status: done; depends on: none; usable on the free plan, if judges never poll and every fetch sends ngrok-skip-browser-warning
Labels: wayfinder:research

# 01: Ngrok free plan today

## Question

Does the ngrok free plan, used from inside a Go app through the ngrok-go library, work for a contest day? Check: the fixed dev domain across restarts, whether sessions are capped (some articles claim 2 hours since 2026), the anti-phishing warning page on iPhone Safari and Android Chrome (and whether it breaks a service worker or API calls), bandwidth and request limits, and how the auth token is provided. Cite ngrok's own docs.

## Outcome
Full notes: `docs/research/ngrok-free-plan.md` on branch `research/ngrok-free-plan` (commit `f2e9231`, local only).

The free plan works for a contest day, with two design constraints: judges' pages must not poll, and every `fetch`
from the page and its service worker must send the `ngrok-skip-browser-warning` header.

- Fixed dev domain per account (`*.ngrok-free.dev`, older accounts `*.ngrok-free.app`), stable across restarts. The
  judges' QR code is shown in the admin view, so it need not be printed; what the fixed domain buys is that the
  judge page keeps one origin, and with it the finishes stored on the phones (see the offline storage ticket). No
  other domain on the free plan.
- No session cap per ngrok's free-plan limits page; the 2-hour claim appears only in third-party posts. ngrok-go
  reconnects after brief drops.
- Monthly quotas: 1 GB out, 20,000 HTTP requests, 4,000 requests per minute, 3 endpoints. Over quota, every request
  gets a 403 until the next month. Ten judges polling every 2 s for 3 h is about 54,000 requests, so judges must use
  WebSocket or SSE, or send only on change. Test runs use the same quota. The big screen and admin run on the laptop
  and do not go through the tunnel.
- Warning page: shown only for browser GETs (fetch GETs included), not for POST or WebSocket. Clicking Visit sets a
  7-day cookie, so each judge sees it once per phone.
- Service worker (inference, not documented): without the cookie, the worker script and `cache.addAll` could fetch
  the warning page's HTML. Fetch with the header and check every response before caching.
- ngrok-go: `golang.ngrok.com/ngrok/v2`, v2.6.0 (2026-11-12), maintained. `ngrok.Listen(ctx,
  ngrok.WithURL("https://<name>.ngrok-free.dev"))`, then `http.Serve`. Auth token from `NGROK_AUTHTOKEN` or
  `ngrok.WithAuthtoken`.
- Untested: the warning page with service workers and iOS home-screen apps, the absence of a session cap, and whether
  `Listen` picks the dev domain without `WithURL`. A full-length rehearsal on real phones settles them.

## Comments
- 2026-12-20: Corrected by [Tunnel and offline prototype](13_tunnel_and_offline_prototype.md): the account's Usage
  page counts connections to HTTP/S endpoints (unlimited a month), not 20,000 requests; the limits are 1 GB out a
  month and 100 connections to endpoints a minute. No polling stays.
