Status: todo; depends on: 03_v1_build/05_judge_signin_and_batch_api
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
Not started.

## Open questions
-

## Outcome
(filled when done)
