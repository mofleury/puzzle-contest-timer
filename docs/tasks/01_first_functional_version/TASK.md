Status: active; depends on: none
Labels: wayfinder:map

# 01: First functional version

## Destination

A settled spec for a rehearsal-ready v1. Real judges' phones reach the organizer's laptop, record finishes and keep
working through network cuts. The big screen shows the ranking, and results export as CSV. The map ends with build
tasks in `docs/tasks/` that are ready for an agent to pick up.

## Notes

- Source: [inception document](../../inception.md). Its pending suggestions (phone-side timing, offline judges, time
  adjustment, time limit and piece counts, name and password sign-in) are inputs to the tickets, not decisions.
- Contest rules: work from likely guesses. Ask the user only when a rule has a critical impact on the design.
- Simpler is better: prefer the plainest technology that covers the tricky parts.
- Network cuts are the main risk for the contest. Design for them first.
- Vocabulary: [GLOSSARY.md](../../../GLOSSARY.md). **Contest** is the competition, **Event** is an event-sourcing
  record, **Round** one puzzle competition within the contest, **Team** whoever enters a round. Never say "event"
  for the contest.
- Grilling tickets: use the grilling and domain-modeling skills. Research tickets: use the research skill.
- The timeline is managed separately by the user; keep it off this map.

## Decisions so far

- [Ngrok free plan today](01_ngrok_free_plan.md): usable, if judges never poll (20,000 requests a month) and every
  fetch sends `ngrok-skip-browser-warning`
- [Alternatives to ngrok](02_tunnel_alternatives.md): Tailscale Funnel inside the Go binary is the strongest; a
  Cloudflare named tunnel next; Fooocus's Gradio links and quick tunnels are emergency fallbacks only
- [Guessed contest rules](04_guessed_contest_rules.md): a contest has rounds, each with its own teams, start, time
  limit and piece total; ranked by time, then non-finishers by pieces placed (entered as placed or remaining)
- [Offline storage on judges' phones](03_offline_storage_on_phones.md): service worker plus IndexedDB keep finishes
  safely; sending only while the page is open, so resend on many triggers; needs HTTPS and a fixed hostname
- [Where finish times are stamped](05_where_finishes_are_stamped.md): the judge's phone clock, with a warning beyond
  1 s off; the judge may adjust before confirming; the organizer may correct starts and finishes; late finishes are
  flagged, not refused
- [Offline judge design](06_offline_judge_design.md): the phone keeps only an outbox of finishes, cancels and counts
  with phone-made IDs, sent whole on many triggers; the laptop logs every message once and flags conflicts instead of
  refusing; storage loss is accepted
- [Front-end stack](07_front_end_stack.md): Go-built HTML for the admin, big-screen and badge pages, 2 s fragment
  refresh for live views; the judge page is plain JavaScript modules and a service worker; no React, no npm; chromedp
  tests
- [Tunnel choice](08_tunnel_choice.md): ngrok through `ngrok-go` is the main route; the judge page is always also
  served on the local network (plain HTTP, no offline reload) as the backup; a setup page writes `config.json` next
  to the executable
- [Access control](09_access_control.md): judges sign in with their name and a shared 6-digit judge PIN carried by
  the QR code, valid the whole contest, revocable without losing queued messages; admin pages on localhost only; the
  big screen is also served on the local network (open) and the tunnel (screen key, 10 s refresh)
- [Resolving flags](10_resolving_flags.md): flags are computed from the log, never stored; each organizer decision
  (discard, restore, number or time correction, accept, add) is its own event with the laptop time, latest wins;
  provisional rules rank flagged items until decided; judge messages are order-independent; item, team and full log
  views
- [Test and rehearsal plan](11_test_and_rehearsal_plan.md): automated tests are each build task's Done when (Go
  rebuild, HTTP and simulated-judge tests; chromedp with a fake ngrok proxy); then the organizer's solo check with a
  long tunnel run, a 30 min rehearsal with an iPhone that also dry-runs the training, and a 15 min judge training in a
  Practice round at the venue; no Home Screen icon, a waiting tap can be deleted
- [Tunnel and offline prototype](13_tunnel_and_offline_prototype.md): the design holds on Android (fixed domain,
  offline reload, laptop stopped, outbox resent); the service worker trusts only responses with the app's header since
  ngrok's warning page is a 200; ngrok counts connections, not requests; iPhone Safari deferred to the rehearsal
- [Judge page flow prototype](14_judge_page_flow_prototype.md): the flow holds; Fix (cancel plus new finish, same tap
  time) and Cancel split; no pad after a tap, next waiting tap after confirming; judge page in French ("participant",
  TERMINÉ, Corriger / Supprimer); the keypad never moves, warnings below it, issues in a footer; flags sent as codes
- [Build task breakdown](12_build_task_breakdown.md): `docs/design.md` replaces the inception document; a walking
  skeleton then vertical slices in `docs/tasks/03_v1_build/`, each task's tests as its Done when, ending with the Solo
  check and the Rehearsal; teams by CSV import or by hand; prototype UX leftovers dropped

## Not yet specified


## Out of scope

- Cross-platform release builds: v1 only needs to run on the organizer's laptop.
- QR scanning of badges: manual number entry is enough.
- Online registration and payment.
