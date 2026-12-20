package server

import (
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/web"
)

// The header every organizer page shares: the contest, the four views, the status and the language. The status is
// also a fragment of its own, which the pages fetch again.

const (
	viewRounds = "rounds"
	viewJudges = "judges"
	viewLog    = "log"
	viewSetup  = "setup"
)

type headerView struct {
	Contest     string
	ContestFull string
	Views       []headerLink
	Langs       []headerLang
	Status      headerStatus
}

type headerLink struct {
	Key     string
	URL     string
	Current bool
}

type headerLang struct {
	Lang    string
	URL     string
	Current bool
}

type headerStatus struct {
	ToDo         int
	Tunnel       string
	TunnelText   string
	ClocksOff    int
	ClockJudge   string
	ClockURL     string
	RefreshURL   string
	RefreshEvery int
}

var headerViews = []headerLink{
	{Key: viewRounds, URL: "/"},
	{Key: viewJudges, URL: "/#judges"},
	{Key: viewLog, URL: "/log"},
	{Key: viewSetup, URL: "/setup"},
}

func (h handlers) addHeader(mux *http.ServeMux) {
	mux.HandleFunc("GET /header/status", h.headerStatusPart)
}

func (h handlers) header(lang string, r *http.Request, current string) headerView {
	state := h.Store.State()
	view := headerView{Contest: h.tr(lang, "admin.title"), Status: h.headerStatus(lang, state)}
	view.ContestFull = view.Contest
	if state.Contest.Name != "" {
		view.Contest = state.Contest.Name
		view.ContestFull = h.tr(lang, "admin.contest", "name", state.Contest.Name, "date", state.Contest.Date)
	}
	for _, link := range headerViews {
		link.Current = link.Key == current
		view.Views = append(view.Views, link)
	}
	for _, other := range web.Langs {
		query := r.URL.Query()
		query.Set("lang", other)
		view.Langs = append(view.Langs, headerLang{Lang: other, URL: "?" + query.Encode(), Current: other == lang})
	}
	return view
}

func (h handlers) headerStatus(lang string, state contest.State) headerStatus {
	status := headerStatus{
		ToDo:         openToDo(state),
		Tunnel:       string(h.Tunnel.Runner.State().Status),
		RefreshURL:   "/header/status?lang=" + lang,
		ClockURL:     "/#judges",
		RefreshEvery: liveRefreshSeconds,
	}
	status.TunnelText = h.tr(lang, "tunnel.status."+status.Tunnel)
	var off []judgeRow
	for _, row := range h.newJudgesView(state, h.Store.Events()).Rows {
		if row.ClockGapBad {
			off = append(off, row)
		}
	}
	status.ClocksOff = len(off)
	if len(off) == 1 {
		status.ClockJudge = off[0].Name
		status.ClockURL = "/#" + judgeRowID(off[0].ID)
	}
	return status
}

// openToDo is the count the header shows; the rounds view's to-do list must count the same lines.
func openToDo(state contest.State) int { return len(contest.Flags(state)) }

func judgeRowID(id string) string { return "judge-" + id }

func (h handlers) headerStatusPart(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	h.renderPart(w, lang, "organizer", "header_status", h.headerStatus(lang, h.Store.State()))
}
