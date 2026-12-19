Status: todo; depends on: 01_first_functional_version/08_tunnel_choice
Labels: wayfinder:grilling

# 09: Access control

## Question

How do judges sign in (shared PIN, or name from the organizer's list plus a shared password), how long a sign-in lasts (including offline), and how are admin pages kept to the laptop (answer only on localhost, never through the tunnel)?

## Outcome
(the answer, written on resolution)

## Comments
- 2026-12-19: From [Front-end stack](07_front_end_stack.md): only the judge page and its API need to be reachable through the tunnel; the admin, big-screen and badge pages should not be.
- 2026-12-19: From [Tunnel choice](08_tunnel_choice.md): phones reach the judge page through two listeners, the ngrok tunnel and the local network (plain HTTP, possibly a shared venue Wi-Fi); both serve the judge page and its API only. On the local network there is no service worker, so an offline reload is impossible there anyway.
