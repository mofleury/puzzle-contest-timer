// Package apptest runs the app for tests: its real routers over a contest stored in the test's temporary folder,
// served on a random localhost port, and a headless Chrome to drive the pages.
//
// Chrome is found through the CHROME_PATH environment variable, else chromedp's usual lookup. With no Chrome, a
// browser test fails rather than skips, so missing browser coverage always shows.
package apptest

import (
	"context"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/config"
	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/internal/testlog"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

// NewDeps gives the routers an empty contest whose log is in a temporary folder, the embedded pages, a logger that
// fails the test on an error, and no tunnel open: its config is in a temporary folder, Save and test opens a fake
// tunnel that is up and waits 2 s at most.
func NewDeps(t *testing.T) server.Deps {
	t.Helper()
	log, lines, err := eventlog.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { log.Close() })
	store, err := contest.Open(log, lines, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	pages, err := web.New(web.Embedded, false)
	if err != nil {
		t.Fatal(err)
	}
	deps := server.Deps{Store: store, Web: pages, Log: testlog.New(t)}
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

// Record logs each payload through the store, as the app's handlers do.
func Record(t *testing.T, deps server.Deps, payloads ...contest.Payload) {
	t.Helper()
	for _, p := range payloads {
		if _, err := deps.Store.Record(p); err != nil {
			t.Fatal(err)
		}
	}
}

// Serve serves the router on a random 127.0.0.1 port until the test ends and gives its base URL, such as
// "http://127.0.0.1:40123". Pass server.NewLocalhostRouter(deps), or any router.
func Serve(t *testing.T, router http.Handler, deps server.Deps) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error)
	go func() { served <- server.Serve(ctx, listener, router, deps.Log) }()
	t.Cleanup(func() {
		cancel()
		if err := <-served; err != nil {
			t.Error(err)
		}
	})
	return "http://" + listener.Addr().String()
}

// Browser gives a context in which chromedp actions drive one headless Chrome tab; it ends after the timeout or when
// the test ends. Use it as chromedp.Do(ctx, chromedp.Navigate(url), ...) or chromedp.Run(ctx, chromedp.Text(...)).
func Browser(t *testing.T, timeout time.Duration) context.Context {
	t.Helper()
	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.NoSandbox)
	if path := os.Getenv("CHROME_PATH"); path != "" {
		options = append(options, chromedp.ExecPath(path))
	}
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	browser, cancelBrowser := chromedp.NewContext(allocator)
	t.Cleanup(func() {
		cancelBrowser()
		cancelAllocator()
	})
	// The first run starts the browser for the life of its context, so it must not carry the timeout.
	if err := chromedp.Do(browser); err != nil {
		t.Fatalf("cannot start Chrome: %v. Set CHROME_PATH to a Chrome or chrome-headless-shell executable.", err)
	}
	ctx, cancelTimeout := context.WithTimeout(browser, timeout)
	t.Cleanup(cancelTimeout)
	return ctx
}

// Phone makes the tab the smallest phone the judge page supports: 360 x 740 CSS pixels, portrait. Run it after
// Browser, before navigating: chromedp.Do(ctx, apptest.Phone(), chromedp.Navigate(url)).
func Phone() chromedp.Action[chromedp.Void] {
	return chromedp.EmulateViewport(360, 740, chromedp.EmulatePortrait)
}
