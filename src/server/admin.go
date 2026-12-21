package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// formError is a user mistake in a form, of the same kind as a setup the model refuses: it becomes the translation key
// "error.<Code>" and its named placeholders.
type formError = contest.Refusal

func refuse(code string, args ...string) formError {
	e := formError{Code: code, Args: map[string]string{}}
	for i := 0; i+1 < len(args); i += 2 {
		e.Args[args[i]] = args[i+1]
	}
	return e
}

// errorPlaceholders lists, per error code, the placeholders its translation takes; only these are read back from the
// query string.
var errorPlaceholders = map[string][]string{
	"no_contest":                nil,
	"contest_name":              nil,
	"contest_date":              nil,
	"round_name":                nil,
	"round_name_used":           nil,
	"round_pieces":              nil,
	"round_time_limit":          nil,
	"team_names":                nil,
	"team_locked":               {"number"},
	"round_locked":              {"round"},
	"participant_name":          nil,
	"participant_name_used":     {"name"},
	"participant_twice":         {"name", "round"},
	"participant_in_team":       {"name"},
	"participant_unknown":       nil,
	"team_unknown":              nil,
	"undo_stale":                nil,
	"team_round":                nil,
	"team_number":               nil,
	"team_number_used":          nil,
	"round_unknown":             nil,
	"start_time":                nil,
	"start_not_started":         nil,
	"csv_unreadable":            nil,
	"csv_header":                nil,
	"csv_empty":                 nil,
	"csv_format":                {"line"},
	"csv_missing_participant":   {"line"},
	"csv_conflict":              {"line", "number", "other"},
	"csv_participant_elsewhere": {"line", "name", "round", "other"},
	"csv_participant_twice":     {"line", "name", "number"},
	"csv_team_locked":           {"line", "number"},
	"csv_team_removed":          {"number"},
	"csv_bad_number":            {"line"},
	"csv_unknown_round":         {"line", "round"},
	"judge_unknown":             nil,
	"item_unknown":              nil,
	"item_not_finish":           nil,
	"item_number":               nil,
	"item_time":                 nil,
	"add_number":                nil,
	"add_time":                  nil,
	"add_pieces":                nil,
	"add_mode":                  nil,
}

type roundView struct {
	ID               string
	Name             string
	PieceTotal       int
	TimeLimitMinutes int
	Started          bool
	StartTime        string
	StartDate        string
	Corrected        bool
	Note             string
	Teams            []contest.Team
}

func newRoundView(round contest.Round, teams []contest.Team) roundView {
	view := roundView{
		ID:               round.ID,
		Name:             round.Name,
		PieceTotal:       round.PieceTotal,
		TimeLimitMinutes: int(round.TimeLimit / time.Minute),
		Started:          round.Started(),
		Corrected:        round.StartCorrected,
		Note:             round.StartNote,
	}
	if round.Started() {
		view.StartTime = round.StartedAt.Format(time.TimeOnly)
		view.StartDate = round.StartedAt.Format(time.DateOnly)
	}
	for _, team := range teams {
		if team.RoundID == round.ID {
			view.Teams = append(view.Teams, team)
		}
	}
	sortTeams(view.Teams)
	return view
}

func sortTeams(teams []contest.Team) {
	slices.SortFunc(teams, func(a, b contest.Team) int { return a.Number - b.Number })
}

// errorMessage is the translated refusal a form redirect carries in its query string, if any.
func (h handlers) errorMessage(lang string, r *http.Request) string {
	return h.errorText(lang, r.URL.Query(), "")
}

// errorText reads a refusal from a query: its code in "error", each placeholder in prefix + its name.
func (h handlers) errorText(lang string, query url.Values, prefix string) string {
	code := query.Get("error")
	placeholders, known := errorPlaceholders[code]
	if !known {
		return ""
	}
	var args []any
	for _, name := range placeholders {
		args = append(args, name, query.Get(prefix+name))
	}
	message, err := h.Web.Translate(lang, "error."+code, args...)
	if err != nil {
		h.Log.Error("cannot translate form error", "code", code, "err", err)
	}
	return message
}

// redirectAfter answers a form post of the rounds view: back to it, with the error if the form was refused.
func (h handlers) redirectAfter(w http.ResponseWriter, r *http.Request, err error) {
	h.redirectTo(w, r, "/", err)
}

// redirectSetup answers a form post of the setup page.
func (h handlers) redirectSetup(w http.ResponseWriter, r *http.Request, err error) {
	h.redirectTo(w, r, "/setup", err)
}

func (h handlers) redirectTo(w http.ResponseWriter, r *http.Request, base string, err error) {
	target := base
	if err != nil {
		refusal, ok := err.(formError)
		if !ok {
			h.Log.Error("cannot record form", "path", r.URL.Path, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		query := url.Values{"error": {refusal.Code}}
		for name, value := range refusal.Args {
			query.Set(name, value)
		}
		target = base + "?" + query.Encode()
		if strings.Contains(base, "?") {
			target = base + "&" + query.Encode()
		}
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func findRound(state contest.State, id string) *contest.Round {
	for i := range state.Rounds {
		if state.Rounds[i].ID == id {
			return &state.Rounds[i]
		}
	}
	return nil
}

func (h handlers) startRound(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doStartRound(r.PathValue("id")))
}

func (h handlers) doStartRound(id string) error {
	round := findRound(h.Store.State(), id)
	if round == nil {
		return refuse("round_unknown")
	}
	if round.Started() {
		return nil
	}
	_, err := h.Store.Record(contest.RoundStarted{RoundID: id})
	return err
}

func (h handlers) correctStart(w http.ResponseWriter, r *http.Request) {
	h.answerDecision(w, r, pickLang(w, r, "en"), "/", decided{}, h.doCorrectStart(r))
}

// doCorrectStart reads the time of day on the date of the round's current start, in the zone of that start.
func (h handlers) doCorrectStart(r *http.Request) error {
	round := findRound(h.Store.State(), r.PathValue("id"))
	if round == nil {
		return refuse("round_unknown")
	}
	if !round.Started() {
		return refuse("start_not_started")
	}
	corrected, ok := timeOfDayOn(round.StartedAt, r.FormValue("time"))
	if !ok {
		return refuse("start_time")
	}
	_, err := h.Store.Record(contest.RoundStartCorrected{
		RoundID:   round.ID,
		StartedAt: corrected,
		Note:      strings.TrimSpace(r.FormValue("note")),
	})
	return err
}

type badgeView struct {
	Header headerView
	Teams  []badge
}

type badge struct {
	Number int
	Names  string
	Round  string
}

func (h handlers) badgePage(w http.ResponseWriter, r *http.Request) {
	state := h.Store.State()
	teams := slices.Clone(state.Teams)
	sortTeams(teams)
	lang := pickLang(w, r, "en")
	view := badgeView{Header: h.header(lang, r, viewSetup)}
	for _, team := range teams {
		b := badge{Number: team.Number, Names: team.Name}
		if round := findRound(state, team.RoundID); round != nil {
			b.Round = round.Name
		}
		view.Teams = append(view.Teams, b)
	}
	h.render(w, lang, "badges", view)
}

// timeOfDayOn reads HH:MM:SS (or HH:MM) as that time on the date of day, in its zone.
func timeOfDayOn(day time.Time, text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	timeOfDay, err := time.Parse(time.TimeOnly, text)
	if err != nil {
		if timeOfDay, err = time.Parse("15:04", text); err != nil {
			return time.Time{}, false
		}
	}
	year, month, date := day.Date()
	return time.Date(year, month, date, timeOfDay.Hour(), timeOfDay.Minute(), timeOfDay.Second(), 0, day.Location()), true
}
