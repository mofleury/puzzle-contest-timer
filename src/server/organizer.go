package server

import (
	"cmp"
	"encoding/json"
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
	mux.HandleFunc("POST /reports/{id}/{action}", h.decideReport)
	mux.HandleFunc("POST /add/finish", h.addFinish)
	mux.HandleFunc("POST /add/count", h.addCount)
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

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

// answerDecision answers a fetch in JSON (422 with the message for a refusal), a plain form post with a redirect to
// back.
func (h handlers) answerDecision(w http.ResponseWriter, r *http.Request, lang, back string, result decided, err error) {
	if !wantsJSON(r) {
		h.redirectTo(w, r, back, err)
		return
	}
	status, body := http.StatusOK, any(result)
	if err != nil {
		refusal, ok := err.(formError)
		if !ok {
			h.Log.Error("cannot record decision", "path", r.URL.Path, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		var args []any
		for name, value := range refusal.Args {
			args = append(args, name, value)
		}
		status, body = http.StatusUnprocessableEntity, refused{Error: h.tr(lang, "error."+refusal.Code, args...), Stale: refusal.Code == contest.RefusedStale}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.Log.Error("cannot write decision answer", "err", err)
	}
}

func (h handlers) decideReport(w http.ResponseWriter, r *http.Request) {
	back := cmp.Or(localPath(r.FormValue("back")), "/")
	lang := pickLang(w, r, "en")
	result, err := h.doDecide(r, lang)
	h.answerDecision(w, r, lang, back, result, err)
}

func (h handlers) doDecide(r *http.Request, lang string) (decided, error) {
	decision := contest.Decision{
		Action:    contest.Action(r.PathValue("action")),
		Version:   r.FormValue("version"),
		Number:    numberOr(r, "number", 0),
		TimeOfDay: r.FormValue("time"),
		Note:      strings.TrimSpace(r.FormValue("note")),
	}
	if at := r.FormValue("at"); at != "" {
		exact, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return decided{}, refuse("report_time")
		}
		decision.Time = exact
	}
	result, err := h.Contests.Current().Decide(r.PathValue("id"), decision)
	if err != nil {
		return decided{}, err
	}
	return decided{
		Done: h.doneText(lang, decision.Action, result, r.FormValue("as") == "earlier"),
		Undo: undoRequest(result.Report.ID, result.Undo),
	}, nil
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

func (h handlers) addFinish(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	result, err := h.doAddFinish(r, lang)
	h.answerDecision(w, r, lang, cmp.Or(localPath(r.FormValue("back")), "/"), result, err)
}

func (h handlers) doAddFinish(r *http.Request, lang string) (decided, error) {
	result, err := h.Contests.Current().AddFinish(numberOr(r, "number", 0), r.FormValue("time"), strings.TrimSpace(r.FormValue("note")))
	if err != nil {
		return decided{}, err
	}
	return decided{Done: h.finishTimeText(lang, "todo.done.finish_added", result), Undo: undoRequest(result.Report.ID, result.Undo)}, nil
}

func (h handlers) addCount(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	result, err := h.doAddCount(r, lang)
	h.answerDecision(w, r, lang, cmp.Or(localPath(r.FormValue("back")), "/"), result, err)
}

func (h handlers) doAddCount(r *http.Request, lang string) (decided, error) {
	result, err := h.Contests.Current().AddCount(numberOr(r, "number", 0), numberOr(r, "pieces", -1), r.FormValue("mode"), strings.TrimSpace(r.FormValue("note")))
	if err != nil {
		return decided{}, err
	}
	return decided{Done: h.tr(lang, "todo.done.count_added"), Undo: undoRequest(result.Report.ID, result.Undo)}, nil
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
