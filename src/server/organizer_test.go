package server_test

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// liveContest starts round r1 (limit 90 min) at 09:00 yesterday, so every time of the scenarios is past and on one day with teams 1 to 3; round r2 has team 4.
func liveContest(t *testing.T, deps server.Deps) time.Time {
	t.Helper()
	setupContest(t, deps)
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day()-1, 9, 0, 0, 0, now.Location())
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 2, "r1", "Paul")
	addTeam(t, deps, 3, "r1", "Zoé")
	addTeam(t, deps, 4, "r2", "Duo team")
	record(t, deps,
		contest.RoundStarted{RoundID: "r1"},
		contest.RoundStartCorrected{RoundID: "r1", StartedAt: start},
	)
	return start
}

func openFlags(deps server.Deps) map[string]string {
	codes := map[string]string{}
	for id, f := range contest.FlagByReport(deps.Contests.Current().State()) {
		codes[id] = f.Code
	}
	return codes
}

func lastEvent(deps server.Deps) contest.Event {
	events := deps.Contests.Current().Events()
	return events[len(events)-1]
}

// withMadeID gives a wanted correction the ID that the server made for the logged one, which must have one.
func withMadeID(want, logged contest.Payload) contest.Payload {
	switch want := want.(type) {
	case contest.FinishNumberCorrected:
		got, _ := logged.(contest.FinishNumberCorrected)
		want.ID = cmp.Or(got.ID, "an ID made by the server")
		return want
	case contest.FinishTimeCorrected:
		got, _ := logged.(contest.FinishTimeCorrected)
		want.ID = cmp.Or(got.ID, "an ID made by the server")
		return want
	}
	return want
}

func TestTheToDoListOffersTheDecisionsOfEachFlag(t *testing.T) {
	const minute = time.Minute
	finish := func(id string, number int, tapped time.Duration) func(time.Time) contest.Payload {
		return func(start time.Time) contest.Payload {
			return contest.FinishRecorded{FinishID: id, Number: number, TapTime: start.Add(tapped), Judge: "j1"}
		}
	}
	count := func(id string, counted time.Duration) func(time.Time) contest.Payload {
		return func(start time.Time) contest.Payload {
			return contest.CountRecorded{ID: id, Number: 1, Pieces: 100, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(counted)}
		}
	}
	for _, test := range []struct {
		flag    string
		reports []func(start time.Time) contest.Payload
		offered []string
	}{
		{contest.FlagDup, []func(time.Time) contest.Payload{finish("f1", 1, 10*minute), finish("f2", 1, 20*minute)}, []string{"f2/discard", "f1/discard", "f2/correct-number"}},
		{contest.FlagUnknown, []func(time.Time) contest.Payload{finish("f1", 99, 10*minute)}, []string{"f1/discard", "f1/correct-number"}},
		{contest.FlagLate, []func(time.Time) contest.Payload{finish("f1", 1, 100*minute)}, []string{"f1/accept", "f1/discard", "f1/correct-time"}},
		{contest.FlagCounted, []func(time.Time) contest.Payload{count("c1", 100*minute), count("c2", 101*minute)}, []string{"c1/discard", "c2/discard"}},
		{contest.FlagHasFinish, []func(time.Time) contest.Payload{finish("f1", 1, 10*minute), count("c1", 100*minute)}, []string{"c1/discard", "f1/discard"}},
		{contest.FlagEarly, []func(time.Time) contest.Payload{count("c1", 10*minute)}, []string{"c1/accept", "c1/discard"}},
		{contest.FlagBeforeStart, []func(time.Time) contest.Payload{finish("f1", 1, -5*minute)}, []string{"f1/discard", "f1/correct-time"}},
	} {
		t.Run(test.flag, func(t *testing.T) {
			deps := newDeps(t)
			start := liveContest(t, deps)
			for _, report := range test.reports {
				record(t, deps, report(start))
			}
			wanted := []string{"To do: 2"}
			for _, path := range test.offered {
				wanted = append(wanted, `action="/reports/`+path+`"`)
			}
			assertPage(t, get(t, server.NewLocalhostRouter(deps), "/"), http.StatusOK, wanted...)
		})
	}
}

func TestADecisionsFormIsReadWithItsNoteAndAnsweredByARedirect(t *testing.T) {
	deps := newDeps(t)
	lateFinishContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	note := []string{" checked with the judge "}

	assertRedirect(t, post(t, router, "/reports/f1/accept", url.Values{"note": note, "version": {"f1"}}), "/")
	if got := lastEvent(deps).Payload; got != (contest.ReportAccepted{ReportID: "f1", Version: "f1", Note: "checked with the judge"}) {
		t.Errorf("logged %#v", got)
	}
	assertRedirect(t, post(t, router, "/reports/f1/correct-number", url.Values{"note": note, "version": {"f1"}, "number": {" 2 "}}), "/")
	if got, ok := lastEvent(deps).Payload.(contest.FinishNumberCorrected); !ok || got.Corrects != "f1" || got.Number != 2 || got.Note != "checked with the judge" {
		t.Errorf("logged %#v", lastEvent(deps).Payload)
	}
	assertRedirect(t, post(t, router, "/reports/f1/discard", url.Values{"note": note}), "/")
	if got := lastEvent(deps).Payload; got != (contest.FinishDiscarded{FinishID: "f1", Note: "checked with the judge"}) {
		t.Errorf("logged %#v", got)
	}
}

func TestACorrectedTimeIsReadOnTheLaptopsClockWhateverThePhonesZone(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	_, offset := start.Zone()
	for name, tap := range map[string]time.Time{
		"another hour": start.Add(100 * time.Minute).In(time.FixedZone("phone", offset-3600)),
		"another date": start.Add(100 * time.Minute).In(time.FixedZone("phone", offset-12*3600)),
	} {
		t.Run(name, func(t *testing.T) {
			record(t, deps, contest.FinishRecorded{FinishID: name, Number: 1, TapTime: tap, Judge: "j1"})
			form := url.Values{"time": {"10:20:00"}, "version": {name}}
			if code, answer := fetch(t, server.NewLocalhostRouter(deps), "/reports/"+url.PathEscape(name)+"/correct-time", form); code != http.StatusOK {
				t.Fatalf("answered %d %+v", code, answer)
			}
			if got := lastEvent(deps).Payload.(contest.FinishTimeCorrected).Time; !got.Equal(start.Add(80 * time.Minute)) {
				t.Errorf("10:20:00 was recorded as %s", got.Local())
			}
		})
	}
}

func TestLateFinishTimeCorrectionClearsTheFlag(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/reports/f1/correct-time", url.Values{"time": {start.Add(30 * time.Minute).Format(time.TimeOnly)}, "note": {"misread"}, "version": {"f1"}}), "/")
	got, ok := lastEvent(deps).Payload.(contest.FinishTimeCorrected)
	if !ok || got.FinishID != "f1" || got.ID == "" || got.Corrects != "f1" || got.Note != "misread" || !got.Time.Equal(start.Add(30*time.Minute)) {
		t.Errorf("logged %#v", lastEvent(deps).Payload)
	}
	if len(openFlags(deps)) != 0 {
		t.Errorf("flags %v", openFlags(deps))
	}
}

func TestFinishBeforeTheStartIsWordedWithTheStartAndItsCorrections(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(-5 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/rounds/todo")
	assertPage(t, res, http.StatusOK, "Before the start", "Finished before the start ("+start.Format(time.TimeOnly)+")", "out of the ranking",
		`action="/reports/f1/correct-time"`, "Correct the time", `href="#ranking-r1" data-open-details="start-correction-r1"`, "Correct the round&#39;s start",
		"Discard this finish")
	if strings.Contains(res.Body.String(), "Accept this finish") {
		t.Error("a finish before the start can be accepted")
	}
	assertPage(t, get(t, router, "/rounds/todo", "Accept-Language", "fr"), http.StatusOK, "Avant le départ", "Corriger le départ de la manche")

	assertRedirect(t, post(t, router, "/reports/f1/correct-time", url.Values{"time": {start.Add(30 * time.Minute).Format(time.TimeOnly)}, "version": {"f1"}}), "/")
	if len(openFlags(deps)) != 0 {
		t.Errorf("flags after the time correction %v", openFlags(deps))
	}
}

func TestOrganizerCountResolvesCountedAndAddingTheTeamResolvesUnknown(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.CountRecorded{ID: "c1", Number: 1, Pieces: 100, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(100 * time.Minute)},
		contest.CountRecorded{ID: "c2", Number: 1, Pieces: 120, Mode: contest.CountPlaced, Judge: "j2", CountedAt: start.Add(101 * time.Minute)},
		contest.FinishRecorded{FinishID: "f9", Number: 9, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
	)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/"), http.StatusOK, `href="/setup/teams?team=new&amp;number=9"`, `formaction="/add/count"`,
		`<input type="hidden" name="number" value="1">`, "No round")
	assertPage(t, get(t, router, "/setup/teams?team=new&number=9"), http.StatusOK, `id="team-number" name="number" value="9"`)

	assertRedirect(t, post(t, router, "/add/count", url.Values{"number": {"1"}, "pieces": {"130"}, "mode": {"placed"}}), "/")
	addParticipant(t, deps, "Newcomer")
	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"orig": {""}, "member": {participantID(t, deps, "Newcomer")}, "round_id": {"r1"}, "number": {"9"}}), "/setup/teams?team=9&undo=1")
	for id, code := range openFlags(deps) {
		t.Errorf("flag %s on %s still open", code, id)
	}
}

func TestAddByHandLogsAFinishAndACountWithServerMadeIDs(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/add/finish", url.Values{"number": {"2"}, "time": {"09:31:15"}, "note": {"judge phone died"}}), "/")
	added, ok := lastEvent(deps).Payload.(contest.FinishAdded)
	if !ok || added.FinishID == "" || added.Number != 2 || added.Note != "judge phone died" ||
		!added.Time.Equal(start.Add(31*time.Minute+15*time.Second)) {
		t.Errorf("logged %#v", lastEvent(deps).Payload)
	}
	assertRedirect(t, post(t, router, "/add/finish", url.Values{"number": {"2"}, "time": {"09:40:00"}}), "/")
	if again := lastEvent(deps).Payload.(contest.FinishAdded); again.FinishID == added.FinishID {
		t.Error("two added finishes share an ID")
	}

	assertRedirect(t, post(t, router, "/add/count", url.Values{"number": {"3"}, "pieces": {"150"}, "mode": {"remaining"}, "note": {"counted by me"}}), "/")
	count, ok := lastEvent(deps).Payload.(contest.CountAdded)
	if !ok || count.ID == "" || count.Number != 3 || count.Pieces != 150 || count.Mode != contest.CountRemaining || count.Note != "counted by me" {
		t.Errorf("logged %#v", lastEvent(deps).Payload)
	}
	assertPage(t, get(t, router, "/log"), http.StatusOK, "Finish added", "Count added")

	back := "/log?round=r1&only=3"
	assertRedirect(t, post(t, router, "/add/finish", url.Values{"number": {"3"}, "time": {"09:50:00"}, "back": {back}}), back)
	assertRedirect(t, post(t, router, "/add/count", url.Values{"number": {"3"}, "pieces": {"1"}, "mode": {"placed"}, "back": {"//elsewhere"}}), "/")
}

func TestOrganizerFormMistakesAreShownTranslatedNotAsErrors(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "c1", Number: 2, Pieces: 5, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start.Add(100 * time.Minute)},
	)
	router := server.NewLocalhostRouter(deps)
	before := len(deps.Contests.Current().Events())

	assertRefused(t, router, post(t, router, "/reports/nope/discard", nil), "This finish or count does not exist.")
	assertRefused(t, router, post(t, router, "/reports/f1/explode", nil), "This finish or count does not exist.")
	assertRefused(t, router, post(t, router, "/reports/c1/correct-number", url.Values{"number": {"3"}}), "Only a finish has a number or a time to correct.")
	assertRefused(t, router, post(t, router, "/reports/f1/correct-number", url.Values{"number": {"zero"}, "version": {"f1"}}), "Enter the right number")
	assertRefused(t, router, post(t, router, "/reports/f1/correct-time", url.Values{"time": {"late"}, "version": {"f1"}}), "Enter the time as HH:MM:SS.")
	assertRefused(t, router, post(t, router, "/add/finish", url.Values{"number": {"0"}, "time": {"09:00:00"}}), "Enter the number")
	assertRefused(t, router, post(t, router, "/add/finish", url.Values{"number": {"1"}, "time": {"noon"}}), "Enter the time as HH:MM:SS.")
	assertRefused(t, router, post(t, router, "/add/count", url.Values{"number": {"1"}, "pieces": {"-3"}, "mode": {"placed"}}), "Enter the pieces")
	assertRefused(t, router, post(t, router, "/add/count", url.Values{"number": {"1"}, "pieces": {"some"}, "mode": {"placed"}}), "Enter the pieces")
	assertRefused(t, router, post(t, router, "/add/count", url.Values{"number": {"99999999999999999999"}, "pieces": {"3"}, "mode": {"placed"}}), "Enter the number")
	assertRefused(t, router, post(t, router, "/reports/f1/correct-time", url.Values{"at": {"yesterday"}, "version": {"f1"}}), "Enter the time as HH:MM:SS.")
	assertRefused(t, router, post(t, router, "/add/count", url.Values{"number": {"1"}, "pieces": {"3"}, "mode": {"some"}}), "Choose whether the pieces")
	assertPage(t, get(t, router, "/?error=add_mode", "Accept-Language", "fr"), http.StatusOK, "Choisissez si les pièces")
	if after := len(deps.Contests.Current().Events()); after != before {
		t.Errorf("refused forms logged %d events", after-before)
	}
}

func TestToDoListsFlagsWithTheirReasonJudgeAndTime(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"},
	)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/")
	assertPage(t, res, http.StatusOK, "To do: 2", "Solo", "Finish, number 1", "Anna", "judge Judith, at "+start.Add(100*time.Minute).Format(time.TimeOnly),
		"past the time limit (1:30:00)", "Accept this finish", "Correct the time", "Discard this finish", `href="/log?round=r1&amp;number=1&amp;back=/"`,
		`<button type="submit" class="danger">Discard this finish</button>`, `value="`+start.Add(100*time.Minute).Format(time.TimeOnly)+`" placeholder="hh:mm:ss"`)
	if strings.Contains(res.Body.String(), `type="time"`) {
		t.Error("a time field is a browser time widget")
	}
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, "To do: 2")
	assertPage(t, get(t, router, "/rounds/todo", "Accept-Language", "fr"), http.StatusOK, "Accepter cette arrivée", "au-delà du temps limite", "Décider…")
	if got := get(t, router, "/rounds/todo"); strings.Contains(got.Body.String(), "<html") {
		t.Error("the fragment has a layout")
	}

	assertRedirect(t, post(t, router, "/reports/f1/accept", url.Values{"version": {"f1"}}), "/")
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, "To do: 1")
	if strings.Contains(get(t, router, "/rounds/todo").Body.String(), "Finish, number 1") {
		t.Error("the accepted flag is still to do")
	}
	assertPage(t, get(t, router, "/rounds/ranking/r9"), http.StatusNotFound)
}

func TestRankingShowsTheJudgeTapTimeNextToAnAdjustedOrCorrectedTime(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), AdjustedTime: start.Add(9 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: start.Add(40 * time.Minute), Judge: "j1"},
		contest.FinishTimeCorrected{ID: "t1", FinishID: "f3", Corrects: "f3", Time: start.Add(30 * time.Minute)},
	)
	res := get(t, server.NewLocalhostRouter(deps), "/rounds/ranking/r1")
	assertPage(t, res, http.StatusOK, "0:09:00", "judge tap time 0:10:00", "0:30:00", "judge tap time 0:40:00", "0:20:00", `href="/export/r1.csv"`,
		`href="/log?round=r1&amp;number=1&amp;back=/"`)
	if strings.Count(res.Body.String(), "judge tap time") != 2 {
		t.Errorf("the tap time shows for an unchanged time:\n%s", pageInfo(t, res.Body))
	}
	if strings.Contains(res.Body.String(), "/history/") {
		t.Errorf("the ranking links rows to their history:\n%s", pageInfo(t, res.Body))
	}
}

func TestRankingFlagMarkLeadsToItsToDoLine(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"})
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/rounds/ranking/r1"), http.StatusOK, `class="flag-mark" href="#todo-f1"`)
	assertPage(t, get(t, router, "/"), http.StatusOK, `id="todo-f1"`, `id="ranking-r1"`)
}

func TestRestoreGoesBackToTheLocalPathOfTheForm(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps, contest.FinishRecorded{FinishID: "f1", Number: 2, TapTime: start.Add(time.Minute), Judge: "j1"}, contest.FinishDiscarded{FinishID: "f1"})
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/reports/f1/restore", url.Values{"back": {"/log"}}), "/log")
	if _, ok := lastEvent(deps).Payload.(contest.FinishRestored); !ok {
		t.Errorf("logged %#v", lastEvent(deps).Payload)
	}
}

func TestJudgesPanelShowsTheClockGapInRedBeyondOneSecond(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Paul", TokenHash: "h2"},
		contest.JudgeSignedIn{JudgeID: "j3", Name: "Silent", TokenHash: "h3"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), ClockGapMS: 200, Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(11 * time.Minute), ClockGapMS: -1500, Judge: "j1"},
		contest.FinishRecorded{FinishID: "f3", Number: 3, TapTime: start.Add(12 * time.Minute), ClockGapMS: 900, Judge: "j2"},
		contest.CountRecorded{ID: "c1", Number: 3, Pieces: 5, Mode: contest.CountPlaced, Judge: "j2", CountedAt: start},
	)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/judges/part/table")
	body := res.Body.String()
	assertPage(t, res, http.StatusOK, "Judith", "Paul", "Silent", `action="/judges/j1/sign-out"`, "Last message", "Clock gap", "-1.5 s", "&#43;0.9 s", "Nothing yet", "set the phone&#39;s time to automatic")
	if n := strings.Count(body, "clock-gap-bad"); n != 1 || !strings.Contains(body, `<span class="clock-gap clock-gap-bad">-1.5 s</span>`) {
		t.Errorf("%d red gaps, want only -1.5 s:\n%s", n, pageInfo(t, body))
	}
	if !strings.Contains(body, "<td>2</td>") {
		t.Errorf("no report count of 2:\n%s", pageInfo(t, body))
	}
}

func TestJudgesTableCountsWhatTheirJudgeDidNotCancel(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "k1", Number: 3, Pieces: 5, Mode: contest.CountPlaced, Judge: "j1", CountedAt: start},
	)
	router := server.NewLocalhostRouter(deps)
	assertCounted := func(what string, want int) {
		t.Helper()
		body := get(t, router, "/judges/part/table").Body.String()
		if !strings.Contains(body, fmt.Sprintf("<td>%d</td>", want)) {
			t.Errorf("%s: want %d finishes and counts:\n%s", what, want, pageInfo(t, body))
		}
	}
	assertCounted("a finish and a count", 2)

	record(t, deps,
		contest.FinishCancelled{ID: "x1", FinishID: "f1", Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
	)
	assertCounted("the finish fixed", 2)

	record(t, deps, contest.FinishDiscarded{FinishID: "f2"})
	assertCounted("the finish discarded by the organizer", 2)

	record(t, deps, contest.FinishCancelled{ID: "x2", FinishID: "f2", Judge: "j1"})
	assertCounted("the finish cancelled", 1)
}

func TestExportGivesTheRoundAsAnExcelFriendlyCSVAndWarnsAboutOpenFlags(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		contest.FinishRecorded{FinishID: "f1", Number: 2, TapTime: start.Add(10*time.Minute + 5*time.Second), Judge: "j1"},
		contest.CountRecorded{ID: "c1", Number: 1, Pieces: 100, Mode: contest.CountRemaining, Judge: "j1", CountedAt: start.Add(100 * time.Minute)},
		contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
	)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/export/r1.csv")
	if res.Code != http.StatusOK || !strings.HasPrefix(res.Header().Get("Content-Type"), "text/csv") || !strings.Contains(res.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("status %d, headers %v", res.Code, res.Header())
	}
	want := "\xEF\xBB\xBFRound;Rank;Number;Team name;Participants;Time;Pieces placed;Flagged\r\n" +
		"Solo;1;2;;Paul;0:10:05;;yes\r\n" +
		"Solo;2;1;;Anna;;400;\r\n" +
		"Solo;;3;;Zoé;;;\r\n"
	if res.Body.String() != want {
		t.Errorf("csv:\n%q\nwant:\n%q", res.Body.String(), want)
	}
	assertPage(t, get(t, router, "/rounds/ranking/r1"), http.StatusOK, "1 open flag: the file marks the flagged teams.")
	assertPage(t, get(t, router, "/export/r1.csv", "Accept-Language", "fr"), http.StatusOK, "Manche;Rang;Numéro;Nom d'équipe;Participants;Temps;Pièces posées;Alerte", ";oui\r\n")

	record(t, deps, contest.FinishDiscarded{FinishID: "f2"})
	assertPage(t, get(t, router, "/export/r1.csv"), http.StatusOK, "Solo;1;2;;Paul;0:10:05;;\r\n")
	if strings.Contains(get(t, router, "/rounds/ranking/r1").Body.String(), "export-warning") {
		t.Error("the export warns without an open flag")
	}
	assertPage(t, get(t, router, "/export/r9.csv"), http.StatusNotFound)
	assertPage(t, get(t, router, "/export/r1"), http.StatusNotFound)
}

func TestExportNeverBlocksAndNamesTheOpenFlagsOfAManyFlagRound(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	for _, n := range []int{1, 2, 3} {
		record(t, deps, contest.FinishRecorded{FinishID: "late" + string(rune('0'+n)), Number: n, TapTime: start.Add(2 * time.Hour), Judge: "j1"})
	}
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/rounds/ranking/r1"), http.StatusOK, "3 open flags")
	assertPage(t, get(t, router, "/export/r1.csv"), http.StatusOK, "Solo;;1;;Anna;;;yes\r\n")
}

func TestExportOfAllTheResultsHoldsTheStartedRoundsInTheSetupsOrder(t *testing.T) {
	deps := newDeps(t)
	apptest.SetSetup(t, deps, contest.Setup{
		Contest: contest.Contest{Name: "Fête / du \"Puzzle\" 2026"},
		Rounds: []contest.RoundSetup{
			{ID: "r3", Name: "Quatuors", PieceTotal: 1000, TimeLimitSeconds: 7200},
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duos", PieceTotal: 1000, TimeLimitSeconds: 7200},
		},
		Participants: []contest.Participant{{ID: "p1", Name: "Anna"}, {ID: "p2", Name: "Paul"}, {ID: "p3", Name: "Zoé"}},
		Teams: []contest.TeamSetup{
			{Number: 101, RoundID: "r1", MemberIDs: []string{"p1"}},
			{Number: 102, RoundID: "r1", Name: "Paulo", MemberIDs: []string{"p2"}},
			{Number: 201, RoundID: "r2", Name: "Les pièces", MemberIDs: []string{"p1", "p2"}},
			{Number: 301, RoundID: "r3", Name: "Les trois", MemberIDs: []string{"p1", "p2", "p3"}},
		},
	})
	router := server.NewLocalhostRouter(deps)
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	record(t, deps,
		contest.RoundStarted{RoundID: "r1"}, contest.RoundStartCorrected{RoundID: "r1", StartedAt: start},
		contest.RoundStarted{RoundID: "r3"}, contest.RoundStartCorrected{RoundID: "r3", StartedAt: start},
		contest.FinishRecorded{FinishID: "f1", Number: 102, TapTime: start.Add(10 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 102, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f3", Number: 301, TapTime: start.Add(30 * time.Minute), Judge: "j1"},
	)

	res := get(t, router, "/export/results.csv")
	want := "\xEF\xBB\xBFRound;Rank;Number;Team name;Participants;Time;Pieces placed;Flagged\r\n" +
		"Quatuors;1;301;Les trois;Anna, Paul, Zoé;0:30:00;;\r\n" +
		"Solo;1;102;;Paul;0:10:00;;yes\r\n" +
		"Solo;;101;;Anna;;;\r\n"
	if res.Body.String() != want {
		t.Errorf("csv:\n%q\nwant:\n%q", res.Body.String(), want)
	}
	if got := res.Header().Get("Content-Disposition"); got != `attachment; filename="fete-du-puzzle-2026-results.csv"` {
		t.Errorf("disposition %s", got)
	}
	french := get(t, router, "/export/results.csv?lang=fr")
	if got := french.Header().Get("Content-Disposition"); got != `attachment; filename="fete-du-puzzle-2026-resultats.csv"` {
		t.Errorf("French disposition %s", got)
	}
	assertPage(t, french, http.StatusOK, "Manche;Rang;", ";oui\r\n")
}

func TestOrganizerRoutesAreOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	liveContest(t, deps)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/live", "/judges", "/judges/part/table", "/judges/tunnel", "/rounds/todo", "/rounds/cards", "/rounds/ranking/r1", "/export/r1.csv", "/export/results.csv", "/rounds/results-button", "/rounds/results-warning", "/setup"} {
			if res := get(t, router, path); res.Code != http.StatusNotFound {
				t.Errorf("GET %s answered %d", path, res.Code)
			}
		}
		for _, path := range []string{"/reports/f1/discard", "/add/finish", "/add/count", "/rounds/r1/start", "/judges/pin", "/judges/tunnel", "/judges/j1/sign-out"} {
			if res := post(t, router, path, url.Values{}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s answered %d", path, res.Code)
			}
		}
	}
}
