Status: done; depends on: 01_first_functional_version/08_tunnel_choice; judges sign in with their name and a shared 6-digit judge PIN carried by the QR code, a sign-in lasts the whole contest; admin pages answer on localhost only; the big screen is also served on the local network (open) and the tunnel (screen key, 10 s refresh)
Labels: wayfinder:grilling

# 09: Access control

## Question

How do judges sign in (shared PIN, or name from the organizer's list plus a shared password), how long a sign-in lasts (including offline), and how are admin pages kept to the laptop (answer only on localhost, never through the tunnel)?

## Outcome
Terms are in GLOSSARY.md (Judge PIN, Big screen).

Judge sign-in:
- The judge types their own name and the contest's **judge PIN**. There is no list of judges kept by the organizer,
  and no PIN per judge. A judge who shows up on the day can still join.
- The app makes a random 6-digit PIN for each contest and shows it on the admin page. **New PIN** replaces it: the old
  PIN stops working for new sign-ins and signs no one out.
- The QR codes for judges (tunnel and local network) carry the PIN in the URL fragment (`/judge/#pin=…`), so
  scanning is the whole join and the judge types only their name. The judge page removes the fragment from the
  address bar once the judge is signed in. Because the QR code carries the PIN, it appears only on the admin page,
  never on the big screen (amends [Front-end stack](07_front_end_stack.md), which put it on the big screen).
- Each sign-in gets a random token and an ID on the laptop, recorded as an event. Messages carry the sign-in ID, not
  the name, so two judges with the same name stay apart (this is the `judge` of
  [Offline judge design](06_offline_judge_design.md)). The admin page lists signed-in judges by name and sign-in time.
- Each failed sign-in is answered after 1 s, one at a time. There is no lockout, which could keep real judges out.

How long a sign-in lasts:
- The phone keeps the token in IndexedDB and sends it with every request. It is valid for the whole contest, with no
  expiry, so an offline reload (served by the service worker) stays signed in.
- The organizer can sign out one judge from the admin page. Messages sent with a revoked token get "signed out" in
  reply and stay in the outbox. After the judge signs in again, the outbox resends them under the new token, so
  nothing is lost or refused for good.
- The tunnel and the local network are separate origins: a judge who switches routes signs in again there.
- Open without a token: the judge page itself (HTML, JavaScript, service worker) and the sign-in endpoint. The team
  list, round data and sending require the token.

What each listener serves:
- `127.0.0.1`: everything (admin, setup, badges, big screen, judge page). No password: anyone at the laptop is
  trusted.
- Local network: the judge page and its API, and the big screen (open, read-only, 2 s refresh).
- Tunnel: the judge page and its API, and the big screen behind a **screen key** (`/screen/?key=…`), with a 10 s
  refresh. The key is random for each contest and separate from the judge PIN, so the big-screen link can't be used
  to sign in. The refresh requests carry the key and `ngrok-skip-browser-warning`, and the device clicks through
  ngrok's warning page once. This is the last resort: about 360 requests an hour, against about 1,800 at 2 s.
- The laptop picks the refresh interval based on which listener served the page. The phone-facing listeners use
  their own router, with no admin routes.
- The admin page shows "Big screen on another device": the local address (as text and a QR code) in the local
  network view, and the keyed tunnel link (as text and a QR code) in the tunnel view.

For [Test and rehearsal plan](11_test_and_rehearsal_plan.md): check that admin routes answer neither on the local
network nor through the tunnel, that the big screen on the tunnel refuses a missing or wrong key, that a revoked
judge's queued messages resend after a new sign-in, and that a QR code joins in one step on both phone platforms.

## Comments
- 2026-12-19: From [Front-end stack](07_front_end_stack.md): only the judge page and its API need to be reachable through the tunnel; the admin, big-screen and badge pages should not be.
- 2026-12-19: From [Tunnel choice](08_tunnel_choice.md): phones reach the judge page through two listeners, the ngrok tunnel and the local network (plain HTTP, possibly a shared venue Wi-Fi); both serve the judge page and its API only. On the local network there is no service worker, so an offline reload is impossible there anyway.
