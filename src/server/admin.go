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
	"no_contest":            nil,
	"contest_exists":        nil,
	"contest_name":          nil,
	"contest_date":          nil,
	"round_name":            nil,
	"round_name_used":       nil,
	"round_pieces":          nil,
	"round_time_limit":      nil,
	"team_names":            nil,
	"team_locked":           {"number"},
	"round_locked":          {"round"},
	"participant_name":      nil,
	"participant_name_used": {"name"},
	"participant_twice":     {"name", "round"},
	"team_round":            nil,
	"team_number":           nil,
	"team_number_used":      nil,
	"round_unknown":         nil,
	"start_time":            nil,
	"start_not_started":     nil,
	"csv_unreadable":        nil,
	"csv_header":            nil,
	"csv_empty":             nil,
	"csv_format":            {"line"},
	"csv_missing_names":     {"line"},
	"csv_bad_number":        {"line"},
	"csv_unknown_round":     {"line", "round"},
	"csv_duplicate_number":  {"line", "number"},
	"judge_unknown":         nil,
	"item_unknown":          nil,
	"item_not_finish":       nil,
	"item_number":           nil,
	"item_time":             nil,
	"add_number":            nil,
	"add_time":              nil,
	"add_pieces":            nil,
	"add_mode":              nil,
}

type adminView struct {
	Header     headerView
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
	view := adminView{Header: h.header(lang, r, viewSetup), Contest: state.Contest, HasContest: state.Contest.Name != "", JudgePin: state.JudgePin, Number: r.URL.Query().Get("number")}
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
	// Logged before the setup is saved, so a contest never exists without them; a retry after a crash keeps them.
	_, err := h.Store.RecordFrom(func(state contest.State) []contest.Payload {
		var missing []contest.Payload
		if state.ScreenKey == "" {
			missing = append(missing, contest.ScreenKeyCreated{Key: newScreenKey()})
		}
		if state.JudgePin == "" {
			missing = append(missing, contest.JudgePinSet{Pin: newJudgePin()})
		}
		return missing
	})
	if err != nil {
		return err
	}
	_, err = h.Store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		if setup.Contest.Name != "" {
			return setup, refuse("contest_exists")
		}
		setup.Contest = contest.Contest{Name: name, Date: date}
		return setup, nil
	})
	return err
}

func (h handlers) addRound(w http.ResponseWriter, r *http.Request) {
	h.redirectSetup(w, r, h.doAddRound(r))
}

// doAddRound leaves the round's own rules to the setup: a number that cannot be read is 0, which it refuses.
func (h handlers) doAddRound(r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	pieces, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("piece_total")))
	minutes, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("time_limit_minutes")))
	_, err := h.Store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		if setup.Contest.Name == "" {
			return setup, refuse("no_contest")
		}
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{
			ID:               setup.NewRoundID(),
			Name:             name,
			PieceTotal:       pieces,
			TimeLimitSeconds: minutes * 60,
		})
		return setup, nil
	})
	return err
}

func findRound(state contest.State, id string) *contest.Round {
	for i := range state.Rounds {
		if state.Rounds[i].ID == id {
			return &state.Rounds[i]
		}
	}
	return nil
}

func usedNumbers(teams []contest.TeamSetup) map[int]bool {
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

// doAddTeam reads the names as the team's participants, separated by commas.
func (h handlers) doAddTeam(r *http.Request) error {
	members := participantNames(r.FormValue("names"))
	roundID := r.FormValue("round_id")
	number := 0
	if text := strings.TrimSpace(r.FormValue("number")); text != "" {
		parsed, err := strconv.Atoi(text)
		if err != nil || parsed <= 0 {
			return refuse("team_number")
		}
		number = parsed
	}
	if len(members) == 0 {
		return refuse("team_names")
	}
	_, err := h.Store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		if number == 0 {
			number = smallestUnused(usedNumbers(setup.Teams))
		}
		return setup.WithTeam(number, roundID, members...), nil
	})
	return err
}

func participantNames(text string) []string {
	var names []string
	for name := range strings.SplitSeq(text, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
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
