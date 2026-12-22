package server

import (
	"crypto/subtle"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// screenAccess is how one listener serves the big screen.
type screenAccess struct {
	keyRequired bool
}

var (
	openScreen  = screenAccess{}
	keyedScreen = screenAccess{keyRequired: true}
)

func (h handlers) screenRefresh() time.Duration {
	if h.screen.keyRequired {
		return h.Timings.ScreenRefreshKeyed
	}
	return h.Timings.ScreenRefresh
}

// ScreenSightings is when a big screen last fetched the ranking, by route: the judges and devices view tells from it
// whether a screen is showing. Kept in memory only. A nil *ScreenSightings notes nothing and has seen nothing.
type ScreenSightings struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func NewScreenSightings() *ScreenSightings { return &ScreenSightings{last: map[string]time.Time{}} }

func (s *ScreenSightings) seen(route string, at time.Time) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last[route] = at
}

// latest is the route and time of the latest fetch; ok is false if no screen ever fetched.
func (s *ScreenSightings) latest() (route string, at time.Time, ok bool) {
	if s == nil {
		return "", time.Time{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for r, t := range s.last {
		if t.After(at) {
			route, at, ok = r, t, true
		}
	}
	return route, at, ok
}

type screenView struct {
	RefreshURL string
	RefreshMS  int64
	Ranking    screenRanking
}

type screenRanking struct {
	LaptopNowMS int64
	ContestName string
	Rounds      []screenRound
	Choices     []screenChoice
}

// screenChoice is a link in the round picker; an empty Name is the choice of all started rounds.
type screenChoice struct {
	Name     string
	URL      string
	Selected bool
}

type screenRound struct {
	Name         string
	Started      bool
	StartMS      int64
	LimitMS      int64
	Clock        string
	Limit        string
	LimitReached bool
	Rows         []screenRow
}

type screenRow struct {
	Rank         int
	Number       int
	Names        string
	Finished     bool
	Time         string
	PiecesPlaced int
}

// allowed answers 403 when this listener needs the screen key and the request lacks the right one.
func (h handlers) allowed(w http.ResponseWriter, r *http.Request, lang string) bool {
	store := h.Contests.Current()
	if !h.screen.keyRequired {
		return true
	}
	key := store.State().ScreenKey
	given := r.URL.Query().Get("key")
	if key != "" && subtle.ConstantTimeCompare([]byte(given), []byte(key)) == 1 {
		return true
	}
	h.renderStatus(w, http.StatusForbidden, lang, "screen_denied", nil)
	return false
}

func (h handlers) screenPage(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	if !h.allowed(w, r, lang) {
		return
	}
	h.Screens.seen(h.route, h.Now())
	query := h.screenQuery(r, lang)
	h.render(w, lang, "screen", screenView{
		RefreshURL: "/screen/ranking?" + query.Encode(),
		RefreshMS:  h.screenRefresh().Milliseconds(),
		Ranking:    newScreenRanking(store.State(), h.Now(), query),
	})
}

func (h handlers) screenRankingPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	if !h.allowed(w, r, lang) {
		return
	}
	h.Screens.seen(h.route, h.Now())
	h.renderPart(w, lang, "screen", "ranking", newScreenRanking(store.State(), h.Now(), h.screenQuery(r, lang)))
}

// screenQuery is what the screen's own links carry: the language, the key when needed and the round shown.
func (h handlers) screenQuery(r *http.Request, lang string) url.Values {
	query := url.Values{"lang": {lang}}
	if h.screen.keyRequired {
		query.Set("key", r.URL.Query().Get("key"))
	}
	if round := r.URL.Query().Get("round"); round != "" {
		query.Set("round", round)
	}
	return query
}

// newScreenRanking shows the round in the query, started or not, or else every started round, the running ones first; in
// each only the teams with a time or a count. An unknown round shows all, so a deleted round never leaves the screen blank.
func newScreenRanking(state contest.State, now time.Time, query url.Values) screenRanking {
	ranking := screenRanking{LaptopNowMS: now.UnixMilli(), ContestName: state.Contest.Name}
	chosen := query.Get("round")
	if !slices.ContainsFunc(state.Rounds, func(r contest.Round) bool { return r.ID == chosen }) {
		chosen = ""
	}
	var over []screenRound
	for _, round := range state.Rounds {
		if round.ID != chosen && (chosen != "" || !round.Started()) {
			continue
		}
		if view := newScreenRound(state, round, now); view.LimitReached {
			over = append(over, view)
		} else {
			ranking.Rounds = append(ranking.Rounds, view)
		}
	}
	ranking.Rounds = append(ranking.Rounds, over...)
	if len(state.Rounds) > 1 {
		ranking.Choices = append(ranking.Choices, newScreenChoice("", "", chosen, query))
		for _, round := range state.Rounds {
			ranking.Choices = append(ranking.Choices, newScreenChoice(round.ID, round.Name, chosen, query))
		}
	}
	return ranking
}

func newScreenChoice(roundID, name, chosen string, query url.Values) screenChoice {
	link := maps.Clone(query)
	link.Del("round")
	if roundID != "" {
		link.Set("round", roundID)
	}
	return screenChoice{Name: name, URL: "/screen/?" + link.Encode(), Selected: roundID == chosen}
}

func newScreenRound(state contest.State, round contest.Round, now time.Time) screenRound {
	view := screenRound{Name: round.Name, Started: round.Started()}
	if !round.Started() {
		return view
	}
	elapsed := max(now.Sub(round.Start()), 0)
	view.StartMS = round.Start().UnixMilli()
	view.LimitMS = round.TimeLimit.Milliseconds()
	view.Clock = clockText(elapsed)
	view.Limit = clockText(round.TimeLimit)
	view.LimitReached = round.Stage(now) == contest.StageOver
	for _, row := range contest.Ranking(state, round.ID) {
		if row.Rank == 0 {
			continue
		}
		view.Rows = append(view.Rows, screenRow{
			Rank:         row.Rank,
			Number:       row.Number,
			Names:        row.Names,
			Finished:     row.Finished,
			Time:         clockText(row.Elapsed),
			PiecesPlaced: row.PiecesPlaced,
		})
	}
	return view
}

// clockText is H:MM:SS, cut to the whole second; web/static/screen.js writes the same form.
func clockText(d time.Duration) string {
	seconds := int(d / time.Second)
	return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}
