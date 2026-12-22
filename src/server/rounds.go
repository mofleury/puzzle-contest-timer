package server

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The rounds view, the page at /: a card per round above one to-do list for all rounds, and each round's ranking in a
// side panel. The cards and the rankings are fragments the shared refresh script fetches again; the to-do list is
// fetched again by rounds.js, which keeps the lines the organizer is working on.

const (
	stageWaiting = "waiting"
	stageRunning = "running"
	stageOver    = "over"
	noRoundKey   = "none"
)

type roundsPage struct {
	Header   headerView
	Error    string
	Cards    []roundCard
	ToDo     toDoView
	Rankings []rankingPanel
}

type roundCard struct {
	ID           string
	Name         string
	Stage        string
	Teams        int
	LimitMinutes int
	StartTime    string
	StartMS      int64
	LimitMS      int64
	Elapsed      string
	Remaining    string
	ToDo         int
	FlagsLeft    int
	TeamsLeft    int
}

func (h handlers) addRounds(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.roundsPage)
	mux.HandleFunc("GET /rounds/cards", h.roundCardsPart)
	mux.HandleFunc("GET /rounds/todo", h.toDoPart)
	mux.HandleFunc("GET /rounds/ranking/{id}", h.rankingPart)
}

func (h handlers) roundsPage(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	now := time.Now()
	page := roundsPage{
		Header: h.header(lang, r, store, viewRounds),
		Error:  h.errorMessage(lang, r),
		Cards:  newRoundCards(state, now),
		ToDo:   h.newToDoView(lang, state, now),
	}
	for _, round := range state.Rounds {
		page.Rankings = append(page.Rankings, newRankingPanel(state, round))
	}
	h.render(w, lang, "rounds", page)
}

func (h handlers) roundCardsPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	h.renderPart(w, lang, "rounds", "round_cards", newRoundCards(store.State(), time.Now()))
}

func (h handlers) toDoPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	h.renderPart(w, lang, "rounds", "todo", h.newToDoView(lang, store.State(), time.Now()))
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

func newRoundCards(state contest.State, now time.Time) []roundCard {
	open := roundsOpen(state, now)
	teams := map[string]int{}
	for _, team := range state.Teams {
		teams[team.RoundID]++
	}
	var cards []roundCard
	for _, round := range state.Rounds {
		card := roundCard{
			ID: round.ID, Name: round.Name, Stage: roundStage(round, now), Teams: teams[round.ID],
			LimitMinutes: int(round.TimeLimit / time.Minute), LimitMS: round.TimeLimit.Milliseconds(),
			ToDo: open[round.ID].lines(), FlagsLeft: open[round.ID].flags, TeamsLeft: open[round.ID].teams,
		}
		if round.Started() {
			elapsed := min(now.Sub(round.Start()), round.TimeLimit)
			card.StartTime = laptopClock(round.Start())
			card.StartMS = round.Start().UnixMilli()
			card.Elapsed = clockText(max(elapsed, 0))
			card.Remaining = clockText(max(round.TimeLimit-elapsed, 0))
		}
		cards = append(cards, card)
	}
	return cards
}

func roundStage(round contest.Round, now time.Time) string {
	switch {
	case !round.Started():
		return stageWaiting
	case now.Before(round.Start().Add(round.TimeLimit)):
		return stageRunning
	default:
		return stageOver
	}
}

// teamsWithNoResult are a round's teams with neither a finish nor a count that counts nor an open flag, once its time
// limit is reached: those the judges still have to count.
func teamsWithNoResult(state contest.State, round contest.Round, flags []contest.Flag, now time.Time) []contest.RankedTeam {
	if roundStage(round, now) != stageOver {
		return nil
	}
	flagged := map[int]bool{}
	for _, f := range flags {
		flagged[f.Number] = true
	}
	var missing []contest.RankedTeam
	for _, team := range contest.Ranking(state, round.ID) {
		if !team.Finished && !team.Counted && !flagged[team.Number] {
			missing = append(missing, team)
		}
	}
	return missing
}

// openActions are what is left to do in a round: its open flags, and its teams with no result and no open flag.
type openActions struct {
	flags int
	teams int
}

// lines counts the to-do lines: one per flag, and one for the teams with no result, however many they are.
func (o openActions) lines() int {
	if o.teams > 0 {
		return o.flags + 1
	}
	return o.flags
}

// roundsOpen gives each round's open actions, by round ID, noRoundKey for the unknown numbers.
func roundsOpen(state contest.State, now time.Time) map[string]openActions {
	flags := contest.Flags(state)
	open := map[string]openActions{}
	for _, f := range flags {
		key := roundKey(f.RoundID)
		actions := open[key]
		actions.flags++
		open[key] = actions
	}
	for _, round := range state.Rounds {
		actions := open[round.ID]
		actions.teams = len(teamsWithNoResult(state, round, flags, now))
		open[round.ID] = actions
	}
	return open
}

func roundKey(roundID string) string {
	if roundID == "" {
		return noRoundKey
	}
	return roundID
}

// openToDo is the count the header shows: every line of the rounds view's to-do list.
func openToDo(state contest.State, now time.Time) int {
	total := 0
	for _, actions := range roundsOpen(state, now) {
		total += actions.lines()
	}
	return total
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
}

type flagOtherRow struct {
	ReportID string
	Judge    string
	Time     string
	Elapsed  string
	Pieces   int
	Mode     string
}

// newToDoView lists the unknown numbers first, then round by round each round's flags oldest first and its line of
// teams with no result, so a new line lands at the end of its round's flags and the lines above it never move.
func (h handlers) newToDoView(lang string, state contest.State, now time.Time) toDoView {
	flags := contest.Flags(state)
	byRound := map[string][]contest.Flag{}
	for _, f := range flags {
		byRound[roundKey(f.RoundID)] = append(byRound[roundKey(f.RoundID)], f)
	}
	names := teamNames(state)
	var view toDoView
	noRound := h.tr(lang, "todo.no_round")
	for _, f := range byRound[noRoundKey] {
		view.Lines = append(view.Lines, h.flagLine(lang, state, names, f, noRoundKey, noRound))
	}
	view.Filters = append(view.Filters, toDoFilter{Key: noRoundKey, Name: noRound, Count: len(byRound[noRoundKey])})
	for _, round := range state.Rounds {
		count := 0
		for _, f := range byRound[round.ID] {
			view.Lines = append(view.Lines, h.flagLine(lang, state, names, f, round.ID, round.Name))
			count++
		}
		if missing := teamsWithNoResult(state, round, flags, now); len(missing) > 0 {
			line := toDoLine{ID: "todo-missing-" + round.ID, RoundKey: round.ID, RoundName: round.Name}
			for _, team := range missing {
				line.Missing = append(line.Missing, missingTeam{
					ID: "todo-team-" + strconv.Itoa(team.Number), Number: team.Number, Names: team.Names,
					NumberURL: numberLogURL(round.ID, team.Number),
				})
			}
			view.Lines = append(view.Lines, line)
			count++
		}
		if count > 0 || round.Started() {
			view.Filters = append(view.Filters, toDoFilter{Key: round.ID, Name: round.Name, Count: count})
		}
	}
	view.Total = len(view.Lines)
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
	if f.Code == contest.FlagUnknown {
		row.AddTeam = "/setup/teams?team=new&number=" + strconv.Itoa(f.Number)
	}
	if !f.LimitEnd.IsZero() {
		row.Start, row.LimitEnd = laptopClock(f.Start), laptopClock(f.LimitEnd)
	}
	return toDoLine{ID: "todo-" + f.ReportID, RoundKey: key, RoundName: roundName, Flag: row}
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
