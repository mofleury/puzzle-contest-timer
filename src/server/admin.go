package server

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// formError is a user mistake in a form: it becomes the translation key "error.<Code>" and its named placeholders.
type formError struct {
	Code string
	Args map[string]string
}

func (e formError) Error() string { return e.Code }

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
	"no_contest":           nil,
	"contest_exists":       nil,
	"contest_name":         nil,
	"contest_date":         nil,
	"round_name":           nil,
	"round_name_used":      nil,
	"round_pieces":         nil,
	"round_time_limit":     nil,
	"team_names":           nil,
	"team_round":           nil,
	"team_number":          nil,
	"team_number_used":     nil,
	"round_unknown":        nil,
	"start_time":           nil,
	"start_not_started":    nil,
	"csv_unreadable":       nil,
	"csv_header":           nil,
	"csv_empty":            nil,
	"csv_format":           {"line"},
	"csv_missing_names":    {"line"},
	"csv_bad_number":       {"line"},
	"csv_unknown_round":    {"line", "round"},
	"csv_duplicate_number": {"line", "number"},
	"judge_unknown":        nil,
	"item_unknown":         nil,
	"item_not_finish":      nil,
	"item_number":          nil,
	"item_time":            nil,
	"add_number":           nil,
	"add_time":             nil,
	"add_pieces":           nil,
	"add_mode":             nil,
}

type adminView struct {
	Contest    contest.Contest
	HasContest bool
	Rounds     []roundView
	Screen     screenLinks
	JudgePin   string
	Number     string
	Error      string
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

func (h handlers) setupPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Store.State()
	view := adminView{Contest: state.Contest, HasContest: state.Contest.Name != "", JudgePin: state.JudgePin, Number: r.URL.Query().Get("number")}
	if view.HasContest {
		links, err := h.screenLinks(r, state.ScreenKey)
		if err != nil {
			h.Log.Error("cannot make the big screen links", "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		view.Screen = links
	}
	for _, round := range state.Rounds {
		view.Rounds = append(view.Rounds, newRoundView(round, state.Teams))
	}
	view.Error = h.errorMessage(lang, r)
	h.render(w, lang, "admin", view)
}

// errorMessage is the translated refusal a form redirect carries in its query string, if any.
func (h handlers) errorMessage(lang string, r *http.Request) string {
	code := r.URL.Query().Get("error")
	placeholders, known := errorPlaceholders[code]
	if !known {
		return ""
	}
	var args []any
	for _, name := range placeholders {
		args = append(args, name, r.URL.Query().Get(name))
	}
	message, err := h.Web.Translate(lang, "error."+code, args...)
	if err != nil {
		h.Log.Error("cannot translate form error", "code", code, "err", err)
	}
	return message
}

// redirectAfter answers a form post of the live page: back to it, with the error if the form was refused.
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
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (h handlers) createContest(w http.ResponseWriter, r *http.Request) {
	h.redirectSetup(w, r, h.doCreateContest(r))
}

func (h handlers) doCreateContest(r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	date := strings.TrimSpace(r.FormValue("date"))
	if h.Store.State().Contest.Name != "" {
		return refuse("contest_exists")
	}
	if name == "" {
		return refuse("contest_name")
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return refuse("contest_date")
	}
	_, err := h.Store.RecordAll(
		contest.ContestCreated{Name: name, Date: date},
		contest.ScreenKeyCreated{Key: newScreenKey()},
		contest.JudgePinSet{Pin: newJudgePin()},
	)
	return err
}

func (h handlers) addRound(w http.ResponseWriter, r *http.Request) {
	h.redirectSetup(w, r, h.doAddRound(r))
}

func (h handlers) doAddRound(r *http.Request) error {
	state := h.Store.State()
	name := strings.TrimSpace(r.FormValue("name"))
	pieces, piecesErr := strconv.Atoi(strings.TrimSpace(r.FormValue("piece_total")))
	minutes, minutesErr := strconv.Atoi(strings.TrimSpace(r.FormValue("time_limit_minutes")))
	switch {
	case state.Contest.Name == "":
		return refuse("no_contest")
	case name == "":
		return refuse("round_name")
	case findRoundByName(state, name) != nil:
		return refuse("round_name_used")
	case piecesErr != nil || pieces <= 0:
		return refuse("round_pieces")
	case minutesErr != nil || minutes <= 0:
		return refuse("round_time_limit")
	}
	_, err := h.Store.Record(contest.RoundAdded{
		RoundID:          nextRoundID(state),
		Name:             name,
		PieceTotal:       pieces,
		TimeLimitSeconds: minutes * 60,
	})
	return err
}

func nextRoundID(state contest.State) string {
	for n := len(state.Rounds) + 1; ; n++ {
		id := "r" + strconv.Itoa(n)
		if !slices.ContainsFunc(state.Rounds, func(r contest.Round) bool { return r.ID == id }) {
			return id
		}
	}
}

func findRoundByName(state contest.State, name string) *contest.Round {
	for i := range state.Rounds {
		if strings.EqualFold(state.Rounds[i].Name, name) {
			return &state.Rounds[i]
		}
	}
	return nil
}

func findRound(state contest.State, id string) *contest.Round {
	for i := range state.Rounds {
		if state.Rounds[i].ID == id {
			return &state.Rounds[i]
		}
	}
	return nil
}

func usedNumbers(teams []contest.Team) map[int]bool {
	used := map[int]bool{}
	for _, team := range teams {
		used[team.Number] = true
	}
	return used
}

func smallestUnused(used map[int]bool) int {
	n := 1
	for used[n] {
		n++
	}
	return n
}

func (h handlers) addTeam(w http.ResponseWriter, r *http.Request) {
	h.redirectSetup(w, r, h.doAddTeam(r))
}

func (h handlers) doAddTeam(r *http.Request) error {
	state := h.Store.State()
	names := strings.TrimSpace(r.FormValue("names"))
	roundID := r.FormValue("round_id")
	used := usedNumbers(state.Teams)
	number := 0
	if text := strings.TrimSpace(r.FormValue("number")); text != "" {
		parsed, err := strconv.Atoi(text)
		if err != nil || parsed <= 0 {
			return refuse("team_number")
		}
		if used[parsed] {
			return refuse("team_number_used")
		}
		number = parsed
	}
	switch {
	case names == "":
		return refuse("team_names")
	case findRound(state, roundID) == nil:
		return refuse("team_round")
	}
	if number == 0 {
		number = smallestUnused(used)
	}
	_, err := h.Store.Record(contest.TeamAdded{Number: number, Names: names, RoundID: roundID})
	return err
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
	h.redirectAfter(w, r, h.doCorrectStart(r))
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
	Teams []badge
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
	var view badgeView
	for _, team := range teams {
		b := badge{Number: team.Number, Names: team.Names}
		if round := findRound(state, team.RoundID); round != nil {
			b.Round = round.Name
		}
		view.Teams = append(view.Teams, b)
	}
	h.render(w, pickLang(w, r, "en"), "badges", view)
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
