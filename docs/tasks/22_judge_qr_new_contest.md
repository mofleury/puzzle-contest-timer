Status: done; depends on: none; a QR code with another PIN signs the judge in again, keeping the name
Labels:

# 22: Judge QR code of a new contest

**Goal:** a judge whose phone is still signed in to a previous contest scans the QR code of a new contest and lands
signed in to the new one, without signing out and typing the judge PIN by hand.

## Done when
- A phone signed in to contest A, scanning the QR code of contest B, ends up signed in to B (keeping the judge's
	name, or asking only for it), with no manual sign-out and no PIN typed.
- Scanning again the QR code the phone signed in with changes nothing: same judge, no new sign-in.
- A QR code carrying a PIN other than the one the phone signed in with (new contest, or the organizer changed the
	PIN) signs the phone in again.
- Works both on a fresh page load and when the QR URL opens in the tab already showing the judge page
	(`hashchange`).
- Tests cover both cases.

## Approach
Cause: `src/web/static/judge/app.js` drops the `#pin=` fragment as soon as a sign-in is kept (`if (signIn)
dropFragment()`, and the same in the `hashchange` listener), so the PIN of the new contest is ignored and the phone
stays on the stored sign-in of the old contest, whose token the laptop no longer knows.

Decided (2026-12-21, with the user):
- The sign-in keeps the PIN it was made with. A fragment PIN equal to it is dropped as today; a different one signs
	in again with the stored name and that PIN, whether it is a new contest or the same contest with a changed PIN.
	The simplest rule, and it needs nothing from the laptop.
- Unsent records of the old contest are deleted without asking: `seeContest` already does it and raises the
	`other_contest_deleted` notice. A warning would give the judge nothing to act on, and unsent records at that
	point are exceptional.
- A failed sign-in (wrong PIN, laptop unreachable) shows the sign-in form with its error, as a sign-in from scratch
	does.

## State
Done.

## Open questions
-

## Outcome
- `src/web/static/judge/app.js`: the stored sign-in keeps its `pin`; at load and on `hashchange`, a fragment PIN
	other than it signs in again with the stored name (`signInToSwitch`, `switchSignIn`). A sign-in saved before this
	change has no PIN, so its first QR scan signs in again once.
- `src/server/judgepage_switch_browser_test.go`: another contest's QR code at page load (unsent outbox deleted, notice
	shown, name kept), and the same then a new PIN in the open tab.
