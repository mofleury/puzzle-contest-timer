package server

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The views of the live page's parts, built from the state and the events (for arrival times).

const (
	activityLimit   = 50
	lateArrival     = 30 * time.Second
	clockGapLimitMS = 1000
)

type flagsView struct {
	Groups []flagGroup
}

type flagGroup struct {
	Round string
	Flags []flagRow
}

type flagRow struct {
	Code       string
	Item       string
	ItemID     string
	Number     int
	Names      string
	Judge      string
	Time       string
	Elapsed    string
	Pieces     int
	Mode       string
	Limit      string
	LimitEnd   string
	Other      flagOtherRow
	HistoryURL string
	TeamURL    string
}

type flagOtherRow struct {
	ItemID  string
	Judge   string
	Time    string
	Elapsed string
	Pieces  int
	Mode    string
}

func (h handlers) newFlagsView(lang string, state contest.State) flagsView {
	names := teamNames(state)
	byRound := map[string][]flagRow{}
	for _, f := range contest.Flags(state) {
		row := flagRow{
			Code: f.Code, Item: f.Item, ItemID: f.ItemID, Number: f.Number, Names: names[f.Number],
			Judge: h.judgeName(lang, state, f.Judge), Time: laptopClock(f.Time), Elapsed: clockText(f.Elapsed),
			Limit: clockText(f.TimeLimit), HistoryURL: historyItemURL(f.ItemID), TeamURL: historyTeamURL(f.Number),
			Other: flagOtherRow{
				ItemID: f.Other.ItemID, Judge: h.judgeName(lang, state, f.Other.Judge), Time: laptopClock(f.Other.Time),
				Elapsed: clockText(f.Other.Elapsed), Pieces: f.Other.Pieces, Mode: f.Other.Mode,
			},
		}
		if !f.LimitEnd.IsZero() {
			row.LimitEnd = laptopClock(f.LimitEnd)
		}
		if c, ok := state.Counts[f.ItemID]; ok {
			row.Pieces, row.Mode = c.Pieces, c.Mode
		}
		byRound[f.RoundID] = append(byRound[f.RoundID], row)
	}
	var view flagsView
	if rows := byRound[""]; len(rows) > 0 {
		view.Groups = append(view.Groups, flagGroup{Round: h.tr(lang, "live.unknown_numbers"), Flags: rows})
	}
	for _, round := range state.Rounds {
		if rows := byRound[round.ID]; len(rows) > 0 {
			view.Groups = append(view.Groups, flagGroup{Round: round.Name, Flags: rows})
		}
	}
	return view
}

type rankingView struct {
	Rounds []rankingRound
}

type rankingRound struct {
	ID        string
	Name      string
	OpenFlags int
	Rows      []rankingRow
}

type rankingRow struct {
	Rank         int
	Number       int
	Names        string
	Finished     bool
	LateAccepted bool
	Time         string
	TapTime      string
	Counted      bool
	PiecesPlaced int
	Flagged      bool
	ItemURL      string
	TeamURL      string
}

func newRankingView(state contest.State) rankingView {
	var view rankingView
	for _, round := range state.Rounds {
		flags := contest.RoundFlags(state, round.ID)
		flagged := map[int]bool{}
		for _, f := range flags {
			flagged[f.Number] = true
		}
		out := rankingRound{ID: round.ID, Name: round.Name, OpenFlags: len(flags)}
		for _, team := range contest.Ranking(state, round.ID) {
			row := rankingRow{
				Rank: team.Rank, Number: team.Number, Names: team.Names, Finished: team.Finished,
				LateAccepted: team.LateAccepted, Time: clockText(team.Elapsed), Counted: team.Counted,
				PiecesPlaced: team.PiecesPlaced, Flagged: flagged[team.Number], TeamURL: historyTeamURL(team.Number),
			}
			switch {
			case team.Finished:
				row.ItemURL = historyItemURL(team.FinishID)
				row.TapTime = tapTimeIfChanged(state, round, team.FinishID)
			case team.Counted:
				row.ItemURL = historyItemURL(team.CountID)
			}
			out.Rows = append(out.Rows, row)
		}
		view.Rounds = append(view.Rounds, out)
	}
	return view
}

// tapTimeIfChanged is the judge tap time, as elapsed time, of a finish whose time was adjusted or corrected.
func tapTimeIfChanged(state contest.State, round contest.Round, finishID string) string {
	finish := state.Finishes[finishID]
	if finish.AdjustedTime.IsZero() && !state.Decisions[finishID].Time.Made {
		return ""
	}
	tapped := contest.Finish{TapTime: finish.TapTime}
	return clockText(contest.Elapsed(round, tapped))
}

type activityView struct {
	Rows []activityRow
}

type activityRow struct {
	Kind        string
	ID          string
	Number      int
	Names       string
	Judge       string
	Time        string
	Arrived     string
	Late        bool
	LateMinutes int
	LateSeconds int
	Pieces      int
	Mode        string
	FlagCode    string
	Discarded   bool
	Cancelled   bool
	HistoryURL  string
}

const (
	kindFinish = "finish"
	kindCount  = "count"
	kindCancel = "cancel"
)

func (h handlers) newActivityView(lang string, state contest.State, events []contest.Event) activityView {
	names := teamNames(state)
	flags := contest.FlagByItem(state)
	ordered := slices.Clone(events)
	slices.Reverse(ordered)
	slices.SortStableFunc(ordered, func(a, b contest.Event) int { return b.At.Compare(a.At) })

	var view activityView
	for _, e := range ordered {
		row, ok := h.activityRow(lang, state, e)
		if !ok {
			continue
		}
		row.Names = names[row.Number]
		row.FlagCode = flags[row.ID].Code
		row.HistoryURL = historyItemURL(row.ID)
		view.Rows = append(view.Rows, row)
		if len(view.Rows) == activityLimit {
			break
		}
	}
	return view
}

func (h handlers) activityRow(lang string, state contest.State, e contest.Event) (activityRow, bool) {
	var row activityRow
	var phoneTime time.Time
	switch p := e.Payload.(type) {
	case contest.FinishRecorded:
		row = activityRow{Kind: kindFinish, ID: p.FinishID, Number: p.Number, Judge: p.Judge}
		phoneTime = p.TapTime
	case contest.FinishAdded:
		row = activityRow{Kind: kindFinish, ID: p.FinishID, Number: p.Number, Judge: contest.Organizer, Time: laptopClock(p.Time)}
	case contest.CountRecorded:
		row = activityRow{Kind: kindCount, ID: p.ID, Number: p.Number, Judge: p.Judge, Pieces: p.Pieces, Mode: p.Mode}
		phoneTime = p.CountedAt
	case contest.CountAdded:
		row = activityRow{Kind: kindCount, ID: p.ID, Number: p.Number, Judge: contest.Organizer, Pieces: p.Pieces, Mode: p.Mode, Time: laptopClock(e.At)}
	case contest.FinishCancelled:
		row = activityRow{Kind: kindCancel, ID: p.FinishID, Judge: p.Judge}
		row.Number = state.Finishes[p.FinishID].Number
	default:
		return activityRow{}, false
	}
	row.Arrived = laptopClock(e.At)
	if !phoneTime.IsZero() {
		row.Time = laptopClock(phoneTime)
		if delay := e.At.Sub(phoneTime); delay > lateArrival {
			row.Late, row.LateMinutes, row.LateSeconds = true, int(delay/time.Minute), int(delay/time.Second)
		}
	}
	if row.Kind == kindFinish {
		if d, ok := state.Decisions[row.ID]; ok && d.Number.Made {
			row.Number = d.Number.Value
		}
		_, row.Cancelled = state.Cancels[row.ID]
	}
	if row.Kind != kindCancel {
		row.Discarded = state.Decisions[row.ID].Discarded.Value
	}
	row.Judge = h.judgeName(lang, state, row.Judge)
	return row, true
}

type judgesView struct {
	Rows []judgeRow
}

type judgeRow struct {
	ID          string
	RowID       string
	Name        string
	SignedInAt  string
	LastMessage string
	ClockGap    string
	ClockGapBad bool
	HasGap      bool
	Items       int
}

func (h handlers) newJudgesView(state contest.State, events []contest.Event) judgesView {
	type seen struct {
		last   time.Time
		items  int
		gapMS  int
		hasGap bool
	}
	byJudge := map[string]*seen{}
	touch := func(judge string, at time.Time) *seen {
		s := byJudge[judge]
		if s == nil {
			s = &seen{}
			byJudge[judge] = s
		}
		s.items++
		if at.After(s.last) {
			s.last = at
		}
		return s
	}
	for _, e := range events {
		switch p := e.Payload.(type) {
		case contest.FinishRecorded:
			s := touch(p.Judge, e.At)
			s.gapMS, s.hasGap = p.ClockGapMS, true
		case contest.FinishCancelled:
			touch(p.Judge, e.At)
		case contest.CountRecorded:
			touch(p.Judge, e.At)
		}
	}
	var view judgesView
	for _, judge := range contest.SignedInJudges(state) {
		row := judgeRow{ID: judge.ID, RowID: judgeRowID(judge.ID), Name: judge.Name, SignedInAt: laptopClock(judge.SignedInAt)}
		if s := byJudge[judge.ID]; s != nil {
			row.Items = s.items
			row.LastMessage = laptopClock(s.last)
			if s.hasGap {
				row.HasGap = true
				row.ClockGap = fmt.Sprintf("%+.1f s", float64(s.gapMS)/1000)
				row.ClockGapBad = s.gapMS > clockGapLimitMS || s.gapMS < -clockGapLimitMS
			}
		}
		view.Rows = append(view.Rows, row)
	}
	return view
}

// exportRound is the round's ranking as a CSV file Excel opens in a French locale: UTF-8 with a BOM, semicolons.
func (h handlers) exportRound(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Store.State()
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
