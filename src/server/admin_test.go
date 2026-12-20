package server_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func post(t *testing.T, router http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func postCSV(t *testing.T, router http.Handler, content string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("csv", "teams.csv")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(content))
	writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/teams/import", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func assertRedirect(t *testing.T, res *httptest.ResponseRecorder, want string) {
	t.Helper()
	if res.Code != http.StatusSeeOther || res.Header().Get("Location") != want {
		t.Fatalf("status %d, location %q, want 303 to %q", res.Code, res.Header().Get("Location"), want)
	}
}

func assertRefused(t *testing.T, router http.Handler, res *httptest.ResponseRecorder, wantMessage string) {
	t.Helper()
	if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "?error=") {
		t.Fatalf("status %d, location %q, want a redirect with an error", res.Code, res.Header().Get("Location"))
	}
	assertPage(t, get(t, router, res.Header().Get("Location")), http.StatusOK, wantMessage)
}

func setupContest(t *testing.T, deps server.Deps) {
	t.Helper()
	record(t, deps,
		contest.ContestCreated{Name: "Puzzle day", Date: "2026-12-20"},
		contest.RoundAdded{RoundID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
		contest.RoundAdded{RoundID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200},
	)
}

func teamsOf(deps server.Deps) []contest.Team { return deps.Store.State().Teams }

func TestSetupFormsAreOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/contest", "/rounds", "/teams", "/teams/import", "/rounds/r1/start", "/rounds/r1/start-correction"} {
			if res := post(t, router, path, url.Values{}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s answered %d", path, res.Code)
			}
		}
		if res := get(t, router, "/badges"); res.Code != http.StatusNotFound {
			t.Errorf("badges answered %d", res.Code)
		}
	}
}

func TestCreateContestThenRound(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/contest", url.Values{"name": {"Puzzle day"}, "date": {"2026-12-20"}}), "/setup")
	assertRedirect(t, post(t, router, "/rounds", url.Values{"name": {"Solo"}, "piece_total": {"500"}, "time_limit_minutes": {"90"}}), "/setup")
	assertRedirect(t, post(t, router, "/rounds", url.Values{"name": {"Duo"}, "piece_total": {"1000"}, "time_limit_minutes": {"120"}}), "/setup")

	state := deps.Store.State()
	if state.Contest.Name != "Puzzle day" || len(state.Rounds) != 2 || state.Rounds[0].ID != "r1" || state.Rounds[1].ID != "r2" {
		t.Fatalf("state %+v", state)
	}
	if state.Rounds[0].TimeLimit != 90*time.Minute || state.Rounds[0].PieceTotal != 500 {
		t.Errorf("round %+v", state.Rounds[0])
	}
	assertPage(t, get(t, router, "/setup"), http.StatusOK, "Puzzle day, 2026-12-20", "Solo", "500 pieces, time limit 90 min")
	assertPage(t, get(t, router, "/setup", "Accept-Language", "fr"), http.StatusOK, "500 pièces, temps limite 90 min")
	assertPage(t, get(t, router, "/"), http.StatusOK, "Puzzle day, 2026-12-20", "Solo", "Start the round")
	assertPage(t, get(t, router, "/", "Accept-Language", "fr"), http.StatusOK, "Démarrer la manche")
}

func TestFormMistakesAreShownOnTheAdminPage(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)

	assertRefused(t, router, post(t, router, "/rounds", url.Values{"name": {"Solo"}, "piece_total": {"5"}, "time_limit_minutes": {"5"}}), "Create the contest first.")
	assertRefused(t, router, post(t, router, "/contest", url.Values{"name": {""}, "date": {"2026-12-20"}}), "Enter a contest name.")
	assertRefused(t, router, post(t, router, "/contest", url.Values{"name": {"A"}, "date": {"soon"}}), "Enter a valid date.")
	setupContest(t, deps)
	assertRefused(t, router, post(t, router, "/contest", url.Values{"name": {"B"}, "date": {"2026-12-21"}}), "The contest already exists.")
	assertRefused(t, router, post(t, router, "/rounds", url.Values{"name": {"solo"}, "piece_total": {"5"}, "time_limit_minutes": {"5"}}), "A round with this name already exists.")
	assertRefused(t, router, post(t, router, "/rounds", url.Values{"name": {"Trio"}, "piece_total": {"x"}, "time_limit_minutes": {"5"}}), "The number of pieces")
	assertRefused(t, router, post(t, router, "/rounds", url.Values{"name": {"Trio"}, "piece_total": {"5"}, "time_limit_minutes": {"0"}}), "The time limit")
	assertRefused(t, router, post(t, router, "/teams", url.Values{"names": {"Anna"}, "round_id": {"r9"}}), "Choose an existing round.")
	assertPage(t, get(t, router, "/setup?error=team_names", "Accept-Language", "fr"), http.StatusOK, "Saisissez les noms de l")
	assertPage(t, get(t, router, "/setup?error=unknown_code"), http.StatusOK)
}

func TestAddTeamAssignsTheSmallestUnusedNumberAndWorksAfterTheStart(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	record(t, deps, contest.TeamAdded{Number: 1, Names: "Anna", RoundID: "r1"}, contest.TeamAdded{Number: 3, Names: "Paul", RoundID: "r1"}, contest.RoundStarted{RoundID: "r1"})

	assertRedirect(t, post(t, router, "/teams", url.Values{"names": {"Zoé, Léa"}, "round_id": {"r1"}}), "/setup")
	assertRedirect(t, post(t, router, "/teams", url.Values{"names": {"Max"}, "round_id": {"r2"}, "number": {"10"}}), "/setup")

	want := []contest.Team{
		{Number: 1, Names: "Anna", RoundID: "r1"}, {Number: 3, Names: "Paul", RoundID: "r1"},
		{Number: 2, Names: "Zoé, Léa", RoundID: "r1"}, {Number: 10, Names: "Max", RoundID: "r2"},
	}
	if got := teamsOf(deps); len(got) != len(want) || got[2] != want[2] || got[3] != want[3] {
		t.Fatalf("teams %+v", got)
	}
	assertRefused(t, router, post(t, router, "/teams", url.Values{"names": {"Dup"}, "round_id": {"r1"}, "number": {"3"}}), "This number is already used")
	assertRefused(t, router, post(t, router, "/teams", url.Values{"names": {"Neg"}, "round_id": {"r1"}, "number": {"-2"}}), "The number must be")
	assertRefused(t, router, post(t, router, "/teams", url.Values{"names": {" "}, "round_id": {"r1"}}), "Enter the team")
	if len(teamsOf(deps)) != 4 {
		t.Errorf("refused teams were added: %+v", teamsOf(deps))
	}
}

func TestImportAssignsNumbersInFileOrder(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	record(t, deps, contest.TeamAdded{Number: 2, Names: "Existing", RoundID: "r1"})

	res := postCSV(t, router, "\xef\xbb\xbfround,names,number\nsolo,\"Anna, Paul\",\nDUO,Zoé,5\nSolo,Max,\n\n")
	assertRedirect(t, res, "/setup")
	want := []contest.Team{
		{Number: 2, Names: "Existing", RoundID: "r1"},
		{Number: 1, Names: "Anna, Paul", RoundID: "r1"},
		{Number: 5, Names: "Zoé", RoundID: "r2"},
		{Number: 3, Names: "Max", RoundID: "r1"},
	}
	got := teamsOf(deps)
	if len(got) != len(want) {
		t.Fatalf("teams %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("team %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestImportReadsASemicolonFile(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, postCSV(t, router, "number;names;round\r\n7;Anna, Paul;Solo\r\n;Zoé;Duo\r\n"), "/setup")
	got := teamsOf(deps)
	if len(got) != 2 || got[0] != (contest.Team{Number: 7, Names: "Anna, Paul", RoundID: "r1"}) || got[1] != (contest.Team{Number: 1, Names: "Zoé", RoundID: "r2"}) {
		t.Fatalf("teams %+v", got)
	}
}

func TestImportRefusesTheWholeFileAndNamesTheLine(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	record(t, deps, contest.TeamAdded{Number: 4, Names: "Existing", RoundID: "r1"})

	for name, test := range map[string]struct{ file, message string }{
		"number used by an existing team": {"number,names,round\n1,Ok,Solo\n4,Dup,Solo\n", "Line 3: number 4 is already used."},
		"duplicate within the file":       {"number,names,round\n8,Ok,Solo\n8,Dup,Duo\n", "Line 3: number 8 is already used."},
		"unknown round":                   {"number,names,round\n1,Ok,Solo\n,Lost,Trio\n", "Line 3: unknown round &#34;Trio&#34;."},
		"non-numeric number":              {"number,names,round\nabc,Ok,Solo\n", "Line 2: the number must be a whole number above 0."},
		"missing names":                   {"number,names,round\n1,Ok,Solo\n9,  ,Solo\n", "Line 3: the names are empty."},
		"missing column":                  {"number,names\n1,Ok\n", "The first line must name the columns"},
		"no team":                         {"number,names,round\n", "The file has no team."},
	} {
		res := postCSV(t, router, test.file)
		t.Run(name, func(t *testing.T) { assertRefused(t, router, res, test.message) })
	}
	if len(teamsOf(deps)) != 1 {
		t.Errorf("a refused file added teams: %+v", teamsOf(deps))
	}
	res := postCSV(t, router, "number,names,round\n,Ok,Trio\n")
	assertPage(t, get(t, router, res.Header().Get("Location"), "Accept-Language", "fr"), http.StatusOK, "Ligne 2 : manche inconnue « Trio »")
}

func TestImportWithoutAFileIsRefusedNotAnError(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertRefused(t, router, post(t, router, "/teams/import", url.Values{}), "The file could not be read.")
}

func TestBadgePageListsOneNumberPerTeamInNumberOrder(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/badges"), http.StatusOK, "No team yet.")

	setupContest(t, deps)
	record(t, deps,
		contest.TeamAdded{Number: 12, Names: "Zoé", RoundID: "r2"},
		contest.TeamAdded{Number: 3, Names: "Anna <b>", RoundID: "r1"},
	)
	res := get(t, router, "/badges")
	assertPage(t, res, http.StatusOK, `<p class="badge-number">3</p>`, `<p class="badge-number">12</p>`, "Anna &lt;b&gt;")
	body := res.Body.String()
	if strings.Index(body, ">3<") > strings.Index(body, ">12<") {
		t.Errorf("badges not in number order:\n%s", body)
	}
	assertPage(t, get(t, router, "/static/style.css"), http.StatusOK, "@media print")
}

func TestStartLogsTheLaptopTimeAndASecondStartChangesNothing(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	before := time.Now()
	assertRedirect(t, post(t, router, "/rounds/r1/start", url.Values{}), "/")
	started := deps.Store.State().Rounds[0].StartedAt
	if started.Before(before) || started.After(time.Now()) {
		t.Errorf("start %v not stamped by the laptop clock", started)
	}
	if !deps.Store.State().Rounds[1].StartedAt.IsZero() {
		t.Error("the other round started")
	}
	assertRedirect(t, post(t, router, "/rounds/r1/start", url.Values{}), "/")
	if !deps.Store.State().Rounds[0].StartedAt.Equal(started) {
		t.Error("a second Start moved the start")
	}
	assertRefused(t, router, post(t, router, "/rounds/r9/start", url.Values{}), "This round does not exist.")
	assertPage(t, get(t, router, "/"), http.StatusOK, "Started at ", "Correct the start time")
}

func TestStartCorrectionSetsTheTimeOfDayOnTheStartDate(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertRefused(t, router, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:00:00"}}), "The round has not started yet.")
	assertRedirect(t, post(t, router, "/rounds/r1/start", url.Values{}), "/")
	started := deps.Store.State().Rounds[0].StartedAt

	assertRedirect(t, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:15:30"}, "note": {"pressed late"}}), "/")
	round := deps.Store.State().Rounds[0]
	year, month, day := started.Date()
	if want := time.Date(year, month, day, 9, 15, 30, 0, started.Location()); !round.StartedAt.Equal(want) {
		t.Errorf("start %v, want %v", round.StartedAt, want)
	}
	if !round.StartCorrected || round.StartNote != "pressed late" {
		t.Errorf("round %+v", round)
	}
	assertPage(t, get(t, router, "/"), http.StatusOK, "09:15:30", "Start corrected.", "pressed late")

	assertRedirect(t, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:20"}}), "/")
	if got := deps.Store.State().Rounds[0].StartedAt; got.Hour() != 9 || got.Minute() != 20 {
		t.Errorf("start %v", got)
	}
	assertRefused(t, router, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"late"}}), "Enter the time as HH:MM:SS.")
}
