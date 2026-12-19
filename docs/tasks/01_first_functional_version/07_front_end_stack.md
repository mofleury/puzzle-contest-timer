Status: done; depends on: 01_first_functional_version/03_offline_storage_on_phones, 01_first_functional_version/06_offline_judge_design; Go-built HTML for the laptop pages, plain JavaScript modules with no build step for the judge page, no npm; chromedp tests
Labels: wayfinder:grilling

# 07: Front-end stack

## Question

Which front-end technology does v1 use for the judge, big-screen, admin and badge pages: React as the inception document says, or something simpler (Preact, plain HTML and JavaScript, htmx)? It must cover the offline judge design and embed in the Go binary; simpler is better.

## Outcome
No React, no npm: `go build` is the whole build. This replaces the inception document's "React, built and embedded".

Laptop pages (admin, big screen, badges):
- HTML built by the Go server with `html/template`. The admin page uses plain forms (post, then redirect); badges are
  a print stylesheet.
- The judges' QR code on the big screen is an SVG made on the server by a Go QR library (for example
  `skip2/go-qrcode`).
- Live views (big screen ranking, the admin page's incoming finishes and flags) use one shared ~20-line script that
  fetches an HTML fragment every 2 s and swaps it in. These requests stay on the laptop, off the tunnel. No htmx, no
  server-sent events.
- The big screen's clock ticks in the browser, from the round's start and the laptop's time, so it never jumps when
  the fragment reloads.

Judge page:
- Plain JavaScript modules: a few `render()` functions (tap, waiting list, number entry, own list, count) over the
  IndexedDB outbox, plus a hand-written service worker. No framework, bundler or TypeScript; JSDoc types optional.
- Fallback if rendering by hand gets messy: Preact + htm copied into the repo as one ES module, still no build.
- The service worker's scope is the judge page's path only (for example `/judge/`): laptop pages are never cached.
- The JSON API exists only for the judge page: the batch endpoint and the contest data.

Shared:
- Everything embedded with `go:embed`. A `-dev` flag serves templates and static files from disk (`os.DirFS`).
- One hand-written CSS file, no framework: large touch targets and numbers for the judge page, print rules for badges.

Tests: chromedp drives a real headless Chrome from Go tests against the real server, covering IndexedDB, the service
worker, emulated offline periods and a laptop restart. Needs Chrome on the development machine.

For [Access control](09_access_control.md): only the judge page and its API need to be reachable through the tunnel;
the laptop pages should not be.

No ADR: the inception document is replaced by a clean current-state document once this map is done
([Replace the inception document](../02_replace_inception_document.md)).
