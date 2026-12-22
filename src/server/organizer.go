package server

import (
	"cmp"
	"crypto/rand"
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
	mux.HandleFunc("POST /items/{id}/{action}", h.decideItem)
	mux.HandleFunc("POST /add/finish", h.addFinish)
	mux.HandleFunc("POST /add/count", h.addCount)
	mux.HandleFunc("GET /export/{file}", h.exportRound)
	h.addHistory(mux)
	h.addHeader(mux)
}

// decided is the answer to a decision fetched by the rounds view: what was decided, and the request that undoes it.
type decided struct {
	Done string      `json:"done"`
	Undo *undoAction `json:"undo,omitempty"`
}

// refused is the answer to a decision not recorded. Stale is set when the item was corrected since the page showed it.
type refused struct {
	Error string `json:"error"`
	Stale bool   `json:"stale,omitempty"`
}

const itemStale = "item_stale"

type undoAction struct {
	URL    string            `json:"url"`
	Fields map[string]string `json:"fields"`
}

func undoBy(url string, fields ...string) *undoAction {
	undo := &undoAction{URL: url, Fields: map[string]string{}}
	for i := 0; i+1 < len(fields); i += 2 {
		undo.Fields[fields[i]] = fields[i+1]
	}
	return undo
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
		status, body = http.StatusUnprocessableEntity, refused{Error: h.tr(lang, "error."+refusal.Code, args...), Stale: refusal.Code == itemStale}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.Log.Error("cannot write decision answer", "err", err)
	}
}

func (h handlers) decideItem(w http.ResponseWriter, r *http.Request) {
	back := cmp.Or(localPath(r.FormValue("back")), "/")
	lang := pickLang(w, r, "en")
	result, err := h.doDecide(r, lang)
	h.answerDecision(w, r, lang, back, result, err)
}

func (h handlers) doDecide(r *http.Request, lang string) (decided, error) {
	store := h.Contests.Current()
	state := store.State()
	id := r.PathValue("id")
	finish, isFinish := state.Finishes[id]
	_, isCount := state.Counts[id]
	if !isFinish && !isCount {
		return decided{}, refuse("item_unknown")
	}
	itemPath := "/items/" + url.PathEscape(id) + "/"
	note := strings.TrimSpace(r.FormValue("note"))
	version := r.FormValue("version")
	var payload contest.Payload
	var result decided
	switch r.PathValue("action") {
	case "discard":
		if isFinish {
			payload = contest.FinishDiscarded{FinishID: id, Note: note}
			result.Done = h.tr(lang, "todo.done.discarded_finish")
			if r.FormValue("as") == "earlier" {
				result.Done = h.tr(lang, "todo.done.discarded_earlier")
			}
		} else {
			payload = contest.CountDiscarded{CountID: id, Note: note}
			result.Done = h.tr(lang, "todo.done.discarded_count")
		}
		result.Undo = undoBy(itemPath + "restore")
	case "restore":
		if isFinish {
			payload = contest.FinishRestored{FinishID: id, Note: note}
		} else {
			payload = contest.CountRestored{CountID: id, Note: note}
		}
	case "accept":
		payload = contest.ItemAccepted{ItemID: id, Version: version, Note: note}
		result.Done = h.tr(lang, "todo.done.accepted_count")
		if isFinish {
			result.Done = h.tr(lang, "todo.done.accepted_finish")
		}
		result.Undo = undoBy(itemPath+"unaccept", "version", version)
	case "unaccept":
		payload = contest.ItemAcceptanceWithdrawn{ItemID: id, Version: version, Note: note}
	case "correct-number":
		number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
		switch {
		case !isFinish:
			return decided{}, refuse("item_not_finish")
		case err != nil || number <= 0:
			return decided{}, refuse("item_number")
		}
		previous := finish.Number
		if d := state.Decisions[id]; d.Number.Made {
			previous = d.Number.Value
		}
		corrected := rand.Text()
		payload = contest.FinishNumberCorrected{ID: corrected, FinishID: id, Corrects: version, Number: number, Note: note}
		result.Done = h.tr(lang, "todo.done.number", "number", number)
		result.Undo = undoBy(itemPath+"correct-number", "number", strconv.Itoa(previous), "version", corrected)
	case "correct-time":
		if !isFinish {
			return decided{}, refuse("item_not_finish")
		}
		if d := state.Decisions[id]; d.Time.Made {
			finish.CorrectedTime = d.Time.Value
		}
		at, ok := exactOrTimeOfDay(finish.Time(), r.FormValue("at"), r.FormValue("time"))
		if !ok {
			return decided{}, refuse("item_time")
		}
		corrected := rand.Text()
		payload = contest.FinishTimeCorrected{ID: corrected, FinishID: id, Corrects: version, Time: at, Note: note}
		result.Done = h.tr(lang, "todo.done.time", "time", laptopClock(at))
		result.Undo = undoBy(itemPath+"correct-time", "at", finish.Time().Format(time.RFC3339Nano), "version", corrected)
	default:
		return decided{}, refuse("item_unknown")
	}
	stale := false
	_, err := store.RecordFrom(func(state contest.State) []contest.Payload {
		if aboutVersion(payload) && state.Version(id) != version {
			stale = true
			return nil
		}
		return []contest.Payload{payload}
	})
	if stale {
		return decided{}, refuse(itemStale)
	}
	return result, err
}

// aboutVersion tells the decisions about one version of an item from those about the whole item.
func aboutVersion(p contest.Payload) bool {
	return contest.DecisionKind(p) != contest.DecisionDiscard
}

// exactOrTimeOfDay reads at, the exact time an Undo sends back, else the time of day typed on the date of day.
func exactOrTimeOfDay(day time.Time, at, text string) (time.Time, bool) {
	if at != "" {
		exact, err := time.Parse(time.RFC3339Nano, at)
		return exact, err == nil
	}
	return timeOfDayOn(day, text)
}

func (h handlers) addFinish(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	result, err := h.doAddFinish(r, lang)
	h.answerDecision(w, r, lang, cmp.Or(localPath(r.FormValue("back")), "/"), result, err)
}

func (h handlers) doAddFinish(r *http.Request, lang string) (decided, error) {
	store := h.Contests.Current()
	number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
	if err != nil || number <= 0 {
		return decided{}, refuse("add_number")
	}
	at, ok := timeOfDayOn(time.Now(), r.FormValue("time"))
	if !ok {
		return decided{}, refuse("add_time")
	}
	id := rand.Text()
	_, err = store.Record(contest.FinishAdded{
		FinishID: id, Number: number, Time: at, Note: strings.TrimSpace(r.FormValue("note")),
	})
	return decided{Done: h.tr(lang, "todo.done.finish_added"), Undo: undoBy("/items/" + id + "/discard")}, err
}

func (h handlers) addCount(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	result, err := h.doAddCount(r, lang)
	h.answerDecision(w, r, lang, cmp.Or(localPath(r.FormValue("back")), "/"), result, err)
}

func (h handlers) doAddCount(r *http.Request, lang string) (decided, error) {
	store := h.Contests.Current()
	number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
	if err != nil || number <= 0 {
		return decided{}, refuse("add_number")
	}
	pieces, err := strconv.Atoi(strings.TrimSpace(r.FormValue("pieces")))
	if err != nil || pieces < 0 {
		return decided{}, refuse("add_pieces")
	}
	mode := r.FormValue("mode")
	if mode != contest.CountPlaced && mode != contest.CountRemaining {
		return decided{}, refuse("add_mode")
	}
	id := rand.Text()
	_, err = store.Record(contest.CountAdded{
		ID: id, Number: number, Pieces: pieces, Mode: mode, Note: strings.TrimSpace(r.FormValue("note")),
	})
	return decided{Done: h.tr(lang, "todo.done.count_added"), Undo: undoBy("/items/" + id + "/discard")}, err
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
