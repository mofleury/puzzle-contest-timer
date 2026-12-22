package server

import (
	"bytes"
	"net/http"
	"net/url"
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
	mux.HandleFunc("POST /setup/contest", h.form("/setup", h.saveContest))
	mux.HandleFunc("POST /setup/rounds", h.form("/setup", h.addRound))
	mux.HandleFunc("POST /setup/rounds/{id}", h.form("/setup", h.saveRound))
	mux.HandleFunc("POST /setup/rounds/{id}/delete", h.form("/setup", h.deleteRound))
	mux.HandleFunc("POST /setup/participants", h.form("/setup/participants", h.addParticipant))
	mux.HandleFunc("POST /setup/participants/{id}", h.form("/setup/participants", h.renameParticipant))
	mux.HandleFunc("POST /setup/participants/{id}/delete", h.form("/setup/participants", h.deleteParticipant))
	mux.HandleFunc("POST /setup/teams", h.saveTeam)
	mux.HandleFunc("POST /setup/teams/{number}/delete", h.form("/setup/teams", h.deleteTeam))
	mux.HandleFunc("GET /setup/export.csv", h.exportTeams)
	mux.HandleFunc("POST /setup/import", h.previewImport)
	mux.HandleFunc("POST /setup/import/confirm", h.form("/setup/import", h.confirmImport))
	mux.HandleFunc("GET /setup/export-rounds.csv", h.exportRounds)
	mux.HandleFunc("POST /setup/import-rounds", h.previewRoundsImport)
	mux.HandleFunc("POST /setup/import-rounds/confirm", h.form("/setup/import", h.confirmRoundsImport))
	mux.HandleFunc("POST /setup/undo", h.form("/setup", h.undoSetup))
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

type setupView struct {
	Header       headerView
	Tab          string
	Tabs         []setupTab
	Back         string
	Error        string
	Toast        *setupToast
	Contest      contestFields
	Rounds       []setupRound
	WarnMinutes  int
	Teams        teamsTab
	Participants participantsTab
	Badges       []badgeCard
	BadgePapers  []badgePaper
	Import       *importPreview
}

// badgeCard is what a badge shows. Participants is empty when the name already says who plays.
type badgeCard struct {
	Number       int
	Name, Round  string
	Participants []string
}

const mostParticipantsListedOneByOne = 4

func (b badgeCard) ListsOneByOne() bool { return len(b.Participants) <= mostParticipantsListedOneByOne }

func (b badgeCard) JoinedParticipants() string { return strings.Join(b.Participants, ", ") }

func badgeOf(team contest.TeamSetup, names, rounds map[string]string) badgeCard {
	card := badgeCard{Number: team.Number, Name: strings.TrimSpace(team.Name), Round: rounds[team.RoundID]}
	members := memberNames(team, names)
	if card.Name == "" || contest.SameName(card.Name, members) {
		card.Name = members
		return card
	}
	for _, id := range team.MemberIDs {
		card.Participants = append(card.Participants, names[id])
	}
	return card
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
	Name string
}

type setupRound struct {
	ID               string
	Name             string
	PieceTotal       int
	TimeLimitMinutes int
	LongLimit        bool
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

func (d teamDraft) edit() contest.TeamEdit {
	edit := contest.TeamEdit{Saved: d.Orig, Name: d.Name, MemberIDs: d.MemberIDs}
	if d.NumberSet {
		edit.Number = &d.Number
	}
	if d.RoundSet {
		edit.RoundID = &d.RoundID
	}
	return edit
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
	back := returnPage(r.URL.RequestURI(), "/setup")
	if r.Method == http.MethodPost {
		back = returnPage(r.FormValue("back"), "/setup/"+tab)
		query = back.Query()
	}
	view := setupView{
		Header:  h.header(lang, r, store, viewSetup),
		Tab:     tab,
		Back:    back.String(),
		Contest: contestFields{Name: setup.Contest.Name},

		BadgePapers: h.badgePapers(lang),
		WarnMinutes: int(contest.LongestSureTimeLimit / time.Minute),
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
			LongLimit:        time.Duration(round.TimeLimitSeconds)*time.Second > contest.LongestSureTimeLimit,
			TeamCount:        len(teamsOfRound(setup, round.ID)),
			Started:          started[round.ID],
			Next:             setup.NextNumber(round.ID),
		})
	}
	if refusal, ok := refused.(formError); ok {
		view.Error = h.refusalWords(lang, refusal)
	} else {
		view.Error = h.refusalIn(lang, query)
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
			preview.ContestID = state.ContestID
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

func withParams(page *url.URL, pairs ...string) string { return pageWith(page, pairs...).String() }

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
	listURL := pageWith(&url.URL{Path: "/setup/teams"}, "q", tab.Query, "round", tab.Round)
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
	listURL := pageWith(&url.URL{Path: "/setup/participants"}, "q", tab.Query)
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

func (h handlers) saveContest(f organizerForm) (outcome, error) {
	name, err := checkContestName(f.FormValue("name"))
	if err != nil {
		return outcome{}, err
	}
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		setup.Contest = contest.Contest{Name: name}
		return setup, notice("contest"), nil
	})
	return outcome{UndoID: id}, err
}

func checkContestName(nameText string) (string, error) {
	name := strings.TrimSpace(nameText)
	if name == "" {
		return "", refuse("contest_name")
	}
	return name, nil
}

func (h handlers) addRound(f organizerForm) (outcome, error) {
	name := strings.TrimSpace(f.FormValue("name"))
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{
			ID:               setup.NewRoundID(),
			Name:             name,
			PieceTotal:       numberOr(f.Request, "piece_total", 0),
			TimeLimitSeconds: numberOr(f.Request, "time_limit_minutes", 0) * 60,
		})
		return setup, notice("round_added", "round", name), nil
	})
	return outcome{UndoID: id}, err
}

// saveRound keeps the pieces and the time limit when the page left them out, as it does once the round started.
func (h handlers) saveRound(f organizerForm) (outcome, error) {
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := setup.RoundIndex(f.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		round := &setup.Rounds[i]
		round.Name = strings.TrimSpace(f.FormValue("name"))
		if f.Form.Has("piece_total") {
			round.PieceTotal = numberOr(f.Request, "piece_total", 0)
		}
		if f.Form.Has("time_limit_minutes") {
			round.TimeLimitSeconds = numberOr(f.Request, "time_limit_minutes", 0) * 60
		}
		return setup, notice("round", "round", round.Name), nil
	})
	return outcome{UndoID: id}, err
}

func (h handlers) deleteRound(f organizerForm) (outcome, error) {
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		next, round, err := setup.DeleteRound(f.PathValue("id"))
		return next, notice("round_deleted", "round", round.Name), err
	})
	return outcome{UndoID: id}, err
}

func (h handlers) addParticipant(f organizerForm) (outcome, error) {
	name := contest.CleanName(f.FormValue("name"))
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		setup.Participants = append(setup.Participants, contest.Participant{ID: setup.NewParticipantID(), Name: name})
		return setup, notice("participant_added", "name", name), nil
	})
	return outcome{UndoID: id}, err
}

func (h handlers) renameParticipant(f organizerForm) (outcome, error) {
	name := contest.CleanName(f.FormValue("name"))
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i, err := setup.ParticipantIndex(f.PathValue("id"))
		if err != nil {
			return setup, setupNotice{}, err
		}
		setup.Participants[i].Name = name
		return setup, notice("participant", "name", name), nil
	})
	return outcome{UndoID: id}, err
}

func (h handlers) deleteParticipant(f organizerForm) (outcome, error) {
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		next, participant, err := setup.DeleteParticipant(f.PathValue("id"))
		return next, notice("participant_deleted", "name", participant.Name), err
	})
	return outcome{GoTo: pageWith(f.page(), "p", ""), UndoID: id}, err
}

func (h handlers) saveTeam(w http.ResponseWriter, r *http.Request) {
	f, ok := h.takeForm(w, r, "/setup/teams")
	if !ok {
		return
	}
	draft := teamDraft{
		Number:    strings.TrimSpace(r.FormValue("number")),
		NumberSet: r.Form.Has("number"),
		RoundID:   r.FormValue("round_id"),
		RoundSet:  r.Form.Has("round_id"),
		Name:      strings.TrimSpace(r.FormValue("name")),
		MemberIDs: r.Form["member"],
	}
	draft.Orig, _ = strconv.Atoi(r.FormValue("orig"))
	var number int
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		next, saved, err := setup.SaveTeam(draft.edit())
		number = saved
		if draft.Orig == 0 {
			return next, notice("team_added", "number", saved), err
		}
		return next, notice("team", "number", saved), err
	})
	if _, refused := err.(formError); refused {
		h.renderSetup(w, r, f.Store, tabTeams, &draft, err, http.StatusUnprocessableEntity)
		return
	}
	page := pageWith(f.page(), "team", strconv.Itoa(number), "number", "")
	if next, ok := appPage(r.FormValue("next")); ok {
		page = next
	}
	h.answerForm(w, f, outcome{GoTo: page, UndoID: id}, err)
}

func (h handlers) deleteTeam(f organizerForm) (outcome, error) {
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		i := slices.IndexFunc(setup.Teams, func(t contest.TeamSetup) bool { return strconv.Itoa(t.Number) == f.PathValue("number") })
		if i < 0 {
			return setup, setupNotice{}, refuse("team_unknown")
		}
		number := setup.Teams[i].Number
		setup.Teams = slices.Delete(setup.Teams, i, i+1)
		return setup, notice("team_deleted", "number", number), nil
	})
	return outcome{GoTo: pageWith(f.page(), "team", ""), UndoID: id}, err
}

func (h handlers) undoSetup(f organizerForm) (outcome, error) {
	id, _ := strconv.Atoi(f.FormValue("id"))
	return outcome{GoTo: pageWith(f.page(), "undone", "1")}, h.undo.apply(id, f.Store)
}
