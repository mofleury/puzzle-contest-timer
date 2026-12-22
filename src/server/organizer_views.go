package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
)

// The results exports, built from the state and the events (for arrival times).

const (
	clockGapLimitMS = 1000
)

// tapTimeIfChanged is the judge tap time, as elapsed time, of a finish whose time was adjusted or corrected.
func tapTimeIfChanged(state contest.State, round contest.Round, finishID string) string {
	finish, _ := state.Report(finishID)
	if !finish.TimeChanged {
		return ""
	}
	return clockText(contest.Elapsed(round, finish.TapTime))
}

func (h handlers) exportRound(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Contests.Current().State()
	roundID, ok := strings.CutSuffix(r.PathValue("file"), ".csv")
	round := findRound(state, roundID)
	if !ok || round == nil {
		http.NotFound(w, r)
		return
	}
	writeCSV(w, roundID+".csv", h.resultsHeader(lang), h.resultRows(lang, state, *round))
}

// exportResults is one table for all the started rounds, so that it is filtered, sorted and pasted at once.
func (h handlers) exportResults(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Contests.Current().State()
	var rows [][]string
	for _, round := range state.Rounds {
		if round.Started() {
			rows = append(rows, h.resultRows(lang, state, round)...)
		}
	}
	filename := contests.Slug(state.Contest.Name) + "-" + h.tr(lang, "export.file") + ".csv"
	writeCSV(w, filename, h.resultsHeader(lang), rows)
}

func (h handlers) resultsHeader(lang string) []string {
	return []string{
		h.tr(lang, "export.round"), h.tr(lang, "export.rank"), h.tr(lang, "export.number"),
		h.tr(lang, "export.team_name"), h.tr(lang, "export.participants"),
		h.tr(lang, "export.time"), h.tr(lang, "export.pieces"), h.tr(lang, "export.flagged"),
	}
}

// resultRows is the round's ranking in the columns of resultsHeader.
func (h handlers) resultRows(lang string, state contest.State, round contest.Round) [][]string {
	flagged := map[int]bool{}
	for _, f := range contest.RoundFlags(state, round.ID) {
		flagged[f.Number] = true
	}
	teams := map[int]contest.Team{}
	for _, team := range state.Teams {
		teams[team.Number] = team
	}
	var rows [][]string
	for _, ranked := range contest.Ranking(state, round.ID) {
		team := teams[ranked.Number]
		var rank, teamName, elapsed, pieces, flag string
		if ranked.Rank > 0 {
			rank = strconv.Itoa(ranked.Rank)
		}
		if len(team.Members) > 1 {
			teamName = team.Name
		}
		if ranked.Finished {
			elapsed = clockText(ranked.Elapsed)
		} else if ranked.Counted {
			pieces = strconv.Itoa(ranked.PiecesPlaced)
		}
		if flagged[ranked.Number] {
			flag = h.tr(lang, "export.yes")
		}
		rows = append(rows, []string{
			round.Name, rank, strconv.Itoa(ranked.Number), teamName, strings.Join(team.Members, ", "), elapsed, pieces, flag,
		})
	}
	return rows
}
