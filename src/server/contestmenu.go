package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
)

// The contest menu under the header's name (localhost only): open, create and delete a contest. A form comes back to
// the page it was sent from, named by its "back" field; a refusal comes back as "contest_error" in that page's query,
// shown in the header's notice, as is a switch ("switched").

const (
	switchedArg     = "switched"
	contestErrorArg = "contest_error"
)

var contestErrorKeys = map[string]string{
	"contest_name":       "contests.error.name",
	"contest_date":       "contests.error.date",
	"contest_open":       "contests.error.open",
	"contest_wrong_name": "contests.error.wrong_name",
}

func (h handlers) addContestMenu(mux *http.ServeMux) {
	mux.HandleFunc("GET /contests/menu", h.contestMenu)
	mux.HandleFunc("POST /contests/create", h.createContest)
	mux.HandleFunc("POST /contests/{folder}/open", h.openContest)
	mux.HandleFunc("POST /contests/{folder}/delete", h.deleteContest)
}

type contestMenuView struct {
	Back     string
	Running  bool
	OpenName string
	Rows     []contestRow
	Texts    map[string]string
}

type contestRow struct {
	Folder     string
	Name       string
	Meta       string
	Open       bool
	Running    bool
	DeleteText string
}

func (h handlers) contestMenu(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	entries, err := h.Contests.List()
	if err != nil {
		h.Log.Error("cannot list the contests", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	texts, err := h.Web.Texts(lang, "contests.dialog.")
	if err != nil {
		h.Log.Error("cannot read the contest texts", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	openFolder := h.Contests.CurrentFolder()
	now := time.Now()
	view := contestMenuView{Back: localBack(r.URL.Query().Get("back")).String(), Texts: texts}
	dates := map[string]string{}
	for _, entry := range entries {
		state := entry.Store.State()
		row := contestRow{
			Folder:  entry.Folder,
			Name:    h.contestName(lang, state),
			Meta:    h.contestMeta(lang, state),
			Open:    entry.Folder == openFolder,
			Running: slices.ContainsFunc(state.Rounds, func(round contest.Round) bool { return roundStage(round, now) == stageRunning }),
		}
		row.DeleteText = h.tr(lang, "contests.delete_text", "name", row.Name)
		dates[entry.Folder] = state.Contest.Date
		if row.Open {
			view.Running, view.OpenName = row.Running, row.Name
		}
		view.Rows = append(view.Rows, row)
	}
	slices.SortStableFunc(view.Rows, func(a, b contestRow) int {
		switch {
		case a.Open != b.Open:
			if a.Open {
				return -1
			}
			return 1
		default:
			return strings.Compare(dates[b.Folder], dates[a.Folder])
		}
	})
	h.renderPart(w, lang, "rounds", "contest_menu", view)
}

func (h handlers) contestName(lang string, state contest.State) string {
	if state.Contest.Name == "" {
		return h.tr(lang, "contests.unnamed")
	}
	return state.Contest.Name
}

func (h handlers) contestMeta(lang string, state contest.State) string {
	var parts []string
	if state.Contest.Date != "" {
		parts = append(parts, dayFirst(state.Contest.Date))
	}
	return strings.Join(append(parts, h.counted(lang, "contests.rounds", len(state.Rounds)), h.counted(lang, "contests.teams", len(state.Teams))), " · ")
}

func (h handlers) counted(lang, key string, count int) string {
	if count == 1 {
		return h.tr(lang, key+"_one")
	}
	return h.tr(lang, key, "count", count)
}

func (h handlers) contestNotice(lang string, r *http.Request, state contest.State) *headerNotice {
	query := r.URL.Query()
	if key, ok := contestErrorKeys[query.Get(contestErrorArg)]; ok {
		return &headerNotice{Text: h.tr(lang, key), Error: true}
	}
	if query.Get(switchedArg) == "1" {
		return &headerNotice{Text: h.tr(lang, "contests.switched", "name", h.contestName(lang, state))}
	}
	return nil
}

var contestBackArgs = []string{switchedArg, contestErrorArg, "undo", "undone", "error"}

// localBack is the page of this app a form came from, else the rounds page.
func localBack(text string) *url.URL {
	back, err := url.Parse(text)
	if err != nil || back.Host != "" || back.Scheme != "" || !strings.HasPrefix(back.Path, "/") || strings.HasPrefix(back.Path, "//") || strings.Contains(back.Path, `\`) {
		return &url.URL{Path: "/"}
	}
	query := back.Query()
	for name := range query {
		if slices.Contains(contestBackArgs, name) || strings.HasPrefix(name, errorArgPrefix) {
			query.Del(name)
		}
	}
	back.RawQuery = query.Encode()
	return back
}

func (h handlers) contestRefused(w http.ResponseWriter, r *http.Request, back *url.URL, code string) {
	query := back.Query()
	query.Set(contestErrorArg, code)
	target := *back
	target.RawQuery = query.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

func (h handlers) contestFailed(w http.ResponseWriter, what string, err error) {
	h.Log.Error(what, "err", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (h handlers) findContest(w http.ResponseWriter, r *http.Request) (contests.Entry, bool) {
	entries, err := h.Contests.List()
	if err != nil {
		h.contestFailed(w, "cannot list the contests", err)
		return contests.Entry{}, false
	}
	i := slices.IndexFunc(entries, func(entry contests.Entry) bool { return entry.Folder == r.PathValue("folder") })
	if i < 0 {
		http.NotFound(w, r)
		return contests.Entry{}, false
	}
	return entries[i], true
}

func (h handlers) openContest(w http.ResponseWriter, r *http.Request) {
	entry, ok := h.findContest(w, r)
	if !ok {
		return
	}
	if entry.Folder == h.Contests.CurrentFolder() {
		http.Redirect(w, r, localBack(r.FormValue("back")).String(), http.StatusSeeOther)
		return
	}
	if err := h.Contests.Switch(entry.Folder); err != nil {
		h.contestFailed(w, "cannot open the contest", err)
		return
	}
	http.Redirect(w, r, "/?"+switchedArg+"=1", http.StatusSeeOther)
}

func (h handlers) createContest(w http.ResponseWriter, r *http.Request) {
	nameText, dateText := r.FormValue("name"), r.FormValue("date")
	if _, _, err := checkContestFields(nameText, dateText); err != nil {
		h.contestRefused(w, r, localBack(r.FormValue("back")), err.(formError).Code)
		return
	}
	folder, err := h.Contests.Create(strings.TrimSpace(nameText))
	if err != nil {
		h.contestFailed(w, "cannot create the contest", err)
		return
	}
	if err := h.Contests.Switch(folder); err != nil {
		h.contestFailed(w, "cannot open the new contest", err)
		return
	}
	if _, err := h.saveContestOn(h.Contests.Current(), nameText, dateText); err != nil {
		h.contestFailed(w, "cannot save the new contest", err)
		return
	}
	http.Redirect(w, r, "/setup?"+switchedArg+"=1", http.StatusSeeOther)
}

func (h handlers) deleteContest(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	entry, ok := h.findContest(w, r)
	if !ok {
		return
	}
	back := localBack(r.FormValue("back"))
	if entry.Folder == h.Contests.CurrentFolder() {
		h.contestRefused(w, r, back, "contest_open")
		return
	}
	if strings.TrimSpace(r.FormValue("name")) != h.contestName(lang, entry.Store.State()) {
		h.contestRefused(w, r, back, "contest_wrong_name")
		return
	}
	if err := h.Contests.Delete(entry.Folder); err != nil {
		h.contestFailed(w, "cannot delete the contest", err)
		return
	}
	http.Redirect(w, r, back.String(), http.StatusSeeOther)
}
