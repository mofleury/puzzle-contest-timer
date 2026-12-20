# Developer setup

From a fresh machine to building the app and passing every test. Written for WSL (Ubuntu) and Linux; macOS notes at
the end. Each step gives the plain way (package manager, `sudo`) and, where it matters, the way without root.

The Go module is `src/`: every `go` command below runs from there.

## 1. Go

The version is the `go` line of `src/go.mod` (1.27 or later).

Download the archive from <https://go.dev/dl/> and unpack it. Without root, into `~/.local/go`:

```sh
curl -fsSLO https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
mkdir -p ~/.local && tar -C ~/.local -xzf go1.27.5.linux-amd64.tar.gz && rm go1.27.5.linux-amd64.tar.gz
```

With root, the usual place is `/usr/local/go` (`sudo tar -C /usr/local -xzf ...`). Avoid the distribution's `golang`
package unless its version is recent enough.

Put it on the `PATH`, in `~/.bashrc` (or `~/.profile`), then open a new shell:

```sh
export PATH="$HOME/.local/go/bin:$HOME/go/bin:$PATH"   # or /usr/local/go/bin
```

Check: `go version`.

## 2. Headless Chrome for the browser tests

The chromedp tests drive a real Chrome. They find it through the `CHROME_PATH` environment variable, else chromedp's
usual lookup (`google-chrome`, `chromium`, ... on the `PATH`). With no Chrome they **fail** with a message naming
`CHROME_PATH`: they never skip, so missing browser coverage shows.

Any of these works:

- **Google Chrome**, if already installed (`sudo apt install ./google-chrome-stable_current_amd64.deb` from
  <https://www.google.com/chrome/>). Nothing more to do; `CHROME_PATH` is optional.
- **Chrome for Testing's `chrome-headless-shell`**: one zip, no install, no root. The recommended way on WSL; the steps
  follow.

Avoid Ubuntu's `chromium` package: it is a snap, which often does not run under WSL.

### chrome-headless-shell in `~/.local/chrome`

Find the current Stable version and its `linux64` download for `chrome-headless-shell` at
<https://googlechromelabs.github.io/chrome-for-testing/>, then:

```sh
VERSION=159.0.8154.112   # the Stable version from the page above
mkdir -p ~/.local/chrome && cd ~/.local/chrome
curl -fsSLO "https://storage.googleapis.com/chrome-for-testing-public/$VERSION/linux64/chrome-headless-shell-linux64.zip"
python3 -m zipfile -e chrome-headless-shell-linux64.zip . && rm chrome-headless-shell-linux64.zip
chmod +x chrome-headless-shell-linux64/chrome-headless-shell
```

(`unzip` works too if installed; `python3 -m zipfile` is there on any Ubuntu.)

A fresh WSL lacks a few libraries it needs (from libnspr4, libnss3 and libasound2). List them with:

```sh
ldd chrome-headless-shell-linux64/chrome-headless-shell | grep "not found"
```

**With root**, install them:

```sh
sudo apt install libnspr4 libnss3 libasound2t64   # libasound2 on Ubuntu before 24.04 and on Debian
```

and use `~/.local/chrome/chrome-headless-shell-linux64/chrome-headless-shell` as `CHROME_PATH`.

**Without root**, download the packages (that needs no root) and extract them next to Chrome:

```sh
cd ~/.local/chrome
apt-get download libnspr4 libnss3 libasound2t64   # libasound2 on older releases
for deb in *.deb; do dpkg-deb -x "$deb" root; done && rm *.deb
```

then add a launcher, `~/.local/chrome/chrome`, that points Chrome at them:

```sh
cat > ~/.local/chrome/chrome <<'EOF'
#!/bin/sh
# Headless Chrome for Testing with its libraries extracted locally (no root install).
D="$(dirname "$(readlink -f "$0")")"
export LD_LIBRARY_PATH="$D/root/usr/lib/x86_64-linux-gnu${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec "$D/chrome-headless-shell-linux64/chrome-headless-shell" "$@"
EOF
chmod +x ~/.local/chrome/chrome
```

Check: `~/.local/chrome/chrome --version` prints the version, and this lists nothing:

```sh
LD_LIBRARY_PATH=~/.local/chrome/root/usr/lib/x86_64-linux-gnu ldd chrome-headless-shell-linux64/chrome-headless-shell | grep "not found"
```

### `CHROME_PATH`

Add to `~/.bashrc`:

```sh
export CHROME_PATH="$HOME/.local/chrome/chrome"   # the launcher, or the chrome-headless-shell binary with root
```

## 3. Build, run, test

Two scripts at the repository root need neither Go on the `PATH` nor `CHROME_PATH` set: they use the `go` on the
`PATH`, else `~/.local/go/bin/go`, and default `CHROME_PATH` to `~/.local/chrome/chrome` when it exists.

- `./test.sh`: `go vet ./...`, then `go test ./...`. Arguments go to `go test`, package paths relative to `src/`
  and starting with `./`: `./test.sh -count=1`, `./test.sh ./server/ -run TestJudge`.
- `./build.sh`: the executables for every platform, in `dist/` (see Cross-compiling).

The plain commands, from `src/`:

| What | Command |
|---|---|
| Fetch the dependencies (first build does it anyway) | `go mod download` |
| Build | `go build` → `./puzzle-contest-timer` |
| Run | `./puzzle-contest-timer`, then open <http://127.0.0.1:8080/> |
| Run while editing the web files | `./puzzle-contest-timer -dev` |
| Check | `go vet ./...` |
| Test everything | `go test ./...` (`-count=1` to bypass the test cache) |
| Test one package | `go test ./server/` (`-run TestName` for one test) |

### What running needs

- The app keeps its files **next to the executable**: the contest in `data/` (`setup.json`, its backups in `setup_backups/`, and the event log `events.jsonl`) and
  the settings in `config.json` (ngrok authtoken, tunnel address, local port; written by the tunnel setup page). Both
  are created on first use and ignored by git. Delete `data/` to start from an empty contest.
- Use `go build`, not `go run`: `go run` builds into a temporary folder, so the data and config would land there and
  be lost.
- Without `config.json` the app runs on port 8080 with no tunnel. A broken `config.json` is logged and ignored.
- `-dev` serves the templates, static files and translations from `./web` on disk, reloaded on every request, instead
  of the copies embedded in the executable: run it from `src/` and reload the page to see an edit. Without `-dev`,
  web edits need a rebuild.
- The admin pages answer on localhost only; the judge page and the big screen are also served on the local network
  (same port) and, once set up, through the ngrok tunnel.

### What the tests need, and never touch

- Go and, for the browser tests in `server/`, headless Chrome (`CHROME_PATH`). Nothing else: no network, no ngrok
  account.
- Every test writes to its own temporary folder (`t.TempDir()`), never to `src/data/` or `src/config.json`.
- The tests never reach ngrok: the tunnel is replaced by a fake that serves on a local port and mimics ngrok's
  warning page.
- A test that logs an error fails.

## 4. Cross-compiling

The app is pure Go (no cgo), so any machine builds for any target. From the repository root:

```sh
./build.sh
```

builds every target into `dist/`: `windows/puzzle-contest-timer.exe`, `macos-arm/` (Apple silicon), `macos-intel/`
and `linux/`. It uses the `go` on the `PATH`, else `~/.local/go/bin/go`. It replaces only the executables, so an app
run from `dist/` keeps its `data/` and `config.json`; a Windows executable that is running cannot be replaced, so
stop it first. One target by hand, from `src/`: `GOOS=windows GOARCH=amd64 go build -o puzzle-contest-timer.exe .`

The executable embeds the web files: copy it alone to the laptop. On first run it creates `data/` and `config.json`
next to itself, so put it in a folder of its own. A macOS build is not signed: the first launch needs right-click,
Open (or `xattr -d com.apple.quarantine puzzle-contest-timer`).

## macOS

- Go: `brew install go`, or the `.pkg` from <https://go.dev/dl/> (it sets the `PATH`).
- Chrome: a regular Google Chrome in `/Applications` is found by chromedp without `CHROME_PATH`. Otherwise Chrome for
  Testing's `chrome-headless-shell` for `mac-arm64` or `mac-x64` (no missing libraries on macOS), with `CHROME_PATH`
  pointing at its `chrome-headless-shell` binary.
- Everything else is the same.
