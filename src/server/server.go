// Package server builds one router per listener. The localhost router serves everything; the phone-facing routers
// (local network and tunnel) never register the admin routes, so these answer 404 there.
package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

type Deps struct {
	Contests Contests
	Web      *web.Web
	Log      *slog.Logger
	// TunnelURL gives the tunnel's public address, or "" while none is known.
	TunnelURL func() string
	Tunnel    TunnelSetup
	// Screens is shared by every router: each notes when a big screen fetched the ranking through it.
	Screens *ScreenSightings
	Timings Timings
	// Now is the laptop's clock, the one the contests stamp their events with.
	Now func() time.Time
}

// Timings are the app's timers. Only tests change them, to run without waiting: they are not settings.
type Timings struct {
	// OrganizerRefresh is how often the organizer's pages fetch their changing parts again.
	OrganizerRefresh time.Duration
	// ScreenRefresh is how often the big screen fetches the ranking on the laptop and the local network;
	// ScreenRefreshKeyed through the tunnel, where every request counts.
	ScreenRefresh, ScreenRefreshKeyed time.Duration
	// JudgeRetry is how long the judge page waits before sending again what a failed send left unsent.
	JudgeRetry time.Duration
	// JudgeConfirm is how long a "tap again to confirm" button of the judge page stays armed.
	JudgeConfirm time.Duration
	// FailedSignIn is the wait before answering a wrong PIN.
	FailedSignIn time.Duration
}

func DefaultTimings() Timings {
	return Timings{
		OrganizerRefresh:   2 * time.Second,
		ScreenRefresh:      2 * time.Second,
		ScreenRefreshKeyed: 10 * time.Second,
		JudgeRetry:         7 * time.Second,
		JudgeConfirm:       3 * time.Second,
		FailedSignIn:       time.Second,
	}
}

type handlers struct {
	Deps
	screen screenAccess
	undo   *setupUndo
	// route is the route this router's phones come by (contest.RouteInternet, contest.RouteLocal), "" on localhost.
	route string
}

func NewLocalhostRouter(deps Deps) http.Handler {
	h := handlers{Deps: deps, screen: openScreen, undo: &setupUndo{}}
	mux := http.NewServeMux()
	h.addShared(mux)
	h.addOrganizer(mux)
	h.addSetupPages(mux)
	h.addJudgesPage(mux)
	h.addContestMenu(mux)
	mux.HandleFunc("GET /badges", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/setup/badges", http.StatusFound)
	})
	mux.HandleFunc("POST /rounds/{id}/start", h.startRound)
	mux.HandleFunc("POST /rounds/{id}/start-correction", h.correctStart)
	return withAppHeader(mux)
}

func NewLocalNetworkRouter(deps Deps) http.Handler {
	h := handlers{Deps: deps, screen: openScreen, route: contest.RouteLocal}
	mux := http.NewServeMux()
	h.addShared(mux)
	return withAppHeader(mux)
}

func NewTunnelRouter(deps Deps) http.Handler {
	h := handlers{Deps: deps, screen: keyedScreen, route: contest.RouteInternet}
	mux := http.NewServeMux()
	h.addShared(mux)
	return withAppHeader(mux)
}

func (h handlers) addShared(mux *http.ServeMux) {
	mux.Handle("GET /static/", http.StripPrefix("/static/", h.Web.Static()))
	mux.HandleFunc("GET /screen/{$}", h.screenPage)
	mux.HandleFunc("GET /screen/ranking", h.screenRankingPart)
	h.addJudgeAPI(mux)
	h.addJudgePage(mux)
}

// AppHeader is on every response the app serves: the judge page's service worker caches and trusts only those.
const AppHeader = "X-Puzzle-Timer"

func withAppHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(AppHeader, "1")
		next.ServeHTTP(w, r)
	})
}

// LocalPort serves the localhost and local network routers on one socket, by the address the connection came in
// on. Why one socket: binding 127.0.0.1 and 0.0.0.0 to the same port fails on Linux, and binding each network
// address would miss a Wi-Fi joined after the app started.
func LocalPort(localhost, localNetwork http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		addr, _ := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
		if addr != nil && addr.IP.IsLoopback() {
			localhost.ServeHTTP(w, r)
			return
		}
		localNetwork.ServeHTTP(w, r)
	})
}

// Serve serves the handler on the listener until ctx is done.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler, log *slog.Logger) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
	stop := context.AfterFunc(ctx, func() { server.Close() })
	defer stop()
	err := server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func ServeTunnel(ctx context.Context, t tunnel.Tunnel, handler http.Handler, log *slog.Logger) error {
	listener, err := t.Listen(ctx)
	if err != nil {
		return err
	}
	return Serve(ctx, listener, handler, log)
}

func (h handlers) render(w http.ResponseWriter, lang, page string, data any) {
	h.renderStatus(w, http.StatusOK, lang, page, data)
}

func (h handlers) renderStatus(w http.ResponseWriter, status int, lang, page string, data any) {
	h.write(w, status, page, func(body *bytes.Buffer) error { return h.Web.Render(body, lang, page, data) })
}

func (h handlers) renderPart(w http.ResponseWriter, lang, page, part string, data any) {
	h.write(w, http.StatusOK, page, func(body *bytes.Buffer) error { return h.Web.RenderPart(body, lang, page, part, data) })
}

func (h handlers) write(w http.ResponseWriter, status int, page string, render func(*bytes.Buffer) error) {
	var body bytes.Buffer
	if err := render(&body); err != nil {
		h.Log.Error("cannot render page", "page", page, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	body.WriteTo(w)
}

type Contests interface {
	Current() *contest.Store
	CurrentFolder() string
	List() ([]contests.Entry, error)
	Create(name string) (string, error)
	Switch(folder string) error
	Delete(folder string) error
}
