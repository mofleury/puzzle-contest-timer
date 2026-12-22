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
	// Summary leaves out what the other columns say; FullSummary is the same text as in the report's history.
	Summary     string
	FullSummary string
	URL         string
	Marked      bool
	Selected    bool
}

type logDetail struct {
	Event      *logEventView
	Team       *logTeamView
	ReportName string
	Report     []entryView
}

type logEventView struct {
	Title string
	Raw   string
	Fix   *reportFix
}

// reportFix is what the correction fold of a finish or count shows: its current state, and where its forms post and
// come back to. Action ends with "/", the decision's name follows it.
type reportFix struct {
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
	Number  int
	Name    string
	Round   string
	Known   bool
	Result  string
	ToDo    int
	Reports []logTeamReport
	// CanAdd offers a finish or count added by hand: only a known team without a result, whose fix is otherwise a
	// correction of its report.
	CanAdd bool
	Back   string
}

type logTeamReport struct {
	Label   string
	URL     string
	Entries []entryView
	Fix     *reportFix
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

func firstEventOf(events []contest.Event, reportID string) int {
	return slices.IndexFunc(events, func(e contest.Event) bool {
		return e.Payload.Facts().ReportID == reportID
	})
}

type reportHistories map[string][]contest.ReportEntry

type reportEntries struct {
	id      string
	entries []contest.ReportEntry
}

func (h handlers) teamReports(state contest.State, histories reportHistories, number int) []reportEntries {
	var reports []reportEntries
	for _, r := range state.Reports() {
		// A damaged log may hold a report with no ID, which has no history.
		if entries := histories[r.ID]; len(entries) > 0 && (r.Number == number || r.RecordedNumber == number) {
			reports = append(reports, reportEntries{r.ID, entries})
		}
	}
	slices.SortFunc(reports, func(a, b reportEntries) int {
		if c := a.entries[0].Event.At.Compare(b.entries[0].Event.At); c != 0 {
			return c
		}
		return strings.Compare(a.id, b.id)
	})
	return reports
}

func (h handlers) reportLabel(lang string, state contest.State, id string) string {
	report, ok := state.Report(id)
	if !ok {
		return h.tr(lang, "history.report_unknown")
	}
	return h.tr(lang, "history.report_"+report.Kind, "number", report.Number)
}

func (h handlers) entryViews(lang string, state contest.State, entries []contest.ReportEntry) []entryView {
	var views []entryView
	for _, entry := range entries {
		status := ""
		switch {
		case entry.Current:
			status = h.tr(lang, "history.current")
		case entry.NoEffect():
			status = h.tr(lang, "history.no_effect")
		}
		views = append(views, h.entryView(lang, state, entry, status))
	}
	return views
}

func (h handlers) entryView(lang string, state contest.State, entry contest.ReportEntry, status string) entryView {
	facts, who := entry.Event.Payload.Facts(), ""
	if facts.Author != "" {
		who = h.judgeName(lang, state, facts.Author)
	}
	what := h.eventKind(lang, state, entry.Event)
	if change := h.change(lang, state, entry); change != "" {
		what += ": " + change
	}
	if facts.Note != "" {
		what += " (" + facts.Note + ")"
	}
	return entryView{Time: laptopClock(entry.Event.At), Who: who, What: what, Status: status}
}

func (h handlers) kindName(lang, kind string) string { return h.tr(lang, "log.kind."+kind) }

// filterKindName is a kind as the filter lists it: an acceptance covers finishes and counts alike.
func (h handlers) filterKindName(lang, kind string) string {
	if kind == (contest.ReportAccepted{}).Kind() {
		return h.tr(lang, "log.filter.item_accepted")
	}
	return h.kindName(lang, kind)
}

// change says what an event does; the entry of an event about no report holds the event alone.
func (h handlers) change(lang string, state contest.State, entry contest.ReportEntry) string {
	switch p := entry.Event.Payload.(type) {
	case contest.FinishRecorded:
		return h.tr(lang, "history.finish", "number", p.Number, "time", laptopClock(p.FinishTime()))
	case contest.FinishAdded:
		return h.tr(lang, "history.finish", "number", p.Number, "time", laptopClock(p.Time))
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
	case contest.ReportAccepted:
		return h.tr(lang, "history.accepted")
	case contest.ReportAcceptanceWithdrawn:
		return h.tr(lang, "history.acceptance_withdrawn")
	case contest.FinishNumberCorrected:
		before := "?"
		if entry.Before.Number != 0 {
			before = strconv.Itoa(entry.Before.Number)
		}
		return h.tr(lang, "history.number", "before", before, "after", p.Number)
	case contest.FinishTimeCorrected:
		return h.tr(lang, "history.time", "before", clockBefore(entry), "after", laptopClock(p.Time))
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
	return h.tr(lang, "history.count", "number", number, "count", h.pieces(lang, pieces, mode))
}

func (h handlers) pieces(lang string, pieces int, mode string) string {
	return h.tr(lang, "count."+mode, "pieces", pieces)
}

func clockBefore(entry contest.ReportEntry) string {
	if entry.Before.Time.IsZero() {
		return "?"
	}
	return laptopClock(entry.Before.Time)
}

// rowSummary is change for a row of the list, short enough for its column on the smallest screen.
func (h handlers) rowSummary(lang string, state contest.State, entry contest.ReportEntry) string {
	switch p := entry.Event.Payload.(type) {
	case contest.FinishRecorded:
		return laptopClock(p.FinishTime())
	case contest.FinishAdded:
		return laptopClock(p.Time)
	case contest.CountRecorded:
		return h.pieces(lang, p.Pieces, p.Mode)
	case contest.CountAdded:
		return h.pieces(lang, p.Pieces, p.Mode)
	case contest.FinishTimeCorrected:
		return clockBefore(entry) + " → " + laptopClock(p.Time)
	}
	return h.change(lang, state, entry)
}

func findRoundName(state contest.State, id string) string {
	if round := findRound(state, id); round != nil {
		return round.Name
	}
	return id
}

// eventFacts is what the log's filters and columns read from an event: its own facts, its round found by its number when
// it names none, and the numbers it concerns (its report's current number first).
type eventFacts struct {
	contest.Facts
	Numbers []int
}

func factsOf(state contest.State, e contest.Event) eventFacts {
	f := eventFacts{Facts: e.Payload.Facts()}
	if f.ReportID != "" {
		f.Numbers = reportNumbers(state, f.ReportID)
	}
	if f.RoundID == "" && len(f.Numbers) > 0 {
		if team := findTeam(state, f.Numbers[0]); team != nil {
			f.RoundID = team.RoundID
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

func reportNumbers(state contest.State, id string) []int {
	var numbers []int
	add := func(n int) {
		if n > 0 && !slices.Contains(numbers, n) {
			numbers = append(numbers, n)
		}
	}
	report, _ := state.Report(id)
	add(report.Number)
	add(report.RecordedNumber)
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

	histories := reportHistories(contest.ReportHistories(events))
	entries := make([]contest.ReportEntry, len(events))
	for i, e := range events {
		entries[i] = contest.ReportEntry{Event: e, Index: i}
	}
	for _, history := range histories {
		for _, entry := range history {
			entries[entry.Index] = entry
		}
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
			(q.Sender != "" && f.Author != q.Sender) ||
			(q.Kind != "" && e.Payload.Kind() != q.Kind) {
			continue
		}
		row := logRow{
			Time: laptopClock(e.At), Kind: h.eventKind(lang, state, e),
			Summary: h.rowSummary(lang, state, entries[i]), FullSummary: h.change(lang, state, entries[i]),
			Marked: mark > 0 && slices.Contains(f.Numbers, mark), Selected: i == selected,
			URL: q.withEvent(i).URL(),
		}
		if f.Note != "" {
			row.Summary += " " + f.Note
			row.FullSummary += " " + f.Note
		}
		if f.Author != "" {
			row.Sender = h.judgeName(lang, state, f.Author)
		}
		if len(f.Numbers) > 0 {
			row.Number = strconv.Itoa(f.Numbers[0])
			row.NumberURL = h.numberURL(state, f.Numbers[0], q.Back)
		}
		page.Rows = append(page.Rows, row)
	}

	teamNumber, selectedReport := mark, ""
	if onlyErr == nil && only > 0 {
		teamNumber = only
	}
	if len(page.Rows) == 0 && onlyErr == nil && only > 0 && findTeam(state, only) != nil {
		page.EmptyTeam = only
	}
	if selected >= 0 {
		selectedReport = facts[selected].ReportID
		page.Detail.Event, page.Detail.ReportName, page.Detail.Report = h.eventDetail(lang, state, histories, events[selected], q)
		if len(facts[selected].Numbers) > 0 {
			teamNumber = facts[selected].Numbers[0]
		}
	}
	if teamNumber > 0 {
		page.Detail.Team = h.teamDetail(lang, state, histories, events, teamNumber, q, selectedReport)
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
	if p, ok := e.Payload.(contest.ReportAccepted); ok {
		if report, _ := state.Report(p.ReportID); report.Kind == contest.ReportCount {
			return h.tr(lang, "log.kind.item_accepted_count")
		}
	}
	return h.kindName(lang, e.Payload.Kind())
}

func (h handlers) eventDetail(lang string, state contest.State, histories reportHistories, e contest.Event, q logQuery) (*logEventView, string, []entryView) {
	view := &logEventView{Title: h.eventKind(lang, state, e), Raw: rawJSON(h, e)}
	id := e.Payload.Facts().ReportID
	if id == "" {
		return view, "", nil
	}
	view.Fix = newReportFix(state, id, q.URL())
	return view, h.reportLabel(lang, state, id), h.entryViews(lang, state, histories[id])
}

func (h handlers) teamDetail(lang string, state contest.State, histories reportHistories, events []contest.Event, number int, q logQuery, shownReport string) *logTeamView {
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
	for _, report := range h.teamReports(state, histories, number) {
		if report.id == shownReport {
			continue
		}
		view.Reports = append(view.Reports, logTeamReport{
			Label: h.reportLabel(lang, state, report.id), Entries: h.entryViews(lang, state, report.entries),
			URL: q.withEvent(firstEventOf(events, report.id)).URL(), Fix: newReportFix(state, report.id, q.URL()),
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

// newReportFix gives the fold of a finish or count by its ID, nil for any other ID.
func newReportFix(state contest.State, id, back string) *reportFix {
	report, ok := state.Report(id)
	if !ok {
		return nil
	}
	return &reportFix{
		Action: "/reports/" + url.PathEscape(id) + "/", Version: report.Version, Back: back,
		Finish: report.Kind == contest.ReportFinish, Number: report.Number, Time: laptopClock(report.Time),
		Discarded: report.Discarded, Cancelled: report.Cancelled,
	}
}
