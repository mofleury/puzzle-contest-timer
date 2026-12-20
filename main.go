// The organizer's app: reads the contest from the data folder next to the executable and serves the localhost and
// local network routers on the local port.
package main

import (
	"context"
	"flag"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/web"
)

const localPort = "8080"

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
	events, lines, err := eventlog.Open(filepath.Join(filepath.Dir(exe), "data"))
	if err != nil {
		return err
	}
	defer events.Close()
	store, err := contest.Open(events, lines, time.Now)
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

	deps := server.Deps{Store: store, Web: pages, Log: log, TunnelURL: func() string { return "" }}
	listener, err := net.Listen("tcp", ":"+localPort)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Info("admin page", "url", "http://127.0.0.1:"+localPort+"/")
	return server.Serve(ctx, listener, server.LocalPort(server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps)), log)
}
