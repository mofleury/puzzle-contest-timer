package server_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

func newDeps(t *testing.T) server.Deps { return apptest.NewDeps(t) }

// newFastDeps is newDeps with fastTimings.
func newFastDeps(t *testing.T) server.Deps {
	deps := newDeps(t)
	deps.Timings = fastTimings()
	return deps
}

// fastTimings are timers short enough for a test to wait them out. A "tap again to confirm" stays armed long enough
// for a test to read the armed button and tap it again.
func fastTimings() server.Timings {
	return server.Timings{
		OrganizerRefresh:   200 * time.Millisecond,
		ScreenRefresh:      200 * time.Millisecond,
		ScreenRefreshKeyed: 200 * time.Millisecond,
		JudgeRetry:         200 * time.Millisecond,
		JudgeConfirm:       600 * time.Millisecond,
		FailedSignIn:       100 * time.Millisecond,
	}
}

func record(t *testing.T, deps server.Deps, payloads ...contest.Payload) {
	t.Helper()
	apptest.Record(t, deps, payloads...)
}

// get sends a GET to the router; headers come as name, value pairs.
func get(t *testing.T, router http.Handler, path string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

var (
	hiddenParts = regexp.MustCompile(`(?s)<(script|style)\b.*?</(script|style)>`)
	tags        = regexp.MustCompile(`(?s)<[^>]*>`)
	spaces      = regexp.MustCompile(`\s+`)
	notInName   = regexp.MustCompile(`[^A-Za-z0-9_-]+`)
)

// pageInfo describes a page for a failure message: the start of its visible text, and a file holding the whole page.
// Why: whole pages in the test output bury the failures.
func pageInfo(t *testing.T, body any) string {
	t.Helper()
	html := fmt.Sprint(body)
	text := strings.TrimSpace(spaces.ReplaceAllString(tags.ReplaceAllString(hiddenParts.ReplaceAllString(html, " "), " "), " "))
	if len(text) > 300 {
		text = text[:300] + "…"
	}
	dir := filepath.Join(os.TempDir(), "puzzle-contest-timer-test-pages")
	path := filepath.Join(dir, notInName.ReplaceAllString(t.Name(), "_")+".html")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return text
	}
	if err := os.WriteFile(path, []byte(html), 0o644); err != nil {
		return text
	}
	return fmt.Sprintf("%s\n(whole page, %d bytes: %s)", text, len(html), path)
}

func assertPage(t *testing.T, res *httptest.ResponseRecorder, wantStatus int, wantTexts ...string) {
	t.Helper()
	if res.Code != wantStatus {
		t.Fatalf("status %d, want %d: %s", res.Code, wantStatus, pageInfo(t, res.Body))
	}
	for _, want := range wantTexts {
		if !strings.Contains(res.Body.String(), want) {
			t.Errorf("no %q in:\n%s", want, pageInfo(t, res.Body))
		}
	}
}

func TestAdminRoutesAnswer404OnThePhoneRouters(t *testing.T) {
	deps := newDeps(t)
	assertPage(t, get(t, server.NewLocalhostRouter(deps), "/"), http.StatusOK)
	for name, router := range map[string]http.Handler{
		"local network": server.NewLocalNetworkRouter(deps),
		"tunnel":        server.NewTunnelRouter(deps),
	} {
		if res := get(t, router, "/"); res.Code != http.StatusNotFound {
			t.Errorf("%s router: admin page answered %d", name, res.Code)
		}
	}
}

func TestEveryRouterServesTheStaticFiles(t *testing.T) {
	deps := newDeps(t)
	for _, router := range []http.Handler{server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		assertPage(t, get(t, router, "/static/style.css"), http.StatusOK, "body")
	}
}

func TestAdminPageIsInTheBrowserLanguage(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/"), http.StatusOK, `lang="en"`, "No contest yet.")
	assertPage(t, get(t, router, "/", "Accept-Language", "de-CH, fr-CH;q=0.9, en;q=0.8"), http.StatusOK, `lang="fr"`, "Pas encore de concours.")

	apptest.SetSetup(t, deps, contest.Setup{Contest: contest.Contest{Name: "Puzzle day"}})
	assertPage(t, get(t, router, "/", "Accept-Language", "fr"), http.StatusOK, `lang="fr"`, `<span class="contest-button-name">Puzzle day</span>`)
}

func TestChosenLanguageHoldsOnTheNextPages(t *testing.T) {
	router := server.NewLocalhostRouter(newDeps(t))
	res := get(t, router, "/?lang=fr", "Accept-Language", "en")
	assertPage(t, res, http.StatusOK, "Pas encore de concours.")
	cookie := res.Result().Cookies()[0]
	assertPage(t, get(t, router, "/", "Accept-Language", "en", "Cookie", cookie.String()), http.StatusOK, "Pas encore de concours.")
}

func TestLocalPortPicksTheRouterByTheAddressTheConnectionCameIn(t *testing.T) {
	deps := newDeps(t)
	localPort := server.LocalPort(server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps))
	for addr, want := range map[string]int{
		"127.0.0.1":    http.StatusOK,
		"::1":          http.StatusOK,
		"192.168.1.20": http.StatusNotFound,
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP(addr), Port: 8080}))
		res := httptest.NewRecorder()
		localPort.ServeHTTP(res, req)
		if res.Code != want {
			t.Errorf("admin page through %s answered %d, want %d", addr, res.Code, want)
		}
	}
}

func TestTunnelRouterIsServedThroughTheTunnel(t *testing.T) {
	deps := newDeps(t)
	fake, err := tunnel.NewFake()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error)
	go func() { served <- server.ServeTunnel(ctx, fake, server.NewTunnelRouter(deps), deps.Log) }()
	t.Cleanup(func() {
		cancel()
		if err := <-served; err != nil {
			t.Error(err)
		}
	})

	for path, want := range map[string]int{"/static/style.css": http.StatusOK, "/": http.StatusNotFound} {
		res, err := http.Get(fake.URL() + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("%s through the tunnel answered %d, want %d", path, res.StatusCode, want)
		}
	}
}
