// The organizer's app: reads the contest from the data folder and the settings from config.json, both next to the
// executable, serves the localhost and local network routers on the local port, and the tunnel router through the
// tunnel when the config wants one and names it. Without a config, or with a failing tunnel, the app runs on the
// laptop alone. Once listening, it opens the admin page in the default browser.
package main

import (
	"context"
	"flag"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"github.com/mofleury/puzzle-contest-timer/browser"
	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/contests"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

const tunnelTestTimeout = 15 * time.Second

// version is set at build time by build.sh (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	dev := flag.Bool("dev", false, "serve templates, static files and translations from ./web on disk, reloaded on every request")
	noBrowser := flag.Bool("no-browser", false, "do not open the admin page in the default browser at start")
	flag.Parse()
	log := slog.Default()
	if err := run(*dev, !*noBrowser, log); err != nil {
		log.Error("the app stopped", "err", err)
		os.Exit(1)
	}
}

func run(dev, opensBrowser bool, log *slog.Logger) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	settings := config.In(dir)
	cfg, err := settings.Load()
	if err != nil {
		log.Error("cannot read the config: the app runs without the tunnel", "err", err)
	}
	allContests, err := contests.Open(filepath.Join(dir, "data"), time.Now)
	if err != nil {
		return err
	}
	defer allContests.Close()

	files, reload := web.Embedded, false
	if dev {
		files, reload = fs.FS(os.DirFS("web")), true
	}
	pages, err := web.New(files, reload, version)
	if err != nil {
		return err
	}

	deps := server.Deps{Contests: allContests, Web: pages, Log: log, Screens: server.NewScreenSightings(), Timings: server.DefaultTimings(), Now: time.Now}
	tunnelRouter := http.NotFoundHandler()
	runner := tunnel.NewRunner(func(ctx context.Context, listener net.Listener) error {
		return server.Serve(ctx, listener, tunnelRouter, log)
	}, log)
	defer runner.Stop()
	deps.TunnelURL = runner.URL
	deps.Tunnel = server.TunnelSetup{
		Runner:      runner,
		Config:      settings,
		Open:        func(cfg config.Config) tunnel.Tunnel { return tunnel.NewNgrok(cfg.Authtoken, cfg.Address, log) },
		TestTimeout: tunnelTestTimeout,
	}
	tunnelRouter = server.NewTunnelRouter(deps)

	localPort := strconv.Itoa(cfg.LocalPort)
	listener, err := net.Listen("tcp", ":"+localPort)
	if err != nil {
		return err
	}
	if cfg.OpensTunnel() {
		runner.Start(deps.Tunnel.Open(cfg))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	adminURL := "http://127.0.0.1:" + localPort + "/"
	log.Info("admin page", "url", adminURL)
	if opensBrowser {
		if err := browser.Open(adminURL); err != nil {
			log.Warn("cannot open the browser: open the admin page by hand", "url", adminURL, "err", err)
		}
	}
	return server.Serve(ctx, listener, server.LocalPort(server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps)), log)
}
