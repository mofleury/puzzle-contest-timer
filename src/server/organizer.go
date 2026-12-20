package server

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The organizer's live page: flags, ranking, recent activity and judges, each part a fragment the shared refresh
// script fetches again. Forms that must survive a refresh sit outside the fragments or in a <details> that the
// script leaves alone while it is open.

const liveRefreshSeconds = 2

type livePage struct {
	Contest       contest.Contest
	HasContest    bool
	Error         string
	Rounds        []roundView
	OpenFlags     int
	Flags         flagsView
	Ranking       rankingView
	Activity      activityView
	Judges        judgesView
	JudgeLinks    judgeLinks
	Tunnel        tunnelStateView
	AddCountOpen  bool
	AddCountValue string
}

func (h handlers) addOrganizer(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.livePage)
	mux.HandleFunc("GET /live/{part}", h.livePart)
	mux.HandleFunc("POST /items/{id}/{action}", h.decideItem)
	mux.HandleFunc("POST /add/finish", h.addFinish)
	mux.HandleFunc("POST /add/count", h.addCount)
	mux.HandleFunc("GET /export/{file}", h.exportRound)
	h.addHistory(mux)
}

func (h handlers) livePage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Store.State()
	page := livePage{
		Contest:       state.Contest,
		HasContest:    state.Contest.Name != "",
		Error:         h.errorMessage(lang, r),
		OpenFlags:     len(contest.Flags(state)),
		AddCountValue: r.URL.Query().Get("add_count"),
		Tunnel:        h.tunnelState(lang),
	}
	if page.HasContest {
		links, err := h.judgeLinks(r, state.JudgePin)
		if err != nil {
			h.Log.Error("cannot make the judges' links", "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		page.JudgeLinks = links
	}
	page.AddCountOpen = page.AddCountValue != ""
	for _, round := range state.Rounds {
		page.Rounds = append(page.Rounds, newRoundView(round, nil))
	}
	events := h.Store.Events()
	page.Flags = h.newFlagsView(lang, state)
	page.Ranking = newRankingView(state)
	page.Activity = h.newActivityView(lang, state, events)
	page.Judges = h.newJudgesView(state, events)
	h.render(w, lang, "organizer", page)
}

func (h handlers) livePart(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state := h.Store.State()
	switch r.PathValue("part") {
	case "open-flags":
		h.renderPart(w, lang, "organizer", "open_flags", len(contest.Flags(state)))
	case "flags":
		h.renderPart(w, lang, "organizer", "flags", h.newFlagsView(lang, state))
	case "ranking":
		h.renderPart(w, lang, "organizer", "ranking", newRankingView(state))
	case "activity":
		h.renderPart(w, lang, "organizer", "activity", h.newActivityView(lang, state, h.Store.Events()))
	case "judges":
		h.renderPart(w, lang, "organizer", "judges", h.newJudgesView(state, h.Store.Events()))
	default:
		http.NotFound(w, r)
	}
}

func (h handlers) decideItem(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doDecide(r))
}

func (h handlers) doDecide(r *http.Request) error {
	state := h.Store.State()
	id := r.PathValue("id")
	finish, isFinish := state.Finishes[id]
	_, isCount := state.Counts[id]
	if !isFinish && !isCount {
		return refuse("item_unknown")
	}
	note := strings.TrimSpace(r.FormValue("note"))
	var payload contest.Payload
	switch r.PathValue("action") {
	case "discard":
		if isFinish {
			payload = contest.FinishDiscarded{FinishID: id, Note: note}
		} else {
			payload = contest.CountDiscarded{CountID: id, Note: note}
		}
	case "restore":
		if isFinish {
			payload = contest.FinishRestored{FinishID: id, Note: note}
		} else {
			payload = contest.CountRestored{CountID: id, Note: note}
		}
	case "accept":
		payload = contest.ItemAccepted{ItemID: id, Note: note}
	case "correct-number":
		number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
		switch {
		case !isFinish:
			return refuse("item_not_finish")
		case err != nil || number <= 0:
			return refuse("item_number")
		}
		payload = contest.FinishNumberCorrected{FinishID: id, Number: number, Note: note}
	case "correct-time":
		if !isFinish {
			return refuse("item_not_finish")
		}
		if d := state.Decisions[id]; d.Time.Made {
			finish.CorrectedTime = d.Time.Value
		}
		corrected, ok := timeOfDayOn(finish.Time(), r.FormValue("time"))
		if !ok {
			return refuse("item_time")
		}
		payload = contest.FinishTimeCorrected{FinishID: id, Time: corrected, Note: note}
	default:
		return refuse("item_unknown")
	}
	_, err := h.Store.Record(payload)
	return err
}

func (h handlers) addFinish(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doAddFinish(r))
}

func (h handlers) doAddFinish(r *http.Request) error {
	number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
	if err != nil || number <= 0 {
		return refuse("add_number")
	}
	at, ok := timeOfDayOn(time.Now(), r.FormValue("time"))
	if !ok {
		return refuse("add_time")
	}
	_, err = h.Store.Record(contest.FinishAdded{
		FinishID: rand.Text(), Number: number, Time: at, Note: strings.TrimSpace(r.FormValue("note")),
	})
	return err
}

func (h handlers) addCount(w http.ResponseWriter, r *http.Request) {
	h.redirectAfter(w, r, h.doAddCount(r))
}

func (h handlers) doAddCount(r *http.Request) error {
	number, err := strconv.Atoi(strings.TrimSpace(r.FormValue("number")))
	if err != nil || number <= 0 {
		return refuse("add_number")
	}
	pieces, err := strconv.Atoi(strings.TrimSpace(r.FormValue("pieces")))
	if err != nil || pieces < 0 {
		return refuse("add_pieces")
	}
	mode := r.FormValue("mode")
	if mode != contest.CountPlaced && mode != contest.CountRemaining {
		return refuse("add_mode")
	}
	_, err = h.Store.Record(contest.CountAdded{
		ID: rand.Text(), Number: number, Pieces: pieces, Mode: mode, Note: strings.TrimSpace(r.FormValue("note")),
	})
	return err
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
		names[team.Number] = team.Names
	}
	return names
}

func historyItemURL(id string) string { return "/history/item/" + url.PathEscape(id) }

func historyTeamURL(number int) string { return "/history/team/" + strconv.Itoa(number) }
