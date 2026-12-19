Status: done; depends on: none; storing finishes offline is reliable on both platforms, sending them only while the page is open
Labels: wayfinder:research

# 03: Offline storage on judges' phones

## Question

What can a web page on current iPhone Safari and Android Chrome rely on to keep working without network? Check: service worker caching, IndexedDB and localStorage durability, storage eviction rules (Safari's 7-day rule, persistent storage requests, home-screen web apps vs tabs), Background Sync support (absent on iOS?), the HTTPS requirement, and behavior when the tab is closed or the phone locks.

## Outcome
Full notes: `docs/research/offline-storage-on-phones.md` on branch `research/offline-storage-on-phones` (commit
`fb70691`, local only). It ends with four checks to run on real phones.

The judge page can reliably keep finishes on the phone (service worker cache plus IndexedDB) on iPhone Safari and
Android Chrome. It cannot rely on sending them in the background: sending happens while the page is open on screen.

Safe to rely on:
- HTTPS is required for service workers, `persist()` and Background Sync, so offline use needs the tunnel. This
  contradicts the inception document, which calls HTTPS optional. A plain `http://<laptop IP>` fallback loses offline
  reload.
- Offline reload works once the service worker has cached the page on a first online visit.
- IndexedDB keeps the queue through reloads, tab closing and the browser being killed. Nothing is evicted while the
  site has a page open.
- Safari's 7-day deletion rule does not matter within a contest day; at worst it wipes the cache after an early
  rehearsal, and an online reload fixes that.

Not safe to rely on:
- Background Sync: absent on iOS; only an extra trigger on Android.
- Code running in the background: Chrome throttles hidden tabs, then may freeze them; iOS suspends background pages
  within seconds (undocumented).
- `navigator.storage.persist()`: decided silently, expect false.
- `navigator.onLine` and the `online` event: hints only, and they say nothing about the laptop or the tunnel.

Design implications:
- Save each finish to IndexedDB, and wait for the save, before telling the judge it is recorded or sending it.
- Resend the queue on page load, each new finish, `online`, the page becoming visible, a 5-10 s timer while visible,
  and a "Send now" button. A finish is sent only when the laptop acknowledges it.
- Show an "N not yet sent" counter.
- On iPhone, a Home Screen icon has storage separate from the Safari tab: judges pick one and stick to it.

Tunnel pitfalls:
- Register the service worker only after the judge has passed ngrok's warning page; send `ngrok-skip-browser-warning`
  on the app's own requests.
- With the laptop down, ngrok answers with its own error page (ERR_NGROK_3200): the service worker must never cache it.
- The tunnel needs a fixed hostname: storage is per origin, so a new URL starts empty and strands queued finishes.
