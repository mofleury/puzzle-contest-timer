package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The start of one round or of several at the same instant, and what its dialog on the rounds view shows. The dialog
// fetches its rounds apart from the cards, which are not refreshed while one of their buttons has the focus.

type startDialog struct {
	Data  startData
	Texts map[string]string
}

type startData struct {
	Contest string       `json:"contest"`
	Rounds  []startRound `json:"rounds"`
	// Shared are the participants in several of the rounds not over.
	Shared []startShared `json:"shared"`
}

type startRound struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Teams        int           `json:"teams"`
	LimitMinutes int           `json:"limit"`
	Stage        contest.Stage `json:"stage"`
	StartTime    string        `json:"start"`
}

type startShared struct {
	Name     string   `json:"name"`
	RoundIDs []string `json:"rounds"`
}

func (h handlers) addStartRounds(mux *http.ServeMux) {
	mux.HandleFunc("GET /rounds/to-start", h.roundsToStart)
	mux.HandleFunc("POST /rounds/start", h.form("/", h.startRounds))
}

func (d startData) Several() bool {
	waiting := 0
	for _, round := range d.Rounds {
		if round.Stage == contest.StageWaiting {
			waiting++
		}
	}
	return waiting > 1
}

func newStartData(store *contest.Store, state contest.State, now time.Time) startData {
	data := startData{Contest: state.ContestID, Rounds: []startRound{}, Shared: []startShared{}}
	teams := teamCounts(state)
	for _, round := range state.Rounds {
		shown := startRound{
			ID: round.ID, Name: round.Name, Teams: teams[round.ID], LimitMinutes: int(round.TimeLimit / time.Minute),
			Stage: round.Stage(now),
		}
		if round.Started() {
			shown.StartTime = laptopClock(round.Start())
		}
		data.Rounds = append(data.Rounds, shown)
	}
	for _, shared := range store.SharedParticipants(now) {
		data.Shared = append(data.Shared, startShared(shared))
	}
	return data
}

func (h handlers) newStartDialog(lang string, store *contest.Store, state contest.State, now time.Time) startDialog {
	texts, err := h.Web.Texts(lang, "rounds.start_")
	if err != nil {
		h.Log.Error("cannot read the start dialog's texts", "err", err)
	}
	return startDialog{Data: newStartData(store, state, now), Texts: texts}
}

func (h handlers) roundsToStart(w http.ResponseWriter, _ *http.Request) {
	store := h.Contests.Current()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(newStartData(store, store.State(), h.Now())); err != nil {
		h.Log.Error("cannot write the rounds to start", "err", err)
	}
}

// startRounds reads the rounds as pairs of fields, "round" (its ID) and "name" (as the dialog showed it).
func (h handlers) startRounds(f organizerForm) (outcome, error) {
	ids, names := f.PostForm["round"], f.PostForm["name"]
	if len(ids) == 0 || len(ids) != len(names) || slices.Contains(names, "") {
		return outcome{}, errIncompleteForm
	}
	var shown []contest.RoundShown
	for i, id := range ids {
		shown = append(shown, contest.RoundShown{ID: id, Name: names[i]})
	}
	return outcome{}, h.doStartRounds(f.Store, f.Lang, shown)
}

func (h handlers) doStartRounds(store *contest.Store, lang string, shown []contest.RoundShown) error {
	left, err := store.StartRounds(shown)
	if err != nil || len(left) == 0 {
		return err
	}
	var reasons []string
	for _, round := range left {
		switch round.Reason {
		case contest.NotStartedAlready:
			reasons = append(reasons, h.tr(lang, "rounds.not_started_already", "round", round.Now.Name, "time", laptopClock(round.Now.Start())))
		case contest.NotStartedRenamed:
			reasons = append(reasons, h.tr(lang, "rounds.not_started_renamed", "round", round.Shown.Name, "now", round.Now.Name))
		case contest.NotStartedGone:
			reasons = append(reasons, h.tr(lang, "rounds.not_started_gone", "round", round.Shown.Name))
		}
	}
	return refuse("start_skipped", "rounds", strings.Join(reasons, ", "))
}
