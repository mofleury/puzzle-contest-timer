Status: done; depends on: 03_v1_build/01_skeleton, 03_v1_build/05_judge_signin_and_batch_api; ngrok-go behind the tunnel interface, config.json, tunnel setup page, tunnel state and judge QR codes on the Live page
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
Built, uncommitted. `go vet ./...`, `go build` and `CHROME_PATH=~/.local/chrome/chrome go test -count=1 ./...` pass.
Waiting for review and for the Solo check with a real ngrok account.

## Open questions
-

## Outcome
Built. Decisions taken are in [DECISIONS_FOR_REVIEW.md](DECISIONS_FOR_REVIEW.md) (lines marked 11).

- **Config**: package `config` (the only code touching `config.json`): `config.In(dir).Load()` gives the default
  (no tunnel, port 8080) when the file is missing; `Save` writes a temporary file, syncs it and renames it over.
  Keys `authtoken`, `address`, `local_port`. `main` reads it at start: the local port comes from it; a broken file is
  logged and the app runs without the tunnel.
- **Tunnel interface**: two methods added, `URL() string` (the public address) and `Close() error`; the `Fake` has
  both. Reasons `not_configured`, `connecting`, `stopped` are the app's own (pages translate them); any other reason
  is the provider's message shown as is.
- **`tunnel.Ngrok`** (`src/tunnel/ngrok.go`, ngrok-go v2.6.0 as in the prototype): `agent.Listen(ctx, WithURL(address))`.
  State: reconnecting `connecting` until the endpoint is online, then up; `Listen` failing (for example "endpoint is
  already online") gives off with its message whatever the agent's connection says; the endpoint's `Done` gives off
  `stopped`; a disconnect with an ngrok-coded error (ERR_NGROK_4018) gives off with the message, any other disconnect
  reconnecting with it; a reconnect gives up only while the endpoint exists. `Close` disconnects the agent. The
  agent's session lives as long as the `Listen` context (a ngrok-go detail), so it is never a request's context.
- **`tunnel.Runner`**: keeps at most one tunnel open, serves the tunnel router through it, `Start` closes the previous
  tunnel (and waits) before opening the next; `State()` is off `not_configured` with none; `URL()` is the address only
  while up. `main` fills `Deps.TunnelURL` with `runner.URL`, so task 08's keyed big screen link appears while up.
- **Deps**: `server.Deps.Tunnel` (`server.TunnelSetup`: `Runner`, `Config`, `Open func(config.Config)
  tunnel.Tunnel`, `TestTimeout`). `apptest.NewDeps` fills it (config in a temporary folder, `Open` gives an up `Fake`,
  2 s timeout); `Deps` literals elsewhere need it only to render the Live or tunnel setup page.
- **Tunnel setup page**: `GET /tunnel-setup`, `POST /tunnel-setup` (Save and test), localhost router only. Code:
  `src/server/setup.go`, `src/web/templates/tunnel_setup.html`. Save and test keeps the saved authtoken when the field is
  empty, accepts the address with or without `https://`, writes the config, starts the tunnel through the runner and
  waits for up, off, or the 15 s timeout (the timeout message adds the agent's last message when there is one). Test
  local network is a `<details>` listing `http://<ip>:<port>/judge/`.
- **Live page** (task 09's `/`, which replaced the admin page; placement chosen by the coordinator): the tunnel state
  as a line in the header (with the setup link when off); next to the judges panel, outside its refreshed part, a
  folded **Judges join** `<details>` with the judges' QR codes: the tunnel's `https://<address>/judge/#pin=<PIN>` only
  while up (else a line saying it shows when up), and a **Local network** `<details>` with one QR code per local
  address `http://<ip>:<port>/judge/#pin=<PIN>`. The state shows as of the page load (no live refresh). The Live,
  Setup and tunnel setup pages link each other in their nav. Code: `src/server/organizer.go` (two fields),
  `src/web/templates/organizer.html` (templates `tunnel_state`, `judge_links`).
- Tests: `src/config/config_test.go`, `src/tunnel/runner_test.go`, `src/tunnel/ngrok_test.go` (the agent's events fed by hand),
  `src/server/setup_test.go` (Live page state and QR codes for up, reconnecting, off and no config; local QR codes carry the
  PIN; setup page links and fields; Save and test up, timeout with and without a reason, off, `Listen` error, kept
  authtoken, refused fields). No ngrok in automated tests.

Not verified without a real ngrok account (the Solo check verifies it): that ngrok-go takes the fixed address through
`WithURL` in the app; the exact error and its code for a wrong authtoken arriving through the disconnect event (if it
carries no ngrok code, the state stays reconnecting with the message, and Save and test reports it on timeout); the
"endpoint is already online" message for a second copy; that a Save and test right after a running tunnel gets the
domain back at once (the old agent is disconnected first, but ngrok might briefly see the endpoint online); what the
state shows when the agent reconnects after a network cut and ngrok refuses to rebind the endpoint (no event found
for it in ngrok-go); the Windows firewall prompt.
