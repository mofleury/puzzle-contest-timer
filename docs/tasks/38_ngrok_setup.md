Status: todo; depends on: none
Labels:

# 38: Easier ngrok setup

**Goal:** the organizer finds the right ngrok pages from the tunnel setup dialog, and knows where the settings are kept.

## Done when
- The dialog's links lead to https://dashboard.ngrok.com/get-started/your-authtoken (already so) and
  https://dashboard.ngrok.com/endpoints (today `/domains`).
- The help beside each link matches what its page shows, in French and English.
- The dialog says that the authtoken and the address are saved in `config.json`, with the file's full path, and that the
  file is to be kept private.

Covered by a test; `./test.sh` passes.

## Approach
- `tunnel-dialog` in `src/web/templates/judges.html`; `tunnel_setup.*` in the translations; the path comes from
  `src/config/config.go`.
- `config.json` stays beside the data folder, not in it: the data folder is copied to a USB stick and holds no secret
  (`docs/design.md`).
- `06_organizer_guide` describes the same steps.

## State
Not started.

## Open questions
- What the endpoints page shows on a new account, before any tunnel was opened: to check while signed in to ngrok. If the
  address is not there yet, the help must say where to find it.

## Outcome
(filled when done)
