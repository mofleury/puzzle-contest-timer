package server

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The rounds view, the page at /: a card per round above one to-do list for all rounds, and each round's ranking in a
// side panel. The cards and the rankings are fragments the shared refresh script fetches again; the to-do list is
// fetched again by rounds.js, which keeps the lines the organizer is working on.

const noRoundKey = "none"

type roundsPage struct {
	Header   headerView
	Error    string
	Cards    []roundCard
	Start    startDialog
	Results  resultsExport
	ToDo     toDoView
	Rankings []rankingPanel
}

// resultsExport is what the button exporting every started round's results shows. OpenFlags counts the flags with no
// round too: an unknown number may be the finish a ranked team lacks.
type resultsExport struct {
	Ready     bool
	OpenFlags int
}

type roundCard struct {
	ID           string
	Name         string
	Stage        contest.Stage
	Teams        int
	LimitMinutes int
	StartTime    string
	StartMS      int64
	LimitMS      int64
	Elapsed      string
	Remaining    string
	ToDo         int
}

func (h handlers) addRounds(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.roundsPage)
	mux.HandleFunc("GET /rounds/cards", h.roundCardsPart)
	mux.HandleFunc("GET /rounds/results-button", h.resultsPart("results_button"))
	mux.HandleFunc("GET /rounds/results-warning", h.resultsPart("results_warning"))
	mux.HandleFunc("GET /rounds/todo", h.toDoPart)
	mux.HandleFunc("GET /rounds/ranking/{id}", h.rankingPart)
}

func (h handlers) roundsPage(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	now := h.Now()
	toDo := contest.ToDoAt(state, now)
	page := roundsPage{
		Header:  h.header(lang, r, store, viewRounds),
		Error:   h.refusalIn(lang, r.URL.Query()),
		Cards:   newRoundCards(state, toDo, now),
		Start:   h.newStartDialog(lang, store, state, now),
		Results: newResultsExport(state),
		ToDo:    h.newToDoView(lang, state, toDo),
	}
	for _, round := range state.Rounds {
		page.Rankings = append(page.Rankings, newRankingPanel(state, round))
	}
	h.render(w, lang, "rounds", page)
}

func (h handlers) roundCardsPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state, now := store.State(), h.Now()
	h.renderPart(w, lang, "rounds", "round_cards", newRoundCards(state, contest.ToDoAt(state, now), now))
}

func (h handlers) resultsPart(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store := h.Contests.Current()
		lang := pickLang(w, r, "en")
		h.renderPart(w, lang, "rounds", name, newResultsExport(store.State()))
	}
}

func newResultsExport(state contest.State) resultsExport {
	return resultsExport{Ready: slices.ContainsFunc(state.Rounds, contest.Round.Started), OpenFlags: len(contest.Flags(state))}
}

func (h handlers) toDoPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	h.renderPart(w, lang, "rounds", "todo", h.newToDoView(lang, state, contest.ToDoAt(state, h.Now())))
}

func (h handlers) rankingPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	round := findRound(state, r.PathValue("id"))
	if round == nil {
		http.NotFound(w, r)
		return
	}
	h.renderPart(w, lang, "rounds", "ranking_table", newRankingPanel(state, *round))
}

func teamCounts(state contest.State) map[string]int {
	teams := map[string]int{}
	for _, team := range state.Teams {
		teams[team.RoundID]++
	}
	return teams
}

func newRoundCards(state contest.State, toDo contest.ToDo, now time.Time) []roundCard {
	teams := teamCounts(state)
	var cards []roundCard
	for _, round := range state.Rounds {
		card := roundCard{
			ID: round.ID, Name: round.Name, Stage: round.Stage(now), Teams: teams[round.ID],
			LimitMinutes: int(round.TimeLimit / time.Minute), LimitMS: round.TimeLimit.Milliseconds(),
			ToDo: toDo.InRound(round.ID),
		}
		if round.Started() {
			elapsed := min(now.Sub(round.Start()), round.TimeLimit)
			card.StartTime = laptopClock(round.Start())
			card.StartMS = round.Start().UnixMilli()
			card.Elapsed = clockText(max(elapsed, 0))
			card.Remaining = timeLeftText(round, now)
		}
		cards = append(cards, card)
	}
	return cards
}

func roundKey(roundID string) string {
	if roundID == "" {
		return noRoundKey
	}
	return roundID
}

// numberLogURL leads from a team's number to its events in the log; an unknown number has no round.
func numberLogURL(roundID string, number int) string {
	query := "number=" + strconv.Itoa(number) + "&back=/"
	if roundID != "" {
		query = "round=" + url.QueryEscape(roundID) + "&" + query
	}
	return "/log?" + query
}

type toDoView struct {
	Total   int
	Filters []toDoFilter
	Lines   []toDoLine
}

type toDoFilter struct {
	Key   string
	Name  string
	Count int
}

// toDoLine is a flag, or the teams of a round with no result when Missing is set.
type toDoLine struct {
	ContestID string
	ID        string
	RoundKey  string
	RoundName string
	Flag      flagRow
	Missing   []missingTeam
}

type missingTeam struct {
	ID        string
	Number    int
	Names     string
	NumberURL string
}

type flagRow struct {
	Code       string
	ReportKind string
	ReportID   string
	Version    string
	Number     int
	Names      string
	NumberURL  string
	AddTeam    string
	Judge      string
	Time       string
	Elapsed    string
	Pieces     int
	Mode       string
	Limit      string
	Start      string
	LimitEnd   string
	Other      flagOtherRow
	// Clock is set when the finish time is uncertain, whatever the flag.
	Clock *clockDoubt
}

// clockDoubt is a finish whose phone's clock may have moved before the tap: the gap its time was corrected with, the
// one measured next and the tap time that one would give.
type clockDoubt struct {
	PhoneTime string
	Gap       string
	NextGap   string
	TapTime   string
}

type flagOtherRow struct {
	ReportID string
	Judge    string
	Time     string
	Elapsed  string
	Pieces   int
	Mode     string
}

func (h handlers) newToDoView(lang string, state contest.State, toDo contest.ToDo) toDoView {
	noRound := h.tr(lang, "todo.no_round")
	roundNames := map[string]string{"": noRound}
	view := toDoView{
		Total:   toDo.Total(),
		Filters: []toDoFilter{{Key: noRoundKey, Name: noRound, Count: toDo.InRound("")}},
	}
	for _, round := range state.Rounds {
		roundNames[round.ID] = round.Name
		if count := toDo.InRound(round.ID); count > 0 || round.Started() {
			view.Filters = append(view.Filters, toDoFilter{Key: round.ID, Name: round.Name, Count: count})
		}
	}
	names := teamNames(state)
	for _, line := range toDo.Lines {
		key, roundName := roundKey(line.RoundID), roundNames[line.RoundID]
		if line.Flag != nil {
			view.Lines = append(view.Lines, h.flagLine(lang, state, names, *line.Flag, key, roundName))
		} else {
			view.Lines = append(view.Lines, noResultLine(state.ContestID, line, key, roundName))
		}
	}
	return view
}

func noResultLine(contestID string, line contest.ToDoLine, key, roundName string) toDoLine {
	view := toDoLine{ContestID: contestID, ID: "todo-missing-" + line.RoundID, RoundKey: key, RoundName: roundName}
	for _, team := range line.NoResult {
		view.Missing = append(view.Missing, missingTeam{
			ID: "todo-team-" + strconv.Itoa(team.Number), Number: team.Number, Names: team.Names,
			NumberURL: numberLogURL(line.RoundID, team.Number),
		})
	}
	return view
}

func (h handlers) flagLine(lang string, state contest.State, names map[int]string, f contest.Flag, key, roundName string) toDoLine {
	report, _ := state.Report(f.ReportID)
	row := flagRow{
		Code: f.Code, ReportKind: f.ReportKind, ReportID: f.ReportID, Version: report.Version,
		Number: f.Number, Names: names[f.Number],
		NumberURL: numberLogURL(f.RoundID, f.Number),
		Judge:     h.judgeName(lang, state, f.Judge), Time: laptopClock(f.Time), Elapsed: clockText(f.Elapsed),
		Pieces: report.Pieces, Mode: report.Mode, Limit: clockText(f.TimeLimit),
		Other: flagOtherRow{
			ReportID: f.Other.ReportID, Judge: h.judgeName(lang, state, f.Other.Judge), Time: laptopClock(f.Other.Time),
			Elapsed: clockText(f.Other.Elapsed), Pieces: f.Other.Pieces, Mode: f.Other.Mode,
		},
	}
	if report.UncertainTime {
		row.Clock = &clockDoubt{
			PhoneTime: laptopClock(report.PhoneTapTime),
			Gap:       h.clockGapWords(lang, report.ClockGap), NextGap: h.clockGapWords(lang, report.NextClockGap),
			TapTime: laptopClock(report.PhoneTapTime.Add(-report.NextClockGap.Duration())),
		}
	}
	if f.Code == contest.FlagUnknown {
		row.AddTeam = "/setup/teams?team=new&number=" + strconv.Itoa(f.Number)
	}
	if !f.LimitEnd.IsZero() {
		row.Start, row.LimitEnd = laptopClock(f.Start), laptopClock(f.LimitEnd)
	}
	return toDoLine{ContestID: state.ContestID, ID: "todo-" + f.ReportID, RoundKey: key, RoundName: roundName, Flag: row}
}

type rankingPanel struct {
	ID        string
	Name      string
	Started   bool
	StartTime string
	Corrected bool
	Note      string
	OpenFlags int
	Rows      []rankingRow
}

type rankingRow struct {
	Rank         int
	Number       int
	Names        string
	NumberURL    string
	Finished     bool
	LateAccepted bool
	Time         string
	TapTime      string
	Counted      bool
	PiecesPlaced int
	FlagLine     string
}

func newRankingPanel(state contest.State, round contest.Round) rankingPanel {
	flags := contest.RoundFlags(state, round.ID)
	flagLine := map[int]string{}
	for _, f := range flags {
		if _, seen := flagLine[f.Number]; !seen {
			flagLine[f.Number] = "todo-" + f.ReportID
		}
	}
	panel := rankingPanel{
		ID: round.ID, Name: round.Name, Started: round.Started(), Corrected: round.StartCorrected,
		Note: round.StartNote, OpenFlags: len(flags),
	}
	if round.Started() {
		panel.StartTime = laptopClock(round.Start())
	}
	for _, team := range contest.Ranking(state, round.ID) {
		row := rankingRow{
			Rank: team.Rank, Number: team.Number, Names: team.Names, NumberURL: numberLogURL(round.ID, team.Number),
			Finished: team.Finished, LateAccepted: team.LateAccepted, Time: clockText(team.Elapsed),
			Counted: team.Counted, PiecesPlaced: team.PiecesPlaced, FlagLine: flagLine[team.Number],
		}
		if team.Finished {
			row.TapTime = tapTimeIfChanged(state, round, team.FinishID)
		}
		panel.Rows = append(panel.Rows, row)
	}
	return panel
}
