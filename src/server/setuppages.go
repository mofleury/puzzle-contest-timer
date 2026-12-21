package server

import (
	"bytes"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The setup pages (localhost only): a sub-tab per thing, each edit saved whole through the store, the last one
// undoable. Forms come back to the page they were sent from, named by their "back" field.

const (
	tabContest      = "contest"
	tabTeams        = "teams"
	tabParticipants = "participants"
	tabImport       = "import"
	tabBadges       = "badges"
)

var setupTabs = []struct{ key, url string }{
	{tabContest, "/setup"},
	{tabTeams, "/setup/teams"},
	{tabParticipants, "/setup/participants"},
	{tabImport, "/setup/import"},
	{tabBadges, "/setup/badges"},
}

func (h handlers) addSetupPages(mux *http.ServeMux) {
	mux.HandleFunc("GET /setup", h.setupTab(tabContest))
	mux.HandleFunc("GET /setup/teams", h.setupTab(tabTeams))
	mux.HandleFunc("GET /setup/participants", h.setupTab(tabParticipants))
	mux.HandleFunc("GET /setup/import", h.setupTab(tabImport))
	mux.HandleFunc("GET /setup/badges", h.setupTab(tabBadges))
	mux.HandleFunc("POST /setup/contest", h.saveContest)
	mux.HandleFunc("POST /setup/rounds", h.addRound)
	mux.HandleFunc("POST /setup/rounds/{id}", h.saveRound)
	mux.HandleFunc("POST /setup/rounds/{id}/delete", h.deleteRound)
	mux.HandleFunc("POST /setup/participants", h.addParticipant)
	mux.HandleFunc("POST /setup/participants/{id}", h.renameParticipant)
	mux.HandleFunc("POST /setup/participants/{id}/delete", h.deleteParticipant)
	mux.HandleFunc("POST /setup/teams", h.saveTeam)
	mux.HandleFunc("POST /setup/teams/{number}/delete", h.deleteTeam)
	mux.HandleFunc("GET /setup/export.csv", h.exportTeams)
	mux.HandleFunc("POST /setup/import", h.previewImport)
	mux.HandleFunc("POST /setup/import/confirm", h.confirmImport)
	mux.HandleFunc("POST /setup/undo", h.undoSetup)
}

// setupNotice words a save in the toast that offers its Undo: a translation key under "setup.saved." and its
// placeholders.
type setupNotice struct {
	key  string
	args []any
}

func notice(key string, args ...any) setupNotice { return setupNotice{key: key, args: args} }

// setupUndo is the last save: the setup before it, and after it to tell whether anything changed since.
type setupUndo struct {
	mu        sync.Mutex
	id        int
	valid     bool
	contestID string
	before    contest.Setup
	after     contest.Setup
	notice    setupNotice
}

func (u *setupUndo) remember(contestID string, before, after contest.Setup, n setupNotice) int {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.id++
	u.valid, u.contestID, u.before, u.after, u.notice = true, contestID, before, after, n
	return u.id
}

func (u *setupUndo) noticeFor(id int, contestID string) (setupNotice, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.notice, u.valid && id == u.id && contestID == u.contestID
}

func (u *setupUndo) apply(id int, store *contest.Store) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.valid || id != u.id {
		return refuse("undo_stale")
	}
	_, err := store.ChangeSetup(func(current contest.Setup) (contest.Setup, error) {
		if current.ContestID != u.contestID || !sameSetup(current, u.after) {
			return current, refuse("undo_stale")
		}
		return u.before.Clone(), nil
	})
	if err == nil {
		u.valid = false
	}
	return err
}

// sameSetup ignores the contest ID, which the store adds to the first setup saved.
func sameSetup(a, b contest.Setup) bool {
	a.ContestID, b.ContestID = "", ""
	docA, errA := contest.EncodeSetup(a)
	docB, errB := contest.EncodeSetup(b)
	return errA == nil && errB == nil && bytes.Equal(docA, docB)
}

// saveSetup saves what change makes of the setup and keeps the setup before it for Undo, giving the Undo's ID.
func (h handlers) saveSetup(store *contest.Store, change func(contest.Setup) (contest.Setup, setupNotice, error)) (int, error) {
	var before, after contest.Setup
	var n setupNotice
	_, err := store.ChangeSetup(func(current contest.Setup) (contest.Setup, error) {
		before = current.Clone()
		next, saved, err := change(current)
		after, n = next.Clone(), saved
		return next, err
	})
	if err != nil {
		return 0, err
	}
	return h.undo.remember(store.State().ContestID, before, after, n), nil
}

// setupBack is where a setup form comes back to: the page it was sent from, else the first tab.
func setupBack(text string) *url.URL {
	back, err := url.Parse(text)
	if err != nil || back.Host != "" || back.Scheme != "" || (back.Path != "/setup" && !strings.HasPrefix(back.Path, "/setup/")) {
		return &url.URL{Path: "/setup"}
	}
	query := back.Query()
	for name := range query {
		if name == "error" || name == "undo" || name == "undone" || strings.HasPrefix(name, errorArgPrefix) {
			query.Del(name)
		}
	}
	back.RawQuery = query.Encode()
	return back
}

// backTo is the form's page if it is the tab at path, else that tab.
func backTo(r *http.Request, path string) *url.URL {
	back := setupBack(r.FormValue("back"))
	if back.Path != path {
		return &url.URL{Path: path}
	}
	return back
}

// errorArgPrefix marks a refusal's placeholders in a setup page's query, apart from the page's own settings
// (number, round).
const errorArgPrefix = "e_"

// answerSetup redirects a setup form to back, with the refusal or the Undo of what was saved.
func (h handlers) answerSetup(w http.ResponseWriter, r *http.Request, back *url.URL, undoID int, err error) {
	query := back.Query()
	if err != nil {
		refusal, ok := err.(formError)
		if !ok {
			h.Log.Error("cannot save the setup", "path", r.URL.Path, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		query.Set("error", refusal.Code)
		for name, value := range refusal.Args {
			query.Set(errorArgPrefix+name, value)
		}
	} else if undoID > 0 && strings.HasPrefix(back.Path, "/setup") {
		query.Set("undo", strconv.Itoa(undoID))
	}
	target := *back
	target.RawQuery = query.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

type setupView struct {
	Header       headerView
	Tab          string
	Tabs         []setupTab
	Back         string
	Error        string
	Toast        *setupToast
	HasContest   bool
	Contest      contestFields
	Rounds       []setupRound
	Teams        teamsTab
	Participants participantsTab
	Badges       []badgeCard
	Import       *importPreview
}

// badgeCard is what a badge shows: the number large, the team's name (else its members' names), its round.
type badgeCard struct {
	Number      int
	Name, Round string
}

func badgeOf(team contest.TeamSetup, names, rounds map[string]string) badgeCard {
	name := strings.TrimSpace(team.Name)
	if name == "" {
		name = memberNames(team, names)
	}
	return badgeCard{Number: team.Number, Name: name, Round: rounds[team.RoundID]}
}

type setupTab struct {
	Key, URL, Label string
	Current         bool
}

type setupToast struct {
	Text   string
	UndoID int
	Back   string
}

type contestFields struct {
	Name, Date, DateLong string
}

type setupRound struct {
	ID               string
	Name             string
	PieceTotal       int
	TimeLimitMinutes int
	TeamCount        int
	Started          bool
	Next             int
}

type teamsTab struct {
	Rows   []teamRow
	Query  string
	Round  string
	NewURL string
	Panel  *teamPanel
}

type teamRow struct {
	Number    int
	TeamName  string
	Members   string
	RoundID   string
	RoundName string
	URL       string
	Selected  bool
}

type teamPanel struct {
	New          bool
	Orig         int
	Number       string
	RoundID      string
	Name         string
	Members      []memberChoice
	Locked       bool
	Dirty        bool
	Error        string
	Rounds       []setupRound
	Participants []memberChoice
	DiscardURL   string
	Badge        *badgeCard // the saved team, for "Print this badge"; nil for a new team
}

// memberChoice is a participant as the team panel offers it: Teams lists the teams they are already in.
type memberChoice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Teams string `json:"teams"`
}

type participantsTab struct {
	Rows  []participantRow
	Query string
	Names []string
	Panel *participantPanel
}

type participantRow struct {
	ID, Name, Teams, URL string
	Selected             bool
}

type participantPanel struct {
	ID    string
	Name  string
	Teams []participantTeam
}

type participantTeam struct {
	Number      int
	Round, Name string
}

// teamDraft is a team panel as sent: a field the page left out (disabled, as locked) keeps the saved value.
type teamDraft struct {
	Orig                int
	Number, RoundID     string
	NumberSet, RoundSet bool
	Name                string
	MemberIDs           []string
}

func (h handlers) setupTab(tab string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.renderSetup(w, r, h.Contests.Current(), tab, nil, nil, http.StatusOK)
	}
}

func (h handlers) renderSetup(w http.ResponseWriter, r *http.Request, store *contest.Store, tab string, draft *teamDraft, refused error, status int) {
	h.renderSetupWith(w, r, store, tab, draft, refused, status, nil)
}

func (h handlers) renderSetupWith(w http.ResponseWriter, r *http.Request, store *contest.Store, tab string, draft *teamDraft, refused error, status int, preview *importPreview) {
	lang := pickLang(w, r, "en")
	setup := store.Setup()
	state := store.State()
	query := r.URL.Query()
	back := setupBack(r.URL.RequestURI())
	if r.Method == http.MethodPost {
		back = backTo(r, "/setup/"+tab)
		query = back.Query()
	}
	view := setupView{
		Header:     h.header(lang, r, store, viewSetup),
		Tab:        tab,
		Back:       back.String(),
		HasContest: setup.Contest.Name != "",
		Contest:    contestFields{Name: setup.Contest.Name, Date: dayFirst(setup.Contest.Date), DateLong: h.longDate(lang, setup.Contest.Date)},
	}
	for _, t := range setupTabs {
		var label string
		switch t.key {
		case tabTeams:
			label = h.tr(lang, "setup.tab.teams", "count", len(setup.Teams))
		case tabParticipants:
			label = h.tr(lang, "setup.tab.participants", "count", len(setup.Participants))
		default:
			label = h.tr(lang, "setup.tab."+t.key)
		}
		view.Tabs = append(view.Tabs, setupTab{Key: t.key, URL: t.url, Label: label, Current: t.key == tab})
	}
	started := map[string]bool{}
	for _, round := range state.Rounds {
		started[round.ID] = round.Started()
	}
	for _, round := range setup.Rounds {
		view.Rounds = append(view.Rounds, setupRound{
			ID:               round.ID,
			Name:             round.Name,
			PieceTotal:       round.PieceTotal,
			TimeLimitMinutes: round.TimeLimitSeconds / 60,
			TeamCount:        len(teamsOfRound(setup, round.ID)),
			Started:          started[round.ID],
			Next:             setup.NextNumber(round.ID),
		})
	}
	if refused != nil {
		view.Error = h.refusalText(lang, refused)
	} else {
		view.Error = h.errorText(lang, query, errorArgPrefix)
	}
	if id, err := strconv.Atoi(query.Get("undo")); err == nil {
		if n, ok := h.undo.noticeFor(id, store.State().ContestID); ok {
			view.Toast = &setupToast{Text: h.tr(lang, "setup.saved."+n.key, n.args...), UndoID: id, Back: view.Back}
		}
	} else if query.Get("undone") != "" {
		view.Toast = &setupToast{Text: h.tr(lang, "setup.undone")}
	}
	switch tab {
	case tabTeams:
		view.Teams = newTeamsTab(setup, view.Rounds, query, draft)
		if draft != nil && view.Teams.Panel != nil {
			view.Teams.Panel.Error = view.Error
			view.Error = ""
		}
	case tabParticipants:
		view.Participants = newParticipantsTab(setup, query)
	case tabBadges:
		names, rounds := participantNamesByID(setup), roundNames(setup)
		for _, team := range sortedTeams(setup) {
			view.Badges = append(view.Badges, badgeOf(team, names, rounds))
		}
	case tabImport:
		if preview != nil {
			preview.Problems = h.importProblems(lang, preview.Refused)
			view.Import = preview
		}
	}
	h.renderStatus(w, status, lang, "setup", view)
}

func teamsOfRound(setup contest.Setup, roundID string) []contest.TeamSetup {
	var teams []contest.TeamSetup
	for _, team := range setup.Teams {
		if team.RoundID == roundID {
			teams = append(teams, team)
		}
	}
	return teams
}

func withParams(base *url.URL, pairs ...string) string {
	target := *base
	query := target.Query()
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			query.Del(pairs[i])
		} else {
			query.Set(pairs[i], pairs[i+1])
		}
	}
	target.RawQuery = query.Encode()
	return target.String()
}

func participantNamesByID(setup contest.Setup) map[string]string {
	names := map[string]string{}
	for _, p := range setup.Participants {
		names[p.ID] = p.Name
	}
	return names
}

func roundNames(setup contest.Setup) map[string]string {
	names := map[string]string{}
	for _, round := range setup.Rounds {
		names[round.ID] = round.Name
	}
	return names
}

func sortedTeams(setup contest.Setup) []contest.TeamSetup {
	teams := slices.Clone(setup.Teams)
	slices.SortFunc(teams, func(a, b contest.TeamSetup) int { return a.Number - b.Number })
	return teams
}

func memberNames(team contest.TeamSetup, names map[string]string) string {
	var members []string
	for _, id := range team.MemberIDs {
		members = append(members, names[id])
	}
	return strings.Join(members, ", ")
}

func newTeamsTab(setup contest.Setup, rounds []setupRound, query url.Values, draft *teamDraft) teamsTab {
	names := participantNamesByID(setup)
	roundName := roundNames(setup)
	tab := teamsTab{Query: query.Get("q"), Round: query.Get("round")}
	selected := query.Get("team")
	refused := draft != nil
	listURL := setupBack(withParams(&url.URL{Path: "/setup/teams"}, "q", tab.Query, "round", tab.Round))
	tab.NewURL = withParams(listURL, "team", "new")
	for _, team := range sortedTeams(setup) {
		tab.Rows = append(tab.Rows, teamRow{
			Number:    team.Number,
			TeamName:  team.Name,
			Members:   memberNames(team, names),
			RoundID:   team.RoundID,
			RoundName: roundName[team.RoundID],
			URL:       withParams(listURL, "team", strconv.Itoa(team.Number)),
			Selected:  selected == strconv.Itoa(team.Number),
		})
	}
	if len(rounds) == 0 {
		return tab
	}
	if draft == nil {
		switch {
		case selected == "new":
			roundID := query.Get("round")
			if setup.RoundPosition(roundID) == 0 {
				roundID = setup.Rounds[0].ID
			}
			number := query.Get("number")
			if n, err := strconv.Atoi(number); err != nil || n <= 0 {
				number = strconv.Itoa(setup.NextNumber(roundID))
			}
			draft = &teamDraft{Number: number, RoundID: roundID}
		case selected != "":
			i := slices.IndexFunc(setup.Teams, func(t contest.TeamSetup) bool { return strconv.Itoa(t.Number) == selected })
			if i < 0 {
				return tab
			}
			team := setup.Teams[i]
			draft = &teamDraft{Orig: team.Number, Number: selected, RoundID: team.RoundID, Name: team.Name, MemberIDs: team.MemberIDs}
		default:
			return tab
		}
	} else {
		draft = completeDraft(setup, *draft)
		tab.Rows = markSelected(tab.Rows, draft.Orig)
	}
	panel := &teamPanel{
		New:     draft.Orig == 0,
		Orig:    draft.Orig,
		Number:  draft.Number,
		RoundID: draft.RoundID,
		Name:    draft.Name,
		Rounds:  rounds,
		Dirty:   refused,
	}
	if panel.New {
		panel.DiscardURL = listURL.String()
	} else {
		panel.DiscardURL = withParams(listURL, "team", strconv.Itoa(draft.Orig))
		for _, team := range setup.Teams {
			if team.Number == draft.Orig {
				card := badgeOf(team, names, roundName)
				panel.Badge = &card
			}
		}
		for _, round := range rounds {
			if round.ID == draft.RoundID && round.Started {
				panel.Locked = true
			}
		}
	}
	for _, id := range draft.MemberIDs {
		if name, known := names[id]; known {
			panel.Members = append(panel.Members, memberChoice{ID: id, Name: name})
		}
	}
	teamsOf := map[string][]string{}
	for _, team := range sortedTeams(setup) {
		for _, id := range team.MemberIDs {
			teamsOf[id] = append(teamsOf[id], strconv.Itoa(team.Number)+" · "+roundName[team.RoundID])
		}
	}
	for _, p := range setup.Participants {
		panel.Participants = append(panel.Participants, memberChoice{ID: p.ID, Name: p.Name, Teams: strings.Join(teamsOf[p.ID], ", ")})
	}
	tab.Panel = panel
	return tab
}

// completeDraft fills what a refused draft left out with the saved team's values, so the panel shows them.
func completeDraft(setup contest.Setup, d teamDraft) *teamDraft {
	i := slices.IndexFunc(setup.Teams, func(t contest.TeamSetup) bool { return t.Number == d.Orig })
	if d.Orig != 0 && i >= 0 {
		if !d.NumberSet {
			d.Number = strconv.Itoa(d.Orig)
		}
		if !d.RoundSet {
			d.RoundID = setup.Teams[i].RoundID
		}
	}
	return &d
}

func markSelected(rows []teamRow, number int) []teamRow {
	for i := range rows {
		rows[i].Selected = rows[i].Number == number
	}
	return rows
}

func newParticipantsTab(setup contest.Setup, query url.Values) participantsTab {
	roundName := roundNames(setup)
	tab := participantsTab{Query: query.Get("q")}
	listURL := setupBack(withParams(&url.URL{Path: "/setup/participants"}, "q", tab.Query))
	selected := query.Get("p")
	participants := slices.Clone(setup.Participants)
	slices.SortFunc(participants, func(a, b contest.Participant) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	for _, p := range participants {
		row := participantRow{ID: p.ID, Name: p.Name, URL: withParams(listURL, "p", p.ID), Selected: p.ID == selected}
		var numbers []string
		var teams []participantTeam
		for _, team := range sortedTeams(setup) {
			if slices.Contains(team.MemberIDs, p.ID) {
				numbers = append(numbers, strconv.Itoa(team.Number))
				teams = append(teams, participantTeam{Number: team.Number, Round: roundName[team.RoundID], Name: memberNamesOrName(team, setup)})
			}
		}
		row.Teams = strings.Join(numbers, ", ")
		tab.Rows = append(tab.Rows, row)
		tab.Names = append(tab.Names, p.Name)
		if row.Selected {
			tab.Panel = &participantPanel{ID: p.ID, Name: p.Name, Teams: teams}
		}
	}
	return tab
}

func memberNamesOrName(team contest.TeamSetup, setup contest.Setup) string {
	if team.Name != "" {
		return team.Name
	}
	return memberNames(team, participantNamesByID(setup))
}

func (h handlers) refusalText(lang string, err error) string {
	refusal, ok := err.(formError)
	if !ok {
		return ""
	}
	var args []any
	for _, name := range errorPlaceholders[refusal.Code] {
		args = append(args, name, refusal.Args[name])
	}
	return h.tr(lang, "error."+refusal.Code, args...)
}

var dayFirstDate = regexp.MustCompile(`^(\d{1,2})[./-](\d{1,2})[./-](\d{4})$`)

// parseDayFirst reads a date typed day first (20.12.2026, also with / or -) as the setup stores it, 2026-12-20.
func parseDayFirst(text string) (string, bool) {
	parts := dayFirstDate.FindStringSubmatch(strings.TrimSpace(text))
	if parts == nil {
		return "", false
	}
	day, _ := strconv.Atoi(parts[1])
	month, _ := strconv.Atoi(parts[2])
	year, _ := strconv.Atoi(parts[3])
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if date.Day() != day || int(date.Month()) != month {
		return "", false
	}
	return date.Format(time.DateOnly), true
}

func dayFirst(stored string) string {
	date, err := time.Parse(time.DateOnly, stored)
	if err != nil {
		return stored
	}
	return date.Format("02.01.2006")
}

// longDate spells a stored date out in the page's language, so a day and month swapped by mistake show.
func (h handlers) longDate(lang, stored string) string {
	date, err := time.Parse(time.DateOnly, stored)
	if err != nil {
		return ""
	}
	return h.tr(lang, "setup.date_long",
		"weekday", h.tr(lang, "setup.weekday."+strconv.Itoa(int(date.Weekday()))),
		"day", date.Day(),
		"month", h.tr(lang, "setup.month."+strconv.Itoa(int(date.Month()))),
		"year", date.Year())
}

func (h handlers) saveContest(w http.ResponseWriter, r *http.Request) {
	id, err := h.doSaveContest(r)
	h.answerSetup(w, r, setupBack(r.FormValue("back")), id, err)
}

func (h handlers) doSaveContest(r *http.Request) (int, error) {
	return h.saveContestOn(h.Contests.Current(), r.FormValue("name"), r.FormValue("date"))
}

func checkContestFields(nameText, dateText string) (name, date string, err error) {
	name = strings.TrimSpace(nameText)
	if name == "" {
		return "", "", refuse("contest_name")
	}
	date, ok := parseDayFirst(dateText)
	if !ok {
		return "", "", refuse("contest_date")
	}
	return name, date, nil
}

func (h handlers) saveContestOn(store *contest.Store, nameText, dateText string) (int, error) {
	name, date, err := checkContestFields(nameText, dateText)
	if err != nil {
		return 0, err
	}
	if store.State().Contest.Name == "" {
		// Logged before the setup is saved, so a contest never exists without them; a retry after a crash keeps them.
		_, err := store.RecordFrom(func(state contest.State) []contest.Payload {
			var missing []contest.Payload
			if state.ScreenKey == "" {
				missing = append(missing, contest.ScreenKeyCreated{Key: newScreenKey()})
			}
			if state.JudgePin == "" {
				missing = append(missing, contest.JudgePinSet{Pin: newJudgePin()})
			}
			return missing
		})
		if err != nil {
			return 0, err
		}
	}
	return h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		key := "contest"
		if setup.Contest.Name == "" {
			key = "contest_created"
		}
		setup.Contest = contest.Contest{Name: name, Date: date}
		return setup, notice(key), nil
	})
}

// formInt reads a whole number field; one that cannot be read is 0, which the setup's rules refuse.
func formInt(r *http.Request, name string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(r.FormValue(name)))
	return n
}

func (h handlers) addRound(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	name := strings.TrimSpace(r.FormValue("name"))
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		if setup.Contest.Name == "" {
			return setup, setupNotice{}, refuse("no_contest")
		}
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{
			ID:               setup.NewRoundID(),
			Name:             name,
			PieceTotal:       formInt(r, "piece_total"),
			TimeLimitSeconds: formInt(r, "time_limit_minutes") * 60,
		})
		return setup, notice("round_added", "round", name), nil
	})
	h.answerSetup(w, r, setupBack(r.FormValue("back")), id, err)
}

func roundIndex(setup contest.Setup, id string) (int, error) {
	i := slices.IndexFunc(setup.Rounds, func(round contest.RoundSetup) bool { return round.ID == id })
	if i < 0 {
		return 0, refuse("round_unknown")
	}
	return i, nil
}

// saveRound keeps the pieces and the time limit when the page left them out, as it does once the round started.
func (h handlers) saveRound(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	r.ParseForm()
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := roundIndex(setup, r.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		round := &setup.Rounds[i]
		round.Name = strings.TrimSpace(r.FormValue("name"))
		if r.Form.Has("piece_total") {
			round.PieceTotal = formInt(r, "piece_total")
		}
		if r.Form.Has("time_limit_minutes") {
			round.TimeLimitSeconds = formInt(r, "time_limit_minutes") * 60
		}
		return setup, notice("round", "round", round.Name), nil
	})
	h.answerSetup(w, r, setupBack(r.FormValue("back")), id, err)
}

func (h handlers) deleteRound(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := roundIndex(setup, r.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		round := setup.Rounds[i]
		setup.Rounds = slices.Delete(setup.Rounds, i, i+1)
		setup.Teams = slices.DeleteFunc(setup.Teams, func(team contest.TeamSetup) bool { return team.RoundID == round.ID })
		return setup, notice("round_deleted", "round", round.Name), nil
	})
	h.answerSetup(w, r, setupBack(r.FormValue("back")), id, err)
}

func (h handlers) addParticipant(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	name := strings.Join(strings.Fields(r.FormValue("name")), " ")
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		if setup.Contest.Name == "" {
			return setup, setupNotice{}, refuse("no_contest")
		}
		setup.Participants = append(setup.Participants, contest.Participant{ID: setup.NewParticipantID(), Name: name})
		return setup, notice("participant_added", "name", name), nil
	})
	h.answerSetup(w, r, backTo(r, "/setup/participants"), id, err)
}

func participantIndex(setup contest.Setup, id string) (int, error) {
	i := slices.IndexFunc(setup.Participants, func(p contest.Participant) bool { return p.ID == id })
	if i < 0 {
		return 0, refuse("participant_unknown")
	}
	return i, nil
}

func (h handlers) renameParticipant(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	name := strings.Join(strings.Fields(r.FormValue("name")), " ")
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := participantIndex(setup, r.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		setup.Participants[i].Name = name
		return setup, notice("participant", "name", name), nil
	})
	h.answerSetup(w, r, backTo(r, "/setup/participants"), id, err)
}

func (h handlers) deleteParticipant(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := participantIndex(setup, r.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		p := setup.Participants[i]
		if slices.ContainsFunc(setup.Teams, func(team contest.TeamSetup) bool { return slices.Contains(team.MemberIDs, p.ID) }) {
			return setup, setupNotice{}, refuse("participant_in_team", "name", p.Name)
		}
		setup.Participants = slices.Delete(setup.Participants, i, i+1)
		return setup, notice("participant_deleted", "name", p.Name), nil
	})
	back := backTo(r, "/setup/participants")
	if err == nil {
		back = setupBack(withParams(back, "p", ""))
	}
	h.answerSetup(w, r, back, id, err)
}

func (h handlers) saveTeam(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	r.ParseForm()
	draft := teamDraft{
		Number:    strings.TrimSpace(r.FormValue("number")),
		NumberSet: r.Form.Has("number"),
		RoundID:   r.FormValue("round_id"),
		RoundSet:  r.Form.Has("round_id"),
		Name:      strings.TrimSpace(r.FormValue("name")),
		MemberIDs: r.Form["member"],
	}
	draft.Orig, _ = strconv.Atoi(r.FormValue("orig"))
	number, id, err := h.doSaveTeam(draft)
	if _, refused := err.(formError); refused {
		h.renderSetup(w, r, store, tabTeams, &draft, err, http.StatusUnprocessableEntity)
		return
	}
	back := setupBack(withParams(backTo(r, "/setup/teams"), "team", strconv.Itoa(number), "number", ""))
	if next := r.FormValue("next"); err == nil && strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		if !strings.HasPrefix(next, "/setup") {
			http.Redirect(w, r, next, http.StatusSeeOther)
			return
		}
		back = setupBack(next)
	}
	h.answerSetup(w, r, back, id, err)
}

func (h handlers) doSaveTeam(d teamDraft) (int, int, error) {
	store := h.Contests.Current()
	var number int
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i := -1
		var team contest.TeamSetup
		if d.Orig != 0 {
			if i = slices.IndexFunc(setup.Teams, func(t contest.TeamSetup) bool { return t.Number == d.Orig }); i < 0 {
				return setup, setupNotice{}, refuse("team_unknown")
			}
			team = setup.Teams[i]
		}
		if d.RoundSet {
			team.RoundID = d.RoundID
		}
		if d.NumberSet {
			n, err := strconv.Atoi(d.Number)
			switch {
			case d.Number == "" && i < 0:
				n = setup.NextNumber(team.RoundID)
			case err != nil || n <= 0:
				return setup, setupNotice{}, refuse("team_number")
			}
			team.Number = n
		}
		team.Name = d.Name
		team.MemberIDs = nil
		for _, member := range d.MemberIDs {
			if _, err := participantIndex(setup, member); err != nil {
				return setup, setupNotice{}, err
			}
			if !slices.Contains(team.MemberIDs, member) {
				team.MemberIDs = append(team.MemberIDs, member)
			}
		}
		number = team.Number
		if i < 0 {
			setup.Teams = append(setup.Teams, team)
			return setup, notice("team_added", "number", team.Number), nil
		}
		setup.Teams[i] = team
		return setup, notice("team", "number", team.Number), nil
	})
	return number, id, err
}

func (h handlers) deleteTeam(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i := slices.IndexFunc(setup.Teams, func(t contest.TeamSetup) bool { return strconv.Itoa(t.Number) == r.PathValue("number") })
		if i < 0 {
			return setup, setupNotice{}, refuse("team_unknown")
		}
		number := setup.Teams[i].Number
		setup.Teams = slices.Delete(setup.Teams, i, i+1)
		return setup, notice("team_deleted", "number", number), nil
	})
	back := backTo(r, "/setup/teams")
	if err == nil {
		back = setupBack(withParams(back, "team", ""))
	}
	h.answerSetup(w, r, back, id, err)
}

func (h handlers) undoSetup(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	id, _ := strconv.Atoi(r.FormValue("id"))
	back := setupBack(r.FormValue("back"))
	err := h.undo.apply(id, store)
	if err == nil {
		http.Redirect(w, r, withParams(back, "undone", "1"), http.StatusSeeOther)
		return
	}
	h.answerSetup(w, r, back, 0, err)
}
