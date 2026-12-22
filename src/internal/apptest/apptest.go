// Package apptest runs the app for tests: its real routers over a contest stored in the test's temporary folder,
// served on a random localhost port.
package apptest

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
	"github.com/mofleury/puzzle-contest-timer/internal/testlog"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

// Version is the app version the pages show in tests.
const Version = "v0.0.0-test"

// NewDeps gives the routers an empty contest whose log and setup are in a temporary folder, the embedded pages, a logger that
// fails the test on an error, and no tunnel open: its config is in a temporary folder, Save and test opens a fake
// tunnel that is up and waits 2 s at most.
func NewDeps(t *testing.T) server.Deps {
	t.Helper()
	return NewDepsIn(t, t.TempDir())
}

// NewDepsAt is NewDeps with now as the laptop's clock.
func NewDepsAt(t *testing.T, now func() time.Time) server.Deps {
	t.Helper()
	return newDeps(t, t.TempDir(), now)
}

// NewDepsIn is NewDeps over the contest stored in dataDir, as the app opens it at start: calling it again on the same
// folder is a laptop restart.
func NewDepsIn(t *testing.T, dataDir string) server.Deps {
	t.Helper()
	return newDeps(t, dataDir, time.Now)
}

func newDeps(t *testing.T, dataDir string, now func() time.Time) server.Deps {
	t.Helper()
	all, err := contests.Open(dataDir, now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { all.Close() })
	pages, err := web.New(web.Embedded, false, Version)
	if err != nil {
		t.Fatal(err)
	}
	deps := server.Deps{Contests: all, Web: pages, Log: testlog.New(t), Screens: server.NewScreenSightings(), Timings: server.DefaultTimings(), Now: now}
	tunnelRouter := http.NotFoundHandler()
	runner := tunnel.NewRunner(func(ctx context.Context, listener net.Listener) error {
		return server.Serve(ctx, listener, tunnelRouter, deps.Log)
	}, deps.Log)
	t.Cleanup(runner.Stop)
	deps.TunnelURL = runner.URL
	deps.Tunnel = server.TunnelSetup{
		Runner: runner,
		Config: config.In(t.TempDir()),
		Open: func(config.Config) tunnel.Tunnel {
			fake, err := tunnel.NewFake()
			if err != nil {
				t.Error(err)
			}
			return fake
		},
		TestTimeout: 2 * time.Second,
	}
	tunnelRouter = server.NewTunnelRouter(deps)
	return deps
}

// SetSetup replaces the contest's setup, as the setup pages do.
func SetSetup(t *testing.T, deps server.Deps, setup contest.Setup) {
	t.Helper()
	if _, err := deps.Contests.Current().ChangeSetup(func(contest.Setup) (contest.Setup, error) { return setup, nil }); err != nil {
		t.Fatal(err)
	}
}

// Record logs each payload through the store, as the app's handlers do.
func Record(t *testing.T, deps server.Deps, payloads ...contest.Payload) {
	t.Helper()
	for _, p := range payloads {
		if _, err := deps.Contests.Current().Record(p); err != nil {
			t.Fatal(err)
		}
	}
}

// Serve serves the router on a random 127.0.0.1 port until the test ends and gives its base URL, such as
// "http://127.0.0.1:40123". Pass server.NewLocalhostRouter(deps), or any router.
func Serve(t *testing.T, router http.Handler, deps server.Deps) string {
	t.Helper()
	return StartServer(t, router, deps.Log).URL
}

// Server serves a router on one 127.0.0.1 port until the test ends. Stop then Start on the same port is a laptop
// restart: a browser keeps its origin, and with it its IndexedDB and service worker.
type Server struct {
	URL  string
	t    *testing.T
	addr string
	log  *slog.Logger
	stop func()
}

func StartServer(t *testing.T, router http.Handler, log *slog.Logger) *Server {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{t: t, addr: listener.Addr().String(), log: log, stop: func() {}}
	s.URL = "http://" + s.addr
	s.serve(listener, router)
	t.Cleanup(s.Stop)
	return s
}

// Stop closes the port and every open connection at once, as a laptop app that quits.
func (s *Server) Stop() {
	s.stop()
	s.stop = func() {}
}

// Start serves the router on the port again, after Stop.
func (s *Server) Start(router http.Handler, log *slog.Logger) {
	s.t.Helper()
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.t.Fatal(err)
	}
	s.log = log
	s.serve(listener, router)
}

func (s *Server) serve(listener net.Listener, router http.Handler) {
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- server.Serve(ctx, listener, router, s.log) }()
	s.stop = func() {
		cancel()
		if err := <-served; err != nil {
			s.t.Error(err)
		}
	}
}
