Status: done; depends on: 01_first_functional_version/01_ngrok_free_plan, 01_first_functional_version/02_tunnel_alternatives; ngrok through ngrok-go as the main route, the judge page also always served on the local network as the backup; set up from a page on the laptop
Labels: wayfinder:grilling

# 08: Tunnel choice

## Question

How do judges' phones reach the laptop in v1: ngrok through ngrok-go, another tunnel, or a shared hotspot? Decide the primary route and the fallback, and what the organizer has to set up beforehand.

## Outcome
Terms are in GLOSSARY.md (Tunnel, Local network).

Main route: the **tunnel**, ngrok's free plan through `ngrok-go` inside the app, on the account's fixed dev domain,
named explicitly in the config (the research could not confirm that `Listen` picks it alone). Tailscale Funnel and a
Cloudflare named tunnel were set aside: beta and heavy, or a paid domain and an extra binary. The tunnel code sits
behind one small interface so Funnel could replace ngrok if a rehearsal shows ngrok unreliable.

Backup route: the **local network**. The app always also serves the judge page and its API on
`http://<laptop IP>:<port>/judge/`, with no mode to choose and no restart. Judges and the laptop join the venue's
Wi-Fi, or the organizer's own router when the venue has none (the router needs no internet). The admin page shows the
tunnel's QR code by default; a "Local network" button shows the local one, one QR code per local address when the
laptop has several. Only the judge page and its API are reachable there, as through the tunnel.

What the local network keeps and loses (plain HTTP, no secure context):
- Kept: IndexedDB, so the outbox, the "N not sent" counter, resending and the judge's own list, while the page stays
  open.
- Lost: the service worker, so no reload or reopening of the page while the laptop is unreachable.
- `crypto.randomUUID()` needs a secure context: the judge page makes its IDs from `crypto.getRandomValues()` in
  both routes. (Amends [Offline judge design](06_offline_judge_design.md).)
- Storage is per origin: the local page starts with an empty outbox.

Switching to the local network mid-contest (judges' briefing, tried once at the rehearsal):
1. Each judge checks the "N not sent" counter on the tunnel page.
2. If it is not zero, the judge reads those finishes from their own list and the organizer enters them by hand.
3. The judge scans the local network QR code.
Anything still queued on the tunnel page sends itself if the tunnel returns while that page is open; the laptop logs
each ID once, so nothing is doubled.

Setup (laptop only):
- A setup page: links to ngrok's sign-up, authtoken and domain pages with a line of guidance each; fields for the
  authtoken and the fixed address; **Save and test** writes the config, starts the tunnel and shows up or the error;
  **Test local network** shows the local address for the organizer to open on their own phone. The checklist says to
  allow the app on private networks when the Windows firewall asks.
- Config: `config.json` next to the executable, sibling of the contest data folder (so data-folder backups do not
  carry the token). Holds the authtoken, the fixed address and the local port (`8080` by default, fixed so the local
  QR code stays the same across starts). No environment variable.
- Without config, or if the tunnel fails, the app still runs on the laptop; the admin page says why and links to the
  setup page.

Tunnel state on the admin page: **up**, **reconnecting** or **off** with the reason. The judges' tunnel QR code shows
only while it is up. `ngrok-go` reconnects alone; no restart button: restarting the app is the escape hatch, safe since
the event log is on disk.

Quota: no in-app request counter. Early tests use the local network, automated tests localhost; only the real-phone
rehearsal goes through ngrok (a few hundred requests of the 20,000 a month).

For [Access control](09_access_control.md): two listeners reach the judge page from phones, the tunnel and the local
network, and both must serve the judge page and its API only. The local network may be a shared venue Wi-Fi.
