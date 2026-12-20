Status: todo; depends on: 03_v1_build/06_judge_page_online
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
Not started.

## Open questions
-

## Outcome
(filled when done)
