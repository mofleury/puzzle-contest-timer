package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The organizer's log view (DESIGN.md, The log is a list with a detail panel, a tab per round): a plain page load per
// choice. The URL holds the whole state, so a number tapped anywhere is a link:
// /log?round=<round id or "none">&number=<n>&back=<local path>. An event is chosen by its position in the log. The
// detail panel corrects any finish or count, and adds one for a team without a result; each form comes back here.

const noRoundTab = "none"

type logPage struct {
	Header   headerView
	Error    string
	BackURL  string
	Tabs     []logTab
	Form     logForm
	Rows     []logRow
	ClearURL string
	// EmptyTeam is the team filtered on when no event matches, so the list says it has none yet; 0 otherwise.
	EmptyTeam int
	Detail    logDetail
}

type logTab struct {
	Label   string
	URL     string
	Count   int
	Current bool
}

type logForm struct {
	Round   string
	Mark    string
	Event   string
	Back    string
	Only    string
	Sender  string
	Kind    string
	Senders []option
	Kinds   []option
}

type option struct {
	Value string
	Label string
}

type logRow struct {
	Time      string
	Sender    string
	Kind      string
	Number    string
	NumberURL string
	Summary   string
	URL       string
	Marked    bool
	Selected  bool
}

type logDetail struct {
	Event    *logEventView
	Team     *logTeamView
	ItemName string
	Item     []entryView
}

type logEventView struct {
	Title string
	Raw   string
	Fix   *itemFix
}

// itemFix is what the correction fold of a finish or count shows: its current state, and where its forms post and
// come back to. Action ends with "/", the decision's name follows it.
type itemFix struct {
	Action    string
	Version   string
	Back      string
	Finish    bool
	Number    int
	Time      string
	Discarded bool
	Cancelled bool
}

type logTeamView struct {
	Number int
	Name   string
	Round  string
	Known  bool
	Result string
	ToDo   int
	Items  []logTeamItem
	// CanAdd offers a finish or count added by hand: only a known team without a result, whose fix is otherwise a
	// correction of its item.
	CanAdd bool
	Back   string
}

type logTeamItem struct {
	Label   string
	URL     string
	Entries []entryView
	Fix     *itemFix
}

type entryView struct {
	Time   string
	Who    string
	What   string
	Status string
}

// logQuery is the state of the log page: which tab, what is marked, the filters, the chosen event and where Back goes.
type logQuery struct {
	Round, Mark, Only, Sender, Kind, Event, Back string
}

func (q logQuery) URL() string {
	values := url.Values{}
	for name, value := range map[string]string{
		"round": q.Round, "number": q.Mark, "only": q.Only, "sender": q.Sender, "kind": q.Kind, "event": q.Event, "back": q.Back,
	} {
		if value != "" {
			values.Set(name, value)
		}
	}
	if len(values) == 0 {
		return "/log"
	}
	return "/log?" + values.Encode()
}

// localPath is the path a Back link or a form may send the browser to: one starting with a single "/", so never
// another site.
func localPath(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.ContainsAny(path, "\\") {
		return ""
	}
	for _, r := range path {
		if r < ' ' || r == 0x7f {
			return ""
		}
	}
	return path
}

func (h handlers) addHistory(mux *http.ServeMux) {
	mux.HandleFunc("GET /log", h.logPage)
}

// numberURL is the link that opens the tab of the round of a team with that number, its events marked.
func (h handlers) numberURL(state contest.State, number int, back string) string {
	query := logQuery{Round: noRoundTab, Mark: strconv.Itoa(number), Back: back}
	if team := findTeam(state, number); team != nil {
		query.Round = team.RoundID
	}
	return query.URL()
}

func findTeam(state contest.State, number int) *contest.Team {
	for i := range state.Teams {
		if state.Teams[i].Number == number {
			return &state.Teams[i]
		}
	}
	return nil
}

func firstEventOf(events []contest.Event, itemID string) int {
	return slices.IndexFunc(events, func(e contest.Event) bool {
		id, ok := contest.ItemOf(e.Payload)
		return ok && id == itemID
	})
}

type itemEntries struct {
	id      string
	entries []contest.ItemEntry
}

func (h handlers) teamItems(state contest.State, events []contest.Event, number int) []itemEntries {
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
	var items []itemEntries
	for _, id := range ids {
		items = append(items, itemEntries{id, contest.ItemHistory(events, id)})
	}
	slices.SortFunc(items, func(a, b itemEntries) int {
		if c := a.entries[0].Event.At.Compare(b.entries[0].Event.At); c != 0 {
			return c
		}
		return strings.Compare(a.id, b.id)
	})
	return items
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
	what := h.eventKind(lang, state, e)
	if change := h.change(lang, state, e.Payload, run); change != "" {
		what += ": " + change
	}
	if note := noteOf(e.Payload); note != "" {
		what += " (" + note + ")"
	}
	return entryView{Time: laptopClock(e.At), Who: who, What: what, Status: status}
}

func (h handlers) kindName(lang, kind string) string { return h.tr(lang, "log.kind."+kind) }

// filterKindName is a kind as the filter lists it: an acceptance covers finishes and counts alike.
func (h handlers) filterKindName(lang, kind string) string {
	if kind == (contest.ItemAccepted{}).Kind() {
		return h.tr(lang, "log.filter.item_accepted")
	}
	return h.kindName(lang, kind)
}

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
	case contest.ItemAcceptanceWithdrawn:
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
	case contest.ItemAcceptanceWithdrawn:
		return h.tr(lang, "history.acceptance_withdrawn")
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
	case contest.RoundStarted:
		f.RoundID, f.Judge = p.RoundID, contest.Organizer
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

func (f eventFacts) tab() string {
	if f.RoundID == "" {
		return noRoundTab
	}
	return f.RoundID
}

// A number of no team is mostly a mistyped one: its events are on "No round", or on a team's tab once corrected,
// where the open tab may already list them.
func numberTab(state contest.State, facts []eventFacts, number int, open string) string {
	if team := findTeam(state, number); team != nil {
		return team.RoundID
	}
	holding := map[string]bool{}
	for _, f := range facts {
		if slices.Contains(f.Numbers, number) {
			holding[f.tab()] = true
		}
	}
	if len(holding) == 0 || holding[open] {
		return open
	}
	if holding[noRoundTab] {
		return noRoundTab
	}
	for _, round := range state.Rounds {
		if holding[round.ID] {
			return round.ID
		}
	}
	return open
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
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state, events := store.State(), store.Events()
	query := r.URL.Query()
	q := logQuery{
		Round: query.Get("round"), Mark: query.Get("number"), Only: strings.TrimSpace(query.Get("only")),
		Sender: query.Get("sender"), Kind: query.Get("kind"), Event: query.Get("event"), Back: localPath(query.Get("back")),
	}
	mark, _ := strconv.Atoi(q.Mark)
	only, onlyErr := strconv.Atoi(q.Only)
	selected, err := strconv.Atoi(q.Event)
	if err != nil || selected < 0 || selected >= len(events) {
		selected = -1
	}

	known := map[string]bool{noRoundTab: true}
	for _, round := range state.Rounds {
		known[round.ID] = true
	}
	if !known[q.Round] {
		q.Round = ""
	}
	if q.Round == "" {
		switch team := findTeam(state, mark); {
		case team != nil:
			q.Round = team.RoundID
		case len(state.Rounds) > 0 && mark == 0:
			q.Round = state.Rounds[0].ID
		default:
			q.Round = noRoundTab
		}
	}

	facts := make([]eventFacts, len(events))
	counts := map[string]int{}
	for i, e := range events {
		facts[i] = factsOf(state, e)
		counts[facts[i].tab()]++
	}
	if onlyErr == nil && only > 0 {
		if tab := numberTab(state, facts, only, q.Round); tab != q.Round {
			q.Round = tab
			http.Redirect(w, r, q.URL(), http.StatusSeeOther)
			return
		}
	}

	page := logPage{
		Header: h.header(lang, r, store, viewLog), Error: h.errorMessage(lang, r), BackURL: q.Back,
		ClearURL: logQuery{Round: q.Round, Mark: q.Mark, Back: q.Back}.URL(),
	}
	addTab := func(id, label string) {
		page.Tabs = append(page.Tabs, logTab{
			Label: label, Count: counts[id], Current: id == q.Round, URL: logQuery{Round: id, Mark: q.Mark, Back: q.Back}.URL(),
		})
	}
	for _, round := range state.Rounds {
		addTab(round.ID, round.Name)
	}
	addTab(noRoundTab, h.tr(lang, "log.tab_none"))

	page.Form = logForm{
		Round: q.Round, Mark: q.Mark, Event: q.Event, Back: q.Back, Only: q.Only, Sender: q.Sender, Kind: q.Kind,
		Senders: h.senderOptions(lang, state),
	}
	var kinds []string
	for _, e := range events {
		if kind := e.Payload.Kind(); !slices.Contains(kinds, kind) {
			kinds = append(kinds, kind)
			page.Form.Kinds = append(page.Form.Kinds, option{kind, h.filterKindName(lang, kind)})
		}
	}
	slices.SortFunc(page.Form.Kinds, func(a, b option) int { return strings.Compare(a.Label, b.Label) })

	// What each event changed, read in log order so a correction knows its item's value before it.
	summaries := make([]string, len(events))
	runs := map[string]*itemRun{}
	for i, e := range events {
		var run *itemRun
		if id := facts[i].ItemID; id != "" {
			if runs[id] == nil {
				runs[id] = &itemRun{}
			}
			run = runs[id]
		}
		summaries[i] = h.change(lang, state, e.Payload, run)
	}

	order := make([]int, len(events))
	for i := range order {
		order[i] = len(events) - 1 - i
	}
	slices.SortStableFunc(order, func(a, b int) int { return events[b].At.Compare(events[a].At) })
	for _, i := range order {
		e, f := events[i], facts[i]
		if f.tab() != q.Round ||
			(q.Only != "" && (onlyErr != nil || !slices.Contains(f.Numbers, only))) ||
			(q.Sender != "" && f.Judge != q.Sender) ||
			(q.Kind != "" && e.Payload.Kind() != q.Kind) {
			continue
		}
		row := logRow{
			Time: laptopClock(e.At), Kind: h.eventKind(lang, state, e), Summary: summaries[i],
			Marked: mark > 0 && slices.Contains(f.Numbers, mark), Selected: i == selected,
			URL: q.withEvent(i).URL(),
		}
		if note := noteOf(e.Payload); note != "" {
			row.Summary += " " + note
		}
		if f.Judge != "" {
			row.Sender = h.judgeName(lang, state, f.Judge)
		}
		if len(f.Numbers) > 0 {
			row.Number = strconv.Itoa(f.Numbers[0])
			row.NumberURL = h.numberURL(state, f.Numbers[0], q.Back)
		}
		page.Rows = append(page.Rows, row)
	}

	teamNumber, selectedItem := mark, ""
	if onlyErr == nil && only > 0 {
		teamNumber = only
	}
	if len(page.Rows) == 0 && onlyErr == nil && only > 0 && findTeam(state, only) != nil {
		page.EmptyTeam = only
	}
	if selected >= 0 {
		selectedItem, _ = contest.ItemOf(events[selected].Payload)
		page.Detail.Event, page.Detail.ItemName, page.Detail.Item = h.eventDetail(lang, state, events, selected, q)
		if len(facts[selected].Numbers) > 0 {
			teamNumber = facts[selected].Numbers[0]
		}
	}
	if teamNumber > 0 {
		page.Detail.Team = h.teamDetail(lang, state, events, teamNumber, q, selectedItem)
	}
	h.render(w, lang, "log", page)
}

func (q logQuery) withEvent(index int) logQuery {
	q.Event = strconv.Itoa(index)
	return q
}

func (h handlers) senderOptions(lang string, state contest.State) []option {
	options := []option{{contest.Organizer, h.judgeName(lang, state, contest.Organizer)}}
	ids := make([]string, 0, len(state.Judges))
	for id := range state.Judges {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		options = append(options, option{id, state.Judges[id].Name})
	}
	return options
}

// eventKind names an event's kind; an acceptance names what it accepts.
func (h handlers) eventKind(lang string, state contest.State, e contest.Event) string {
	if p, ok := e.Payload.(contest.ItemAccepted); ok {
		if _, isCount := state.Counts[p.ItemID]; isCount {
			return h.tr(lang, "log.kind.item_accepted_count")
		}
	}
	return h.kindName(lang, e.Payload.Kind())
}

func (h handlers) eventDetail(lang string, state contest.State, events []contest.Event, index int, q logQuery) (*logEventView, string, []entryView) {
	e := events[index]
	view := &logEventView{Title: h.eventKind(lang, state, e), Raw: rawJSON(h, e)}
	id, ok := contest.ItemOf(e.Payload)
	if !ok {
		return view, "", nil
	}
	view.Fix = newItemFix(state, id, q.URL())
	return view, h.itemLabel(lang, state, id), h.entryViews(lang, state, contest.ItemHistory(events, id))
}

func (h handlers) teamDetail(lang string, state contest.State, events []contest.Event, number int, q logQuery, shownItem string) *logTeamView {
	view := &logTeamView{Number: number, Back: q.URL()}
	if team := findTeam(state, number); team != nil {
		view.Known, view.Name, view.Round = true, team.Name, findRoundName(state, team.RoundID)
		view.Result, view.CanAdd = h.tr(lang, "log.team_no_result"), true
		for _, row := range contest.Ranking(state, team.RoundID) {
			switch {
			case row.Number != number:
			case row.Finished:
				view.Result, view.CanAdd = clockText(row.Elapsed), false
			case row.Counted:
				view.Result, view.CanAdd = h.tr(lang, "log.team_counted", "pieces", row.PiecesPlaced), false
			}
		}
		for _, f := range contest.Flags(state) {
			if f.Number == number && f.RoundID == team.RoundID {
				view.ToDo++
			}
		}
	}
	for _, item := range h.teamItems(state, events, number) {
		if item.id == shownItem {
			continue
		}
		view.Items = append(view.Items, logTeamItem{
			Label: h.itemLabel(lang, state, item.id), Entries: h.entryViews(lang, state, item.entries),
			URL: q.withEvent(firstEventOf(events, item.id)).URL(), Fix: newItemFix(state, item.id, q.URL()),
		})
	}
	return view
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

// newItemFix gives the fold of a finish or count by its ID, nil for any other ID.
func newItemFix(state contest.State, id, back string) *itemFix {
	d := state.Decisions[id]
	fix := &itemFix{Action: "/items/" + url.PathEscape(id) + "/", Version: state.Version(id), Back: back, Discarded: d.Discarded}
	if f, ok := state.Finishes[id]; ok {
		if d.Time.Made {
			f.CorrectedTime = d.Time.Value
		}
		fix.Finish, fix.Number, fix.Time = true, f.Number, laptopClock(f.Time())
		if d.Number.Made {
			fix.Number = d.Number.Value
		}
		_, fix.Cancelled = state.Cancels[id]
		return fix
	}
	if c, ok := state.Counts[id]; ok {
		fix.Number = c.Number
		return fix
	}
	return nil
}
