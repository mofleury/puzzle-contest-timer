Status: done; depends on: none; the tunnel is an app setting, off by default, with a grey "No tunnel" slot
Labels:

# 14: A contest without the tunnel

**Goal:** the organizer can say the app runs on the local network only, so the header's tunnel slot does not stay
red all day for a tunnel nobody wants.

## Done when
- A setting of the app, saved in `config.json` beside the ngrok settings, says whether the tunnel is used (off by
  default). The organizer changes it on the tunnel tile of Judges and devices; Save and test turns it on. Turning it
  off keeps the ngrok settings.
- Without the tunnel: the header's tunnel slot shows a neutral state ("Sans tunnel" / "No tunnel", grey) that still
  leads to the tunnel tile; the tunnel is not started; the judges' display and the big screen's codes offer only the
  local network.
- `./test.sh` passes, with a test of the header in both states.

## Approach
Raised by the organizer when reviewing the decisions of the organizer rework, task 08 (2026-12-21): the status slot is
always shown, red when the tunnel is off.

- `config.Config` gains the setting; the tunnel runs when it is on and ngrok is set up. Launch starts it only then.
- `POST /judges/tunnel/use` turns the setting on or off and starts or stops the tunnel. Save and test turns it on.
- The tile when off: grey, "the app runs on the local network only", a "Use the tunnel" button once ngrok is set
  up (before that, only "Set up the tunnel…", whose Save and test turns it on). When on: as now, plus "Run without
  the tunnel".
- Off: the header slot is grey "No tunnel"; `routeCodes` leaves the internet route out.

## State
Done; tried in the app by the organizer (2026-12-21).

## Open questions
- Settled (organizer, 2026-12-21): a setting of the app, not of the contest, off by default: simpler than a tunnel
  following the open contest, and no one has used the app yet, so no saved config needs it on.
- Settled (organizer, 2026-12-21): Save and test turns the tunnel on: whoever sets up ngrok wants it.
- Settled (organizer, 2026-12-21), wording: slot "No tunnel" / "Sans tunnel"; tile "The app runs on the local
  network only." / "L'application fonctionne sur le réseau local uniquement."; buttons "Use the tunnel" /
  "Utiliser le tunnel", "Run without the tunnel" / "Fonctionner sans le tunnel".

## Outcome
- `config.Config.UseTunnel` (`use_tunnel`, off by default) and `OpensTunnel()`; `main.go` opens the tunnel only then.
- `tunnel.Runner` with no tunnel reports the new status `unused` (the `not_configured` reason is gone).
- `server/setup.go`: `useTunnel` (`POST /judges/tunnel/use`); Save and test turns the setting on.
- Tile (`judges.html`), header slot (`layout.html`, grey `status-calm`), `routeCodes` without the internet route.
- Tests: header in both states, tile on and off, codes without the tunnel, config default; the browser test of the
  status slots covers "No tunnel" in both languages.
- Decisions recorded in `docs/design.md` (Organizer views, Tunnel) and `GLOSSARY.md`.
