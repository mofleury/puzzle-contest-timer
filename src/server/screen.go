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
	"unicode/utf8"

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

// ScreenSightings is when a big screen last fetched its content, by route: the judges and devices view tells from it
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
	Body       screenBody
}

type screenBody struct {
	LaptopNowMS int64
	ContestName string
	Countdowns  []screenCountdown
	LongestName int // among the countdowns, in characters
	Rankings    []screenRanking
	Choices     []screenChoice
}

// screenCountdown is a round whose time limit is not reached, started or not.
type screenCountdown struct {
	Name       string
	Started    bool
	LimitEndMS int64
	LimitMS    int64
	TimeLeft   string
	Limit      string
}

type screenRanking struct {
	Name  string
	Over  bool
	Limit string
	Rows  []screenRow
}

type choiceKind string

const (
	choiceAll      choiceKind = "all"
	choiceRound    choiceKind = "round"
	choiceRankings choiceKind = "rankings"
)

// screenChoice is a link in the strip, to the screen with this choice turned on, or off when it is selected.
type screenChoice struct {
	Kind     choiceKind
	RoundID  string
	Name     string
	URL      string
	Selected bool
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
		Body:       newScreenBody(store.State(), h.Now(), query),
	})
}

func (h handlers) screenRankingPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	if !h.allowed(w, r, lang) {
		return
	}
	h.Screens.seen(h.route, h.Now())
	h.renderPart(w, lang, "screen", "body", newScreenBody(store.State(), h.Now(), h.screenQuery(r, lang)))
}

// screenQuery is what the screen's own links carry: the language, the key when needed, the rounds picked and whether the
// running rounds' rankings show.
func (h handlers) screenQuery(r *http.Request, lang string) url.Values {
	given := r.URL.Query()
	query := url.Values{"lang": {lang}}
	if h.screen.keyRequired {
		query.Set("key", given.Get("key"))
	}
	if rounds := given["round"]; len(rounds) > 0 {
		query["round"] = rounds
	}
	if given.Get("rankings") == "1" {
		query.Set("rankings", "1")
	}
	return query
}

// newScreenBody shows the rounds picked in the query, started or not, or else every started round. Unknown rounds are
// ignored, so a deleted one never leaves the screen blank.
func newScreenBody(state contest.State, now time.Time, query url.Values) screenBody {
	body := screenBody{LaptopNowMS: now.UnixMilli(), ContestName: state.Contest.Name}
	var picked []string
	for _, round := range state.Rounds {
		if slices.Contains(query["round"], round.ID) {
			picked = append(picked, round.ID)
		}
	}
	withRunning := query.Get("rankings") == "1"
	var over []screenRanking
	for _, round := range state.Rounds {
		if len(picked) > 0 && !slices.Contains(picked, round.ID) || len(picked) == 0 && !round.Started() {
			continue
		}
		stage := round.Stage(now)
		if stage == contest.StageOver {
			over = append(over, newScreenRanking(state, round, stage))
			continue
		}
		body.Countdowns = append(body.Countdowns, newScreenCountdown(round, now))
		body.LongestName = max(body.LongestName, utf8.RuneCountInString(round.Name))
		if stage == contest.StageRunning && withRunning {
			body.Rankings = append(body.Rankings, newScreenRanking(state, round, stage))
		}
	}
	body.Rankings = append(body.Rankings, over...)
	body.Choices = newScreenChoices(state.Rounds, picked, query)
	return body
}

func newScreenChoices(rounds []contest.Round, picked []string, query url.Values) []screenChoice {
	if len(rounds) == 0 {
		return nil
	}
	link := func(rounds []string, rankings bool) string {
		to := maps.Clone(query)
		to.Del("round")
		to.Del("rankings")
		if len(rounds) > 0 {
			to["round"] = rounds
		}
		if rankings {
			to.Set("rankings", "1")
		}
		return "/screen/?" + to.Encode()
	}
	rankings := query.Get("rankings") == "1"
	var choices []screenChoice
	if len(rounds) > 1 {
		choices = append(choices, screenChoice{Kind: choiceAll, URL: link(nil, rankings), Selected: len(picked) == 0})
		for _, round := range rounds {
			selected := slices.Contains(picked, round.ID)
			toggled := append(slices.Clone(picked), round.ID)
			if selected {
				toggled = slices.DeleteFunc(slices.Clone(picked), func(id string) bool { return id == round.ID })
			}
			choices = append(choices, screenChoice{Kind: choiceRound, RoundID: round.ID, Name: round.Name, URL: link(toggled, rankings), Selected: selected})
		}
	}
	return append(choices, screenChoice{Kind: choiceRankings, URL: link(picked, !rankings), Selected: rankings})
}

func newScreenCountdown(round contest.Round, now time.Time) screenCountdown {
	view := screenCountdown{Name: round.Name, Started: round.Started()}
	if view.Started {
		view.LimitEndMS = round.LimitEnd().UnixMilli()
		view.LimitMS = round.TimeLimit.Milliseconds()
		view.TimeLeft = timeLeftText(round, now)
		view.Limit = clockText(round.TimeLimit)
	}
	return view
}

// timeLeftText is rounded up to the whole second, so that it reaches zero only when the time limit is reached;
// web/static/screen.js and rounds.js round the same way.
func timeLeftText(round contest.Round, now time.Time) string {
	left := min(max(round.LimitEnd().Sub(now), 0), round.TimeLimit)
	return clockText(left + time.Second - 1)
}

// newScreenRanking has only the teams with a time or a count.
func newScreenRanking(state contest.State, round contest.Round, stage contest.Stage) screenRanking {
	view := screenRanking{Name: round.Name, Over: stage == contest.StageOver, Limit: clockText(round.TimeLimit)}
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
