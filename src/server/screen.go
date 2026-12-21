package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"fmt"
	"net/http"
	"net/url"
	"strings"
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

func newScreenKey() string {
	key := make([]byte, 16)
	rand.Read(key)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key))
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
}

type screenRound struct {
	Name         string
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
	h.Screens.seen(h.route, time.Now())
	query := url.Values{"lang": {lang}}
	if h.screen.keyRequired {
		query.Set("key", r.URL.Query().Get("key"))
	}
	h.render(w, lang, "screen", screenView{
		RefreshURL: "/screen/ranking?" + query.Encode(),
		RefreshMS:  h.screenRefresh().Milliseconds(),
		Ranking:    newScreenRanking(store.State(), time.Now()),
	})
}

func (h handlers) screenRankingPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	if !h.allowed(w, r, lang) {
		return
	}
	h.Screens.seen(h.route, time.Now())
	h.renderPart(w, lang, "screen", "ranking", newScreenRanking(store.State(), time.Now()))
}

// newScreenRanking shows the started rounds only, and in each only the teams with a time or a count.
func newScreenRanking(state contest.State, now time.Time) screenRanking {
	ranking := screenRanking{LaptopNowMS: now.UnixMilli(), ContestName: state.Contest.Name}
	for _, round := range state.Rounds {
		if !round.Started() {
			continue
		}
		elapsed := max(now.Sub(round.Start()), 0)
		view := screenRound{
			Name:         round.Name,
			StartMS:      round.Start().UnixMilli(),
			LimitMS:      round.TimeLimit.Milliseconds(),
			Clock:        clockText(elapsed),
			Limit:        clockText(round.TimeLimit),
			LimitReached: elapsed >= round.TimeLimit,
		}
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
		ranking.Rounds = append(ranking.Rounds, view)
	}
	return ranking
}

// clockText is H:MM:SS, cut to the whole second; web/static/screen.js writes the same form.
func clockText(d time.Duration) string {
	seconds := int(d / time.Second)
	return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}
