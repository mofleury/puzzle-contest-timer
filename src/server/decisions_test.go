package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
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

func TestAStaleDecisionIsRefusedWithItsWordsAndLogsNothing(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	code, corrected := fetch(t, router, "/reports/f1/correct-time", url.Values{"time": {"10:35:00"}, "version": {"f1"}})
	if code != http.StatusOK {
		t.Fatalf("correction answered %d %+v", code, corrected)
	}
	fetch(t, router, "/reports/f1/correct-number", url.Values{"number": {"2"}, "version": {currentVersion(deps)}})
	logged := len(deps.Contests.Current().Events())

	code, answer := fetch(t, router, "/reports/f1/accept", url.Values{"version": {"f1"}})
	if code != http.StatusUnprocessableEntity || !answer.Stale || answer.Error != correctedMeanwhile {
		t.Errorf("answered %d %+v", code, answer)
	}
	undo := url.Values{}
	for name, value := range corrected.Undo.Fields {
		undo.Set(name, value)
	}
	if code, answer := fetch(t, router, corrected.Undo.URL, undo); code != http.StatusUnprocessableEntity || !answer.Stale {
		t.Errorf("a stale Undo answered %d %+v", code, answer)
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

func TestAFinishTimeIsConfirmedWithItsElapsedTimeWhenItHasOne(t *testing.T) {
	now := time.Date(2026, 12, 20, 22, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 4, "r2", "Duo team")
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	now = now.Add(2 * time.Hour)
	record(t, deps,
		contest.FinishRecorded{FinishID: "ranked", Number: 4, TapTime: now, Judge: "j1"},
		contest.FinishRecorded{FinishID: "waiting", Number: 1, TapTime: now, Judge: "j1"},
		contest.FinishRecorded{FinishID: "unknown", Number: 99, TapTime: now, Judge: "j1"},
	)
	router := server.NewLocalhostRouter(deps)
	for _, test := range []struct{ path, number, time, en, fr string }{
		{"/reports/ranked/correct-time", "", "00:10:00", "Time corrected: 00:10:00 (2:10:00)", "Heure corrigée : 00:10:00 (2:10:00)"},
		{"/reports/ranked/correct-time", "", "21:50", "Time corrected: 21:50:00", "Heure corrigée : 21:50:00"},
		{"/reports/waiting/correct-time", "", "23:58:00", "Time corrected: 23:58:00", "Heure corrigée : 23:58:00"},
		{"/reports/unknown/correct-time", "", "23:58:00", "Time corrected: 23:58:00", "Heure corrigée : 23:58:00"},
		{"/add/finish", "4", "23:58:00", "Finish added: 23:58:00 (1:58:00)", "Arrivée ajoutée : 23:58:00 (1:58:00)"},
		{"/add/finish", "1", "23:58:00", "Finish added: 23:58:00", "Arrivée ajoutée : 23:58:00"},
		{"/add/finish", "98", "23:58:00", "Finish added: 23:58:00", "Arrivée ajoutée : 23:58:00"},
	} {
		for lang, want := range map[string]string{"en": test.en, "fr": test.fr} {
			id := strings.Split(test.path, "/")[2]
			form := url.Values{"number": {test.number}, "time": {test.time}, "version": {currentReport(deps, id).Version}}
			if code, answer := fetch(t, router, test.path+"?lang="+lang, form); code != http.StatusOK || answer.Done != want {
				t.Errorf("%s of %q at %s answered %d %+v, want %q", test.path, test.number, test.time, code, answer, want)
			}
		}
	}
}

func TestARoundsStartCorrectedToBeforeMidnightIsTheEveningBefore(t *testing.T) {
	start := time.Date(2026, 12, 21, 0, 2, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return start })
	setupContest(t, deps)
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	assertRedirect(t, post(t, server.NewLocalhostRouter(deps), "/rounds/r1/start-correction", url.Values{"time": {"23:58:00"}}), "/")
	if got := deps.Contests.Current().State().Rounds[0].Start(); !got.Equal(start.Add(-4 * time.Minute)) {
		t.Errorf("start corrected to %s", got)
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
