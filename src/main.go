// The organizer's app: reads the contest from the data folder and the settings from config.json, both next to the
// executable, serves the localhost and local network routers on the local port, and the tunnel router through the
// tunnel when the config names one. Without a config, or with a failing tunnel, the app runs on the laptop alone.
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

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/setupfile"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

const tunnelTestTimeout = 15 * time.Second

func main() {
	dev := flag.Bool("dev", false, "serve templates, static files and translations from ./web on disk, reloaded on every request")
	flag.Parse()
	log := slog.Default()
	if err := run(*dev, log); err != nil {
		log.Error("the app stopped", "err", err)
		os.Exit(1)
	}
}

func run(dev bool, log *slog.Logger) error {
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
	dataDir := filepath.Join(dir, "data")
	events, lines, err := eventlog.Open(dataDir)
	if err != nil {
		return err
	}
	defer events.Close()
	setup, setupDoc, err := setupfile.Open(dataDir)
	if err != nil {
		return err
	}
	store, err := contest.Open(events, lines, setup, setupDoc, time.Now)
	if err != nil {
		return err
	}

	files, reload := web.Embedded, false
	if dev {
		files, reload = fs.FS(os.DirFS("web")), true
	}
	pages, err := web.New(files, reload)
	if err != nil {
		return err
	}

	deps := server.Deps{Store: store, Web: pages, Log: log, Screens: server.NewScreenSightings(), Timings: server.DefaultTimings()}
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
	if cfg.TunnelConfigured() {
		runner.Start(deps.Tunnel.Open(cfg))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Info("admin page", "url", "http://127.0.0.1:"+localPort+"/")
	return server.Serve(ctx, listener, server.LocalPort(server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps)), log)
}
