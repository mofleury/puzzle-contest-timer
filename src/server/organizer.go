package server

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The decisions and additions by hand answer the rounds view's fetches in JSON, and a plain form post with a redirect.

func (h handlers) addOrganizer(mux *http.ServeMux) {
	h.addRounds(mux)
	mux.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusFound) })
	mux.HandleFunc("POST /reports/{id}/{action}", h.form("/", h.decideReport))
	mux.HandleFunc("POST /add/finish", h.form("/", h.addFinish))
	mux.HandleFunc("POST /add/count", h.form("/", h.addCount))
	mux.HandleFunc("GET /export/results.csv", h.exportResults)
	mux.HandleFunc("GET /export/{file}", h.exportRound)
	h.addHistory(mux)
	h.addHeader(mux)
}

// decided is the answer to a decision fetched by the rounds view: what was decided, and the request that undoes it.
type decided struct {
	Done string      `json:"done"`
	Undo *undoAction `json:"undo,omitempty"`
}

// refused is the answer to a decision not recorded. Stale is set when the report was corrected since the page showed it.
type refused struct {
	Error string `json:"error"`
	Stale bool   `json:"stale,omitempty"`
}

type undoAction struct {
	URL    string            `json:"url"`
	Fields map[string]string `json:"fields"`
}

// undoRequest is the form that sends an Undo back, with only what the decision needs.
func undoRequest(reportID string, undo *contest.Decision) *undoAction {
	if undo == nil {
		return nil
	}
	fields := map[string]string{}
	if undo.Version != "" {
		fields["version"] = undo.Version
	}
	if undo.Number > 0 {
		fields["number"] = strconv.Itoa(undo.Number)
	}
	if !undo.Time.IsZero() {
		fields["at"] = undo.Time.Format(time.RFC3339Nano)
	}
	return &undoAction{URL: "/reports/" + url.PathEscape(reportID) + "/" + string(undo.Action), Fields: fields}
}

func (h handlers) decideReport(f organizerForm) (outcome, error) {
	decision := contest.Decision{
		Action:    contest.Action(f.PathValue("action")),
		Version:   f.FormValue("version"),
		Number:    numberOr(f.Request, "number", 0),
		TimeOfDay: f.FormValue("time"),
		Note:      strings.TrimSpace(f.FormValue("note")),
	}
	if at := f.FormValue("at"); at != "" {
		exact, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return outcome{}, refuse("report_time")
		}
		decision.Time = exact
	}
	result, err := f.Store.Decide(f.PathValue("id"), decision)
	if err != nil {
		return outcome{}, err
	}
	return outcome{Decided: decided{
		Done: h.doneText(f.Lang, decision.Action, result, f.FormValue("as") == "earlier"),
		Undo: undoRequest(result.Report.ID, result.Undo),
	}}, nil
}

// numberOr reads a whole number field; unreadable is a value the contest refuses, given for one that cannot be read.
func numberOr(r *http.Request, name string, unreadable int) int {
	n, err := strconv.Atoi(strings.TrimSpace(r.FormValue(name)))
	if err != nil {
		return unreadable
	}
	return n
}

// doneText says what was decided; restoring and withdrawing an acceptance have no text.
func (h handlers) doneText(lang string, action contest.Action, result contest.Decided, earlierFinish bool) string {
	switch action {
	case contest.Discard:
		if earlierFinish && result.Report.Kind == contest.ReportFinish {
			return h.tr(lang, "todo.done.discarded_earlier")
		}
		return h.tr(lang, "todo.done.discarded_"+result.Report.Kind)
	case contest.Accept:
		return h.tr(lang, "todo.done.accepted_"+result.Report.Kind)
	case contest.CorrectNumber:
		return h.tr(lang, "todo.done.number", "number", result.Report.Number)
	case contest.CorrectTime:
		return h.finishTimeText(lang, "todo.done.time", result)
	}
	return ""
}

// finishTimeText words a finish time, with its elapsed time when it has one.
func (h handlers) finishTimeText(lang, key string, result contest.Decided) string {
	at := laptopClock(result.Report.Time)
	if !result.HasElapsed {
		return h.tr(lang, key, "time", at)
	}
	return h.tr(lang, key+"_elapsed", "time", at, "elapsed", clockText(result.Elapsed))
}

func (h handlers) addFinish(f organizerForm) (outcome, error) {
	result, err := f.Store.AddFinish(numberOr(f.Request, "number", 0), f.FormValue("time"), strings.TrimSpace(f.FormValue("note")))
	if err != nil {
		return outcome{}, err
	}
	return outcome{Decided: decided{Done: h.finishTimeText(f.Lang, "todo.done.finish_added", result), Undo: undoRequest(result.Report.ID, result.Undo)}}, nil
}

func (h handlers) addCount(f organizerForm) (outcome, error) {
	result, err := f.Store.AddCount(numberOr(f.Request, "number", 0), numberOr(f.Request, "pieces", -1), f.FormValue("mode"), strings.TrimSpace(f.FormValue("note")))
	if err != nil {
		return outcome{}, err
	}
	return outcome{Decided: decided{Done: h.tr(f.Lang, "todo.done.count_added"), Undo: undoRequest(result.Report.ID, result.Undo)}}, nil
}

// tr translates for a view built in Go; a missing key is a bug, logged.
func (h handlers) tr(lang, key string, args ...any) string {
	text, err := h.Web.Translate(lang, key, args...)
	if err != nil {
		h.Log.Error("cannot translate", "key", key, "err", err)
	}
	return text
}

func (h handlers) judgeName(lang string, state contest.State, id string) string {
	if id == contest.Organizer {
		return h.tr(lang, "judge.organizer")
	}
	if judge, ok := state.Judges[id]; ok {
		return judge.Name
	}
	return id
}

func laptopClock(t time.Time) string { return t.Local().Format(time.TimeOnly) }

func teamNames(state contest.State) map[int]string {
	names := map[int]string{}
	for _, team := range state.Teams {
		names[team.Number] = team.Name
	}
	return names
}
