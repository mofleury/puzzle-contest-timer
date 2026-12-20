package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The organizer's read-only log views: one item's history, one team's history and the full log. Plain page loads, not
// refreshed.

type historyPage struct {
	Mode         string
	OtherLangURL string
	Item         itemHistoryView
	Team         teamHistoryView
	Log          logView
}

type itemHistoryView struct {
	Label   string
	TeamURL string
	Entries []entryView
}

type teamHistoryView struct {
	Number int
	Names  string
	Groups []teamGroup
}

type teamGroup struct {
	Label   string
	ItemURL string
	Entries []entryView
}

type entryView struct {
	Time   string
	Who    string
	Kind   string
	Change string
	Note   string
	Status string
}

type logView struct {
	Filters filtersView
	Rows    []logRow
}

type filtersView struct {
	Number string
	Judge  string
	Round  string
	Kind   string
	Judges []option
	Rounds []option
	Kinds  []option
}

type option struct {
	Value string
	Label string
}

type logRow struct {
	Time    string
	Kind    string
	Round   string
	Number  string
	Judge   string
	Summary string
	ItemURL string
	Raw     string
}

func (h handlers) addHistory(mux *http.ServeMux) {
	mux.HandleFunc("GET /history/item/{id}", h.itemHistoryPage)
	mux.HandleFunc("GET /history/team/{number}", h.teamHistoryPage)
	mux.HandleFunc("GET /log", h.logPage)
}

func otherLangURL(lang string, r *http.Request) string {
	query := r.URL.Query()
	if lang == "fr" {
		query.Set("lang", "en")
	} else {
		query.Set("lang", "fr")
	}
	return "?" + query.Encode()
}

func (h handlers) itemHistoryPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state, events := h.Store.State(), h.Store.Events()
	id := r.PathValue("id")
	entries := contest.ItemHistory(events, id)
	if len(entries) == 0 {
		http.NotFound(w, r)
		return
	}
	page := historyPage{Mode: "item", OtherLangURL: otherLangURL(lang, r)}
	page.Item.Label = h.itemLabel(lang, state, id)
	if number := itemNumber(state, id); number > 0 {
		page.Item.TeamURL = historyTeamURL(number)
	}
	page.Item.Entries = h.entryViews(lang, state, entries)
	h.render(w, lang, "history", page)
}

func (h handlers) teamHistoryPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state, events := h.Store.State(), h.Store.Events()
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var team *contest.Team
	for i := range state.Teams {
		if state.Teams[i].Number == number {
			team = &state.Teams[i]
		}
	}
	groups := h.teamItemGroups(lang, state, events, number)
	if team == nil && len(groups) == 0 {
		http.NotFound(w, r)
		return
	}
	page := historyPage{Mode: "team", OtherLangURL: otherLangURL(lang, r)}
	page.Team.Number = number
	if team != nil {
		page.Team.Names = team.Names
		if own := h.teamOwnEntries(lang, state, events, *team); len(own.Entries) > 0 {
			page.Team.Groups = append(page.Team.Groups, own)
		}
	}
	page.Team.Groups = append(page.Team.Groups, groups...)
	h.render(w, lang, "history", page)
}

func (h handlers) teamOwnEntries(lang string, state contest.State, events []contest.Event, team contest.Team) teamGroup {
	group := teamGroup{Label: h.tr(lang, "history.team_events")}
	for _, e := range sortedByTime(events) {
		switch p := e.Payload.(type) {
		case contest.TeamAdded:
			if p.Number != team.Number {
				continue
			}
		case contest.RoundStarted:
			if p.RoundID != team.RoundID {
				continue
			}
		case contest.RoundStartCorrected:
			if p.RoundID != team.RoundID {
				continue
			}
		default:
			continue
		}
		group.Entries = append(group.Entries, h.entryView(lang, state, e, "", nil))
	}
	return group
}

func (h handlers) teamItemGroups(lang string, state contest.State, events []contest.Event, number int) []teamGroup {
	var ids []string
	for id, f := range state.Finishes {
		if f.Number == number || (state.Decisions[id].Number.Made && state.Decisions[id].Number.Value == number) {
			ids = append(ids, id)
		}
	}
	for id, c := range state.Counts {
		if c.Number == number {
			ids = append(ids, id)
		}
	}
	type timed struct {
		id      string
		entries []contest.ItemEntry
	}
	var items []timed
	for _, id := range ids {
		items = append(items, timed{id, contest.ItemHistory(events, id)})
	}
	slices.SortFunc(items, func(a, b timed) int {
		if c := a.entries[0].Event.At.Compare(b.entries[0].Event.At); c != 0 {
			return c
		}
		return compareStrings(a.id, b.id)
	})
	var groups []teamGroup
	for _, item := range items {
		groups = append(groups, teamGroup{
			Label: h.itemLabel(lang, state, item.id), ItemURL: historyItemURL(item.id),
			Entries: h.entryViews(lang, state, item.entries),
		})
	}
	return groups
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func sortedByTime(events []contest.Event) []contest.Event {
	ordered := slices.Clone(events)
	slices.SortStableFunc(ordered, func(a, b contest.Event) int { return a.At.Compare(b.At) })
	return ordered
}

func itemNumber(state contest.State, id string) int {
	if f, ok := state.Finishes[id]; ok {
		if d := state.Decisions[id]; d.Number.Made {
			return d.Number.Value
		}
		return f.Number
	}
	return state.Counts[id].Number
}

func (h handlers) itemLabel(lang string, state contest.State, id string) string {
	if _, ok := state.Finishes[id]; ok {
		return h.tr(lang, "history.item_finish", "number", itemNumber(state, id))
	}
	if c, ok := state.Counts[id]; ok {
		return h.tr(lang, "history.item_count", "number", c.Number)
	}
	return h.tr(lang, "history.item_unknown")
}

// itemRun follows an item through its events in order, to say what each decision changed.
type itemRun struct {
	number int
	time   string
	known  bool
}

func (h handlers) entryViews(lang string, state contest.State, entries []contest.ItemEntry) []entryView {
	var run itemRun
	var views []entryView
	for _, entry := range entries {
		status := ""
		switch {
		case entry.Current:
			status = h.tr(lang, "history.current")
		case entry.NoEffect():
			status = h.tr(lang, "history.no_effect")
		}
		views = append(views, h.entryView(lang, state, entry.Event, status, &run))
	}
	return views
}

func (h handlers) entryView(lang string, state contest.State, e contest.Event, status string, run *itemRun) entryView {
	who := ""
	if f := factsOf(state, e); f.Judge != "" {
		who = h.judgeName(lang, state, f.Judge)
	}
	return entryView{
		Time: laptopClock(e.At), Who: who, Kind: h.kindName(lang, e.Payload.Kind()),
		Change: h.change(lang, state, e.Payload, run), Note: noteOf(e.Payload), Status: status,
	}
}

func (h handlers) kindName(lang, kind string) string { return h.tr(lang, "log.kind."+kind) }

func noteOf(p contest.Payload) string {
	switch p := p.(type) {
	case contest.FinishDiscarded:
		return p.Note
	case contest.FinishRestored:
		return p.Note
	case contest.CountDiscarded:
		return p.Note
	case contest.CountRestored:
		return p.Note
	case contest.FinishNumberCorrected:
		return p.Note
	case contest.FinishTimeCorrected:
		return p.Note
	case contest.ItemAccepted:
		return p.Note
	case contest.FinishAdded:
		return p.Note
	case contest.CountAdded:
		return p.Note
	case contest.RoundStartCorrected:
		return p.Note
	}
	return ""
}

// change says what an event does: with a run, a correction shows its before and after.
func (h handlers) change(lang string, state contest.State, p contest.Payload, run *itemRun) string {
	if run == nil {
		run = &itemRun{}
	}
	switch p := p.(type) {
	case contest.FinishRecorded:
		at := p.TapTime
		if !p.AdjustedTime.IsZero() {
			at = p.AdjustedTime
		}
		*run = itemRun{number: p.Number, time: laptopClock(at), known: true}
		return h.tr(lang, "history.finish", "number", p.Number, "time", run.time)
	case contest.FinishAdded:
		*run = itemRun{number: p.Number, time: laptopClock(p.Time), known: true}
		return h.tr(lang, "history.finish", "number", p.Number, "time", run.time)
	case contest.CountRecorded:
		return h.countChange(lang, p.Number, p.Pieces, p.Mode)
	case contest.CountAdded:
		return h.countChange(lang, p.Number, p.Pieces, p.Mode)
	case contest.FinishCancelled:
		return h.tr(lang, "history.cancelled")
	case contest.FinishDiscarded, contest.CountDiscarded:
		return h.tr(lang, "history.discarded")
	case contest.FinishRestored, contest.CountRestored:
		return h.tr(lang, "history.restored")
	case contest.ItemAccepted:
		return h.tr(lang, "history.accepted")
	case contest.FinishNumberCorrected:
		before := "?"
		if run.known {
			before = strconv.Itoa(run.number)
		}
		run.number = p.Number
		return h.tr(lang, "history.number", "before", before, "after", p.Number)
	case contest.FinishTimeCorrected:
		before := "?"
		if run.known {
			before = run.time
		}
		run.time = laptopClock(p.Time)
		return h.tr(lang, "history.time", "before", before, "after", run.time)
	case contest.ContestCreated:
		return fmt.Sprintf("%s (%s)", p.Name, p.Date)
	case contest.RoundAdded:
		return p.Name
	case contest.TeamAdded:
		return h.tr(lang, "history.team", "number", p.Number, "names", p.Names)
	case contest.RoundStartCorrected:
		return laptopClock(p.StartedAt)
	case contest.RoundStarted:
		return findRoundName(state, p.RoundID)
	case contest.JudgeSignedIn:
		return p.Name
	case contest.JudgeSignedOut:
		return h.judgeName(lang, state, p.JudgeID)
	}
	return ""
}

func (h handlers) countChange(lang string, number, pieces int, mode string) string {
	return h.tr(lang, "history.count", "number", number, "count", h.tr(lang, "count."+mode, "pieces", pieces))
}

func findRoundName(state contest.State, id string) string {
	if round := findRound(state, id); round != nil {
		return round.Name
	}
	return id
}

type eventFacts struct {
	Numbers []int
	RoundID string
	Judge   string
	ItemID  string
}

// factsOf is what the log's filters and columns read from an event: the numbers it concerns (the item's current
// number first), its round, who made it and the item it targets.
func factsOf(state contest.State, e contest.Event) eventFacts {
	var f eventFacts
	switch p := e.Payload.(type) {
	case contest.TeamAdded:
		f.Numbers, f.RoundID = []int{p.Number}, p.RoundID
	case contest.RoundAdded:
		f.RoundID = p.RoundID
	case contest.RoundStarted:
		f.RoundID = p.RoundID
	case contest.RoundStartCorrected:
		f.RoundID, f.Judge = p.RoundID, contest.Organizer
	case contest.FinishRecorded:
		f.Judge = p.Judge
	case contest.CountRecorded:
		f.Judge = p.Judge
	case contest.FinishCancelled:
		f.Judge = p.Judge
	case contest.FinishAdded, contest.CountAdded:
		f.Judge = contest.Organizer
	case contest.JudgeSignedIn:
		f.Judge = p.JudgeID
	case contest.JudgeSignedOut:
		f.Judge = p.JudgeID
	}
	if id, ok := contest.ItemOf(e.Payload); ok {
		f.ItemID = id
		f.Numbers = itemNumbers(state, id, f.Numbers)
		if contest.DecisionKind(e.Payload) != "" {
			f.Judge = contest.Organizer
		}
	}
	if f.RoundID == "" && len(f.Numbers) > 0 {
		for _, team := range state.Teams {
			if team.Number == f.Numbers[0] {
				f.RoundID = team.RoundID
			}
		}
	}
	return f
}

func itemNumbers(state contest.State, id string, numbers []int) []int {
	add := func(n int) {
		if n > 0 && !slices.Contains(numbers, n) {
			numbers = append(numbers, n)
		}
	}
	if d := state.Decisions[id]; d.Number.Made {
		add(d.Number.Value)
	}
	add(state.Finishes[id].Number)
	add(state.Counts[id].Number)
	return numbers
}

func (h handlers) logPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	state, events := h.Store.State(), h.Store.Events()
	query := r.URL.Query()
	filters := filtersView{
		Number: query.Get("number"), Judge: query.Get("judge"), Round: query.Get("round"), Kind: query.Get("kind"),
	}
	wantNumber, err := strconv.Atoi(filters.Number)
	hasNumber := err == nil

	var kinds []string
	for _, e := range events {
		if !slices.Contains(kinds, e.Payload.Kind()) {
			kinds = append(kinds, e.Payload.Kind())
		}
	}
	slices.Sort(kinds)
	for _, kind := range kinds {
		filters.Kinds = append(filters.Kinds, option{kind, h.kindName(lang, kind)})
	}
	filters.Judges = append(filters.Judges, option{contest.Organizer, h.judgeName(lang, state, contest.Organizer)})
	judgeIDs := make([]string, 0, len(state.Judges))
	for id := range state.Judges {
		judgeIDs = append(judgeIDs, id)
	}
	slices.Sort(judgeIDs)
	for _, id := range judgeIDs {
		filters.Judges = append(filters.Judges, option{id, state.Judges[id].Name})
	}
	for _, round := range state.Rounds {
		filters.Rounds = append(filters.Rounds, option{round.ID, round.Name})
	}

	page := historyPage{Mode: "log", OtherLangURL: otherLangURL(lang, r)}
	for _, e := range events {
		f := factsOf(state, e)
		switch {
		case hasNumber && !slices.Contains(f.Numbers, wantNumber),
			filters.Judge != "" && f.Judge != filters.Judge,
			filters.Round != "" && f.RoundID != filters.Round,
			filters.Kind != "" && e.Payload.Kind() != filters.Kind:
			continue
		}
		row := logRow{
			Time: laptopClock(e.At), Kind: h.kindName(lang, e.Payload.Kind()),
			Summary: h.change(lang, state, e.Payload, nil), Raw: rawJSON(h, e),
		}
		if note := noteOf(e.Payload); note != "" {
			row.Summary += " " + note
		}
		if f.RoundID != "" {
			row.Round = findRoundName(state, f.RoundID)
		}
		if len(f.Numbers) > 0 {
			row.Number = strconv.Itoa(f.Numbers[0])
		}
		if f.Judge != "" {
			row.Judge = h.judgeName(lang, state, f.Judge)
		}
		if f.ItemID != "" {
			row.ItemURL = historyItemURL(f.ItemID)
		}
		page.Log.Rows = append(page.Log.Rows, row)
	}
	page.Log.Filters = filters
	h.render(w, lang, "history", page)
}

func rawJSON(h handlers, e contest.Event) string {
	line, err := contest.Encode(e)
	if err != nil {
		h.Log.Error("cannot encode event", "kind", e.Payload.Kind(), "err", err)
		return ""
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, line, "", "  "); err != nil {
		h.Log.Error("cannot indent event", "kind", e.Payload.Kind(), "err", err)
		return string(line)
	}
	return pretty.String()
}
