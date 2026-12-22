package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const correctedMeanwhile = "Not saved: this finish was corrected in the meantime. Check it before deciding."

// lateFinishContest is a live contest with f1, a late finish of team 1.
func lateFinishContest(t *testing.T, deps server.Deps) {
	t.Helper()
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
}

func currentReport(deps server.Deps, id string) contest.Report {
	report, _ := deps.Contests.Current().State().Report(id)
	return report
}

func currentVersion(deps server.Deps) string { return currentReport(deps, "f1").Version }

func TestADecisionAboutAnotherVersionThanTheCurrentOneIsRefusedAndLogsNothing(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	if code, answer := fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {"f1"}}); code != http.StatusOK {
		t.Fatalf("correction answered %d %+v", code, answer)
	}
	logged := len(deps.Contests.Current().Events())

	forms := map[string]url.Values{
		"accept": {}, "unaccept": {}, "correct-time": {"time": {"10:33:00"}}, "correct-number": {"number": {"2"}},
	}
	for action, form := range forms {
		for _, version := range []string{"f1", "", "other"} {
			form.Set("version", version)
			code, answer := fetch(t, router, "/reports/f1/"+action, form)
			if code != http.StatusUnprocessableEntity || !answer.Stale || answer.Error != correctedMeanwhile {
				t.Errorf("%s of version %q answered %d %+v", action, version, code, answer)
			}
		}
	}
	form := url.Values{"version": {"f1"}, "back": {"/log?round=r1&only=1"}}
	res := post(t, router, "/reports/f1/accept", form)
	assertRefused(t, router, res, correctedMeanwhile)
	if location := res.Header().Get("Location"); !strings.HasPrefix(location, "/log?") {
		t.Errorf("refused back to %q, want the log", location)
	}
	assertPage(t, get(t, router, res.Header().Get("Location")+"&lang=fr"), http.StatusOK,
		"Pas enregistré : cette arrivée a été corrigée entre-temps. Vérifiez-la avant de décider.")
	if after := len(deps.Contests.Current().Events()); after != logged {
		t.Errorf("refused decisions logged %d events", after-logged)
	}
	if code, answer := fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"noon"}, "version": {currentVersion(deps)}}); code != http.StatusUnprocessableEntity || answer.Stale {
		t.Errorf("a wrong time answered %d %+v, want a refusal that is not stale", code, answer)
	}
}

func TestPagesSendTheVersionTheyShow(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	for range 2 {
		field := `<input type="hidden" name="version" value="` + currentVersion(deps) + `">`
		assertPage(t, get(t, router, "/rounds/todo"), http.StatusOK, field)
		assertPage(t, get(t, router, "/log?round=r1&number=1"), http.StatusOK, field)
		fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {currentVersion(deps)}})
	}
}

func TestAcceptThenCorrectThenUndoFlagsTheFinishAgain(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	fetch(t, router, "/reports/f1/accept", url.Values{"version": {"f1"}})
	if len(openFlags(deps)) != 0 {
		t.Fatalf("flags once accepted %v", openFlags(deps))
	}
	_, answer := fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:20:00"}, "version": {"f1"}})
	if len(openFlags(deps)) != 0 {
		t.Fatalf("flags once corrected within the limit %v", openFlags(deps))
	}
	undoIt(t, router, answer)
	if code := openFlags(deps)["f1"]; code != contest.FlagLate {
		t.Errorf("after Undo flagged %q, want late", code)
	}
	if code, answer := fetch(t, router, "/reports/f1/accept", url.Values{"version": {currentVersion(deps)}}); code != http.StatusOK || len(openFlags(deps)) != 0 {
		t.Errorf("accepting again answered %d %+v, flags %v", code, answer, openFlags(deps))
	}
}

func TestUndoIsRefusedOnceTheFinishWasCorrectedAgain(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	_, first := fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {"f1"}})
	fetch(t, router, "/reports/f1/correct-number", url.Values{"number": {"2"}, "version": {currentVersion(deps)}})
	logged := len(deps.Contests.Current().Events())
	form := url.Values{}
	for name, value := range first.Undo.Fields {
		form.Set(name, value)
	}
	if code, answer := fetch(t, router, first.Undo.URL, form); code != http.StatusUnprocessableEntity || !answer.Stale {
		t.Errorf("Undo answered %d %+v", code, answer)
	}
	if after := len(deps.Contests.Current().Events()); after != logged {
		t.Errorf("the refused Undo logged %d events", after-logged)
	}
}

func TestOfSeveralCorrectionsOfOneVersionAtOnceOnlyOneIsRecorded(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	before := len(deps.Contests.Current().Events())
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			post(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {"f1"}})
		})
	}
	group.Wait()
	if after := len(deps.Contests.Current().Events()); after != before+1 {
		t.Errorf("%d corrections recorded, want 1", after-before)
	}
}

func TestTheLogShowsAnAcceptanceReplacedByACorrectionAsHavingNoEffect(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	fetch(t, router, "/reports/f1/accept", url.Values{"version": {"f1"}})
	fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {"f1"}})
	body := get(t, router, "/log?round=r1&number=1").Body.String()
	if !strings.Contains(body, "accepted</td><td>no effect</td>") {
		t.Errorf("the acceptance is not shown as having no effect:\n%s", pageInfo(t, body))
	}
}
