Status: todo; depends on: none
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
(the answer, written on resolution)
