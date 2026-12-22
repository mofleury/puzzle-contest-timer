package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

type decisionAnswer struct {
	Done  string `json:"done"`
	Error string `json:"error"`
	Stale bool   `json:"stale"`
	Undo  *struct {
		URL    string            `json:"url"`
		Fields map[string]string `json:"fields"`
	} `json:"undo"`
}

// fetch posts a form as rounds.js does, asking for JSON.
func fetch(t *testing.T, router http.Handler, path string, form url.Values) (int, decisionAnswer) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	var answer decisionAnswer
	if err := json.Unmarshal(res.Body.Bytes(), &answer); err != nil {
		t.Fatalf("%s answered %d %q: %v", path, res.Code, res.Body, err)
	}
	return res.Code, answer
}

func undoIt(t *testing.T, router http.Handler, answer decisionAnswer) {
	t.Helper()
	if answer.Undo == nil {
		t.Fatal("no Undo")
	}
	form := url.Values{}
	for name, value := range answer.Undo.Fields {
		form.Set(name, value)
	}
	if code, _ := fetch(t, router, answer.Undo.URL, form); code != http.StatusOK {
		t.Fatalf("Undo answered %d", code)
	}
}

func TestEachDecisionSaysWhatWasDecidedAndItsUndoPutsItBack(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), AdjustedTime: start.Add(99*time.Minute + 123*time.Millisecond), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 9, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
	)
	router := server.NewLocalhostRouter(deps)
	before := deps.Contests.Current().State()

	code, answer := fetch(t, router, "/items/f1/accept", url.Values{"note": {"ok"}, "version": {"f1"}})
	if code != http.StatusOK || answer.Done != "Accepted" {
		t.Errorf("accept answered %d %+v", code, answer)
	}
	undoIt(t, router, answer)
	if got := lastEvent(deps).Payload; got != (contest.ItemAcceptanceWithdrawn{ItemID: "f1", Version: "f1"}) {
		t.Errorf("Undo of accept logged %#v", got)
	}

	_, answer = fetch(t, router, "/items/f1/correct-time", url.Values{"time": {start.Add(80 * time.Minute).Format(time.TimeOnly)}, "version": {"f1"}})
	if answer.Done != "Time corrected: "+start.Add(80*time.Minute).Format(time.TimeOnly) {
		t.Errorf("time correction says %q", answer.Done)
	}
	undoIt(t, router, answer)
	if got := deps.Contests.Current().State().Finishes["f1"]; !got.Time().Equal(before.Finishes["f1"].Time()) {
		t.Errorf("Undo put the time back to %v, want %v", got.Time(), before.Finishes["f1"].Time())
	}

	_, answer = fetch(t, router, "/items/f2/correct-number", url.Values{"number": {"2"}, "version": {"f2"}})
	if answer.Done != "Number corrected: 2" {
		t.Errorf("number correction says %q", answer.Done)
	}
	undoIt(t, router, answer)
	if got := deps.Contests.Current().State().Finishes["f2"].CurrentNumber(); got != 9 {
		t.Errorf("Undo put the number back to %d", got)
	}

	_, answer = fetch(t, router, "/items/f2/discard", url.Values{"as": {"earlier"}})
	if answer.Done != "Earlier finish discarded" {
		t.Errorf("discard says %q", answer.Done)
	}
	undoIt(t, router, answer)
	if _, ok := lastEvent(deps).Payload.(contest.FinishRestored); !ok {
		t.Errorf("Undo of discard logged %#v", lastEvent(deps).Payload)
	}

	code, answer = fetch(t, router, "/add/count", url.Values{"number": {"2"}, "pieces": {"40"}, "mode": {"remaining"}})
	if code != http.StatusOK || answer.Done != "Count added" {
		t.Errorf("add count answered %d %+v", code, answer)
	}
	added := lastEvent(deps).Payload.(contest.CountAdded)
	undoIt(t, router, answer)
	if got := lastEvent(deps).Payload; got != (contest.CountDiscarded{CountID: added.ID}) {
		t.Errorf("Undo of add logged %#v", got)
	}

	_, answer = fetch(t, router, "/add/finish", url.Values{"number": {"3"}, "time": {"10:00"}})
	if answer.Done != "Finish added" || answer.Undo == nil {
		t.Errorf("add finish answered %+v", answer)
	}
	if codes := openFlags(deps); codes["f1"] != contest.FlagLate || codes["f2"] != contest.FlagUnknown {
		t.Errorf("flags after the Undos %v", codes)
	}
}

func TestARefusedFetchAnswersWithItsMessageAndLogsNothing(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)
	before := len(deps.Contests.Current().Events())
	code, answer := fetch(t, router, "/items/f1/correct-time?lang=fr", url.Values{"time": {"midi"}, "version": {"f1"}})
	if code != http.StatusUnprocessableEntity || answer.Error != "Saisissez l'heure au format HH:MM:SS." {
		t.Errorf("answered %d %+v", code, answer)
	}
	if code, answer = fetch(t, router, "/rounds/r1/start-correction", url.Values{"time": {"late"}}); code != http.StatusUnprocessableEntity || answer.Error == "" {
		t.Errorf("start correction answered %d %+v", code, answer)
	}
	if after := len(deps.Contests.Current().Events()); after != before {
		t.Errorf("refused fetches logged %d events", after-before)
	}
}

func TestToDoOrderAndCountsWithTeamsStillToCountAsOneLine(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.RoundStarted{RoundID: "r2"},
		contest.FinishRecorded{FinishID: "late", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "dup0", Number: 2, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "dup", Number: 2, TapTime: start.Add(30 * time.Minute), Judge: "j2"},
		contest.FinishRecorded{FinishID: "unknown", Number: 77, TapTime: start.Add(110 * time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "early", Number: 4, Pieces: 5, Mode: contest.CountPlaced, Judge: "j1", CountedAt: time.Now()},
	)
	router := server.NewLocalhostRouter(deps)
	body := get(t, router, "/rounds/todo").Body.String()
	order := []string{`id="todo-unknown"`, `id="todo-dup"`, `id="todo-late"`, `id="todo-missing-r1"`, `id="todo-early"`}
	for i := 1; i < len(order); i++ {
		if strings.Index(body, order[i-1]) < 0 || strings.Index(body, order[i-1]) > strings.Index(body, order[i]) {
			t.Fatalf("%s is not before %s:\n%s", order[i-1], order[i], pageInfo(t, body))
		}
	}
	assertPage(t, get(t, router, "/rounds/todo"), http.StatusOK, "Solo: 1 team still to count", "All (5)", "No round (1)", "Solo (3)", "Duo (1)",
		`href="/log?number=77&amp;back=/"`)
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, "To do: 5")
	assertPage(t, get(t, router, "/rounds/cards"), http.StatusOK, "3 to do", "1 to do", "1 team to count · 2 flags to decide", "left · started at")
}

func TestTeamsStillToCountWaitForTheTimeLimit(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, "To do: 0")
	if strings.Contains(get(t, router, "/rounds/todo").Body.String(), "todo-missing") {
		t.Error("teams are to count before the time limit")
	}
	assertPage(t, get(t, router, "/rounds/cards"), http.StatusOK, "left · started at", "Not started · 0 teams · 120 min", "0 to do")
}

func TestAnOverRoundCardStopsAtItsLimitAndWarnsUntilEveryTeamHasAResultAndEveryFlagIsDecided(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	cards := func() string { return get(t, router, "/rounds/cards").Body.String() }
	assertPage(t, get(t, router, "/rounds/cards"), http.StatusOK, `class="round-card stage-over over-open"`, "1:30:00", "3 teams to count")
	if strings.Contains(cards(), "data-clock") {
		t.Error("an over round's clock still ticks")
	}

	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(30 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f1b", Number: 1, TapTime: start.Add(40 * time.Minute), Judge: "j2"},
		contest.CountRecorded{ID: "c2", Number: 2, Pieces: 300, Mode: contest.CountPlaced, Judge: "j1", CountedAt: time.Now()},
	)
	assertPage(t, get(t, router, "/rounds/cards"), http.StatusOK, "1 team to count · 1 flag to decide")

	record(t, deps, contest.CountRecorded{ID: "c3", Number: 3, Pieces: 200, Mode: contest.CountPlaced, Judge: "j1", CountedAt: time.Now()})
	assertPage(t, get(t, router, "/rounds/cards"), http.StatusOK, `class="round-card stage-over over-open"`, ">1 flag to decide<")

	if code, answer := fetch(t, router, "/items/f1b/discard", url.Values{}); code != http.StatusOK {
		t.Fatalf("discard answered %d %+v", code, answer)
	}
	assertPage(t, get(t, router, "/rounds/cards?lang=fr"), http.StatusOK, `class="round-card stage-over over-done"`, "1:30:00", "Terminée · démarrée à 09:00:00")
	if body := cards(); strings.Contains(body, "stage-over-text") || strings.Contains(body, "to count") {
		t.Errorf("a round with nothing left still warns:\n%s", pageInfo(t, body))
	}
}
