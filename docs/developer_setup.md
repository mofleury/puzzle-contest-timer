# Developer setup

WSL (Ubuntu) or Linux, no root needed. Go and Chrome go under `~/.local`, where `test.sh` and `build.sh` find them:
nothing to add to the `PATH`.

## Go

The version is the `go` line of `src/go.mod`; pick the archive at <https://go.dev/dl/>:

```sh
GO_VERSION=1.27.5   # at least the go line of src/go.mod
curl -fsSLO "https://go.dev/dl/go$GO_VERSION.linux-amd64.tar.gz"
mkdir -p ~/.local && tar -C ~/.local -xzf "go$GO_VERSION.linux-amd64.tar.gz" && rm "go$GO_VERSION.linux-amd64.tar.gz"
```

## Headless Chrome

The browser tests need it and fail without it. Take the current Stable version of `chrome-headless-shell` for
`linux64` from <https://googlechromelabs.github.io/chrome-for-testing/>:

```sh
CHROME_VERSION=159.0.8154.112   # the Stable version from the page above
mkdir -p ~/.local/chrome && cd ~/.local/chrome
curl -fsSLO "https://storage.googleapis.com/chrome-for-testing-public/$CHROME_VERSION/linux64/chrome-headless-shell-linux64.zip"
python3 -m zipfile -e chrome-headless-shell-linux64.zip . && rm chrome-headless-shell-linux64.zip
chmod +x chrome-headless-shell-linux64/chrome-headless-shell
```

Extract the libraries a fresh WSL lacks next to it (`libasound2` instead of `libasound2t64` before Ubuntu 24.04):

```sh
apt-get download libnspr4 libnss3 libasound2t64
for deb in *.deb; do dpkg-deb -x "$deb" root; done && rm *.deb
```

and add the launcher `~/.local/chrome/chrome` that points Chrome at them:

```sh
cat > ~/.local/chrome/chrome <<'EOF'
#!/bin/sh
D="$(dirname "$(readlink -f "$0")")"
export LD_LIBRARY_PATH="$D/root/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec "$D/chrome-headless-shell-linux64/chrome-headless-shell" "$@"
EOF
chmod +x ~/.local/chrome/chrome
```

Check: `~/.local/chrome/chrome --version`.

## Test and build

From the repository root:

- `./test.sh`: a `gofmt` check, `go vet`, the Go-only tests, then, if they pass, the browser tests. Arguments go to
  `go test`, package paths relative to `src/` and starting with `./`: `./test.sh -count=1`,
  `./test.sh ./server/ -run TestJudge`. `./test.sh -short` runs only the Go-only tests (seconds instead of a minute).
- Browser tests live in `*_browser_test.go` files; `test.sh` finds them by that file name. They drive pages with the
  helpers of `src/server/browser_test_helpers_test.go` (`openPage`, `eval`, `waitFor`, `click`, `screenshot`, ...),
  which share one Chrome, give each test a browser context of its own, and skip under `-short`. A helper they lack is
  added there. A test that waits on the app's timers (refreshes, the judge page's retry) takes `newFastDeps`, whose
  `server.Timings` are short, and waits with `waitFor`, never a long sleep.
- The browser tests run in Chrome only, and browsers print differently: after a change to the badges' layout, export
  them to PDF from Firefox too.
- Pre-commit hook: once per clone, `git config core.hooksPath .githooks`. Each commit then runs `test.sh` without the
  tests (formatting, vet, compiling), about 10 s.
- `./build.sh`: the executables for Windows, macOS and Linux in `dist/`. Stop a running `dist/` executable first They show
  the version `dev` in the organizer pages' footer; `VERSION=v0.1.0 ./build.sh` stamps another.
- A new script is made executable in git, `git update-index --chmod=+x <script>`: `chmod` on the Windows drive does
  not reach git, and the GitHub runner then fails with exit 126.
- `./release.sh v0.1.0`: `build.sh` with that version, then one zip per platform in `dist/release/`, each with the
  executable, `LICENSE` and `THIRD_PARTY_NOTICES.txt` (the licences of the Go code built in, gathered at each run).

## Release

The workflow `.github/workflows/release.yml` runs on GitHub on a pushed `v*` tag: `test.sh`, `release.sh`, then a
GitHub Release for the tag with the zips. A failing test stops it before anything is published.

1. On an up-to-date `master` that passes `./test.sh`: `git tag v0.1.0`, then `git push origin v0.1.0`.
2. Follow the run in the repository's **Actions** tab ("Release").
3. Check the **Releases** page: the release has its four zips and generated notes. Download one and start the app.

A tag with a hyphen (`v0.1.0-rc1`) makes a pre-release: a test of the workflow that is not offered as the latest
version. A failed or unwanted release is undone with `gh release delete v0.1.0 --cleanup-tag` (or on the release's
page, then `git push origin :refs/tags/v0.1.0`), and `git tag -d v0.1.0` locally. Run by hand ("Run workflow" in the
Actions tab), the workflow tests and packs without publishing: the zips are attached to the run.

## README screenshots

`docs/images/` holds the README's screenshots, taken with headless Chrome from the app running the demo CSVs
(`docs/demo/`): the big screen at 1280×720, the judge page as a 390×844 phone at scale 2, signed in on the local
network address. The judge page opens in French: switch it to English first. Headless Chrome here has no emoji font,
so keep emoji buttons (a waiting tap's 🗑) out of the shot.
