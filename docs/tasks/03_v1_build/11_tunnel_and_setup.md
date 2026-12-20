Status: todo; depends on: 03_v1_build/01_skeleton, 03_v1_build/05_judge_signin_and_batch_api
Labels: ready-for-agent

# 11: Tunnel and setup

**Goal:** the app opens its ngrok tunnel on the fixed domain, the organizer configures it from a setup page, and the admin page shows the tunnel state and the judges' QR codes for both routes.

## Done when
- `ngrok-go` implements the tunnel interface, on the fixed address from the config.
- `config.json` next to the executable (authtoken, fixed address, local port, 8080 by default), beside the data
  folder; no environment variables.
- Setup page: links to ngrok's sign-up, authtoken and domain pages with a line of guidance each; fields for the
  authtoken and the address; **Save and test** writes the config, starts the tunnel with its own timeout and shows up
  or the agent's error; **Test local network** shows the local address; the Windows firewall reminder.
- Without config, or if the tunnel fails, the app runs on the laptop and the admin page says why with a link to setup.
- Tunnel state **up** / **reconnecting** / **off** with the reason, following the endpoint (for example "endpoint is
  already online").
- Judges' QR codes on the admin page carry the PIN in the fragment (`/judge/#pin=…`): the tunnel's only while it is up;
  a **Local network** button shows the local one, one per local address.
- Fake-tunnel tests: the admin page's state and QR code for up, reconnecting and off; the setup page's timeout and error
  with a fake that never comes up. No ngrok in automated tests.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Tunnel](../../design.md#tunnel), [Listeners and access](../../design.md#listeners-and-access) (QR codes).

From the tunnel and offline prototype: with a missing or wrong authtoken, `Listen` retries forever (ERR_NGROK_4018
through the agent's events), so **Save and test** needs its own timeout and must watch the events. A second copy of
the app gets "endpoint is already online" while its agent reports connected. Name the fixed address with `WithURL`.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
