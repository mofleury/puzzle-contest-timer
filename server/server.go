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
	"github.com/mofleury/puzzle-contest-timer/tunnel"
	"github.com/mofleury/puzzle-contest-timer/web"
)

type Deps struct {
	Store *contest.Store
	Web   *web.Web
	Log   *slog.Logger
}

type handlers struct {
	Deps
}

func NewLocalhostRouter(deps Deps) http.Handler {
	h := handlers{deps}
	mux := http.NewServeMux()
	h.addShared(mux)
	mux.HandleFunc("GET /{$}", h.adminPage)
	mux.HandleFunc("GET /badges", h.badgePage)
	mux.HandleFunc("POST /contest", h.createContest)
	mux.HandleFunc("POST /rounds", h.addRound)
	mux.HandleFunc("POST /rounds/{id}/start", h.startRound)
	mux.HandleFunc("POST /rounds/{id}/start-correction", h.correctStart)
	mux.HandleFunc("POST /teams", h.addTeam)
	mux.HandleFunc("POST /teams/import", h.importTeams)
	return mux
}

func NewLocalNetworkRouter(deps Deps) http.Handler {
	h := handlers{deps}
	mux := http.NewServeMux()
	h.addShared(mux)
	return mux
}

func NewTunnelRouter(deps Deps) http.Handler {
	h := handlers{deps}
	mux := http.NewServeMux()
	h.addShared(mux)
	return mux
}

func (h handlers) addShared(mux *http.ServeMux) {
	mux.Handle("GET /static/", http.StripPrefix("/static/", h.Web.Static()))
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
	var body bytes.Buffer
	if err := h.Web.Render(&body, lang, page, data); err != nil {
		h.Log.Error("cannot render page", "page", page, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	body.WriteTo(w)
}
