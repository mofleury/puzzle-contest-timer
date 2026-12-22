Status: done; depends on: none; the tunnel dialog links to the right ngrok pages and says where the settings are kept
Labels:

# 38: Easier ngrok setup

**Goal:** the organizer finds the right ngrok pages from the tunnel setup dialog, and knows where the settings are kept.

## Done when
- The dialog's links lead to https://dashboard.ngrok.com/get-started/your-authtoken (already so) and
  https://dashboard.ngrok.com/endpoints; the step to find the address also links to
  https://dashboard.ngrok.com/domains, for an account whose endpoints page does not list it.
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
Done 2026-12-22.

## Open questions
None. Settled 2026-12-22: ngrok gave the user and Emi an address when they created their accounts, and the user saw it on
the endpoints page. Whether it is always listed there is not known, hence both links.

## Outcome
- Step 3 links to the endpoints page, with the domains page as a fallback on its own line; the address error says "ngrok
  address" instead of "domain".
- The path is shown below the test's result, so the result stays in view.
- The dialog is wider and tighter: it fits 1024×768 in French without scrolling, with a long Windows path and a two-line
  ngrok error. A longer path or error makes it scroll.
- Not checked: what ngrok's dashboard pages show, as they need an account.
