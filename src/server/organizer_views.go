package server

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The round export, built from the state and the events (for arrival times).

const (
	clockGapLimitMS = 1000
)

// tapTimeIfChanged is the judge tap time, as elapsed time, of a finish whose time was adjusted or corrected.
func tapTimeIfChanged(state contest.State, round contest.Round, finishID string) string {
	finish := state.Finishes[finishID]
	if finish.AdjustedTime.IsZero() && !state.Decisions[finishID].Time.Made {
		return ""
	}
	tapped := contest.Finish{TapTime: finish.TapTime}
	return clockText(contest.Elapsed(round, tapped))
}

// exportRound is the round's ranking as a CSV file Excel opens in a French locale: UTF-8 with a BOM, semicolons.
func (h handlers) exportRound(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	roundID, ok := strings.CutSuffix(r.PathValue("file"), ".csv")
	if !ok || findRound(state, roundID) == nil {
		http.NotFound(w, r)
		return
	}
	flagged := map[int]bool{}
	for _, f := range contest.RoundFlags(state, roundID) {
		flagged[f.Number] = true
	}
	var body bytes.Buffer
	body.WriteString("\xEF\xBB\xBF")
	out := csv.NewWriter(&body)
	out.Comma = ';'
	out.UseCRLF = true
	out.Write([]string{
		h.tr(lang, "export.rank"), h.tr(lang, "export.number"), h.tr(lang, "export.names"),
		h.tr(lang, "export.time"), h.tr(lang, "export.pieces"), h.tr(lang, "export.flagged"),
	})
	for _, team := range contest.Ranking(state, roundID) {
		record := []string{"", fmt.Sprint(team.Number), team.Names, "", "", ""}
		if team.Rank > 0 {
			record[0] = fmt.Sprint(team.Rank)
		}
		if team.Finished {
			record[3] = clockText(team.Elapsed)
		} else if team.Counted {
			record[4] = fmt.Sprint(team.PiecesPlaced)
		}
		if flagged[team.Number] {
			record[5] = h.tr(lang, "export.yes")
		}
		out.Write(record)
	}
	out.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", roundID+".csv"))
	body.WriteTo(w)
}
