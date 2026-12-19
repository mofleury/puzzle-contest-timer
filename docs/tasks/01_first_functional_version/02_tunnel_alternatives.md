Status: done; depends on: none; best alternative is Tailscale Funnel inside the Go binary (tsnet), then a Cloudflare named tunnel
Labels: wayfinder:research

# 02: Alternatives to ngrok

## Question

Which other ways can judges' phones reach an app running on a laptop behind a phone hotspot, for free or nearly? Include what Fooocus (https://github.com/lllyasviel/Fooocus) uses for its public share links, Cloudflare Tunnel (named and quick tunnels), and other maintained options. For each: HTTPS, stable URL, embeddable in a Go binary or not, account needed, limits, reliability.

## Outcome
Full notes: `docs/research/tunnel-alternatives.md` on branch `research/tunnel-alternatives` (commit `71cd63f`, local
only), every claim sourced.

- Fooocus: `--share` is a Gradio share link (gradio 3.41.2). Gradio asks `api.gradio.app` for a server, downloads a
  modified `frpc` and runs it; the server side is `huggingface/frp`. Random URL on every start, expires after 72 h
  (3.x) or about a week (today). Usable from Go only by leaning on undocumented Gradio infrastructure: not recommended.
- Cloudflare quick tunnel: no account, but no SSE, 200 in-flight requests, no uptime guarantee, random URL.
- Cloudflare named tunnel: free and stable on your own domain, but needs an account, a domain on Cloudflare (about
  10 USD a year) and the separate `cloudflared` binary; 125 s request timeout (SSE needs keep-alives); needs outbound
  port 7844, to check on the carrier hotspot.

Ranking for this use case:
1. Tailscale Funnel through `tsnet`: free, stable `https://<host>.<tailnet>.ts.net`, no interstitial page, inside
   the Go binary (`tsnet.ListenFunnel`). Risks: beta, unpublished bandwidth caps, the organizer needs a Tailscale
   account.
2. Cloudflare named tunnel: production service, but an extra binary and a domain.
3. zrok reserved share: free (5 GB a day), stable URL, Go SDK; interstitial page unless a card is on the account;
   SDK flow not verified.
4. frp or `ssh -R` to a VPS (about 5 USD a month): full control, more to run on the day.
5. Paid SSH services: Pinggy Pro (about 3 USD a month), localhost.run (9 USD a month).
6. Unsuitable: free Pinggy (60-minute tunnels, screening page), free localhost.run (rotating domain), Serveo
   (interstitial), bore (no HTTPS, so no service worker), Gradio links and quick tunnels (emergency only).

Uncertain: SSE over Cloudflare named tunnels and Funnel, Funnel's caps and setup time, zrok's SDK flow, Gradio's
terms for non-Gradio apps.
