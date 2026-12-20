Status: todo; depends on: 01_first_functional_version/09_access_control, 01_first_functional_version/10_resolving_flags
Labels: wayfinder:grilling

# 11: Test and rehearsal plan

## Question

What does v1's test and rehearsal plan contain? The automated side: chromedp tests against the real server on
localhost ([Front-end stack](07_front_end_stack.md)), and whether a script simulating several judges' phones is worth
it and what it checks. The real-phone side: early tests on the local network, then a full-length rehearsal through
ngrok on iPhones and Androids, with the steps that settle what research left untested (ngrok's warning page with the
service worker and the iPhone Home Screen icon, no session cap over a full contest, offline periods and a laptop
restart, switching judges to the local network, the Windows firewall prompt), and what passing looks like.

## Outcome
(the answer, written on resolution)

## Comments
- 2026-12-20: From [Access control](09_access_control.md): check admin routes are unreachable on the local network and the tunnel, the tunnel big screen refuses a missing or wrong screen key, a revoked judge's queued messages resend after a new sign-in, and a QR code joins in one step on both phone platforms.
- 2026-12-20: From [Resolving flags](10_resolving_flags.md): a test rebuilds the state from shuffled orders of the same judge messages and expects the same ranking; the rehearsal tunes the 30 s "arrived late" threshold and should provoke each of the six flags.
