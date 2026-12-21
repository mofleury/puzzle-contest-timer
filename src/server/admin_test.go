package server_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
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
	req := httptest.NewRequest(http.MethodPost, "/setup/teams/import", &body)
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
	if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "error=") {
		t.Fatalf("status %d, location %q, want a redirect with an error", res.Code, res.Header().Get("Location"))
	}
	assertPage(t, get(t, router, res.Header().Get("Location")), http.StatusOK, wantMessage)
}

// setupContest is Puzzle day with rounds r1, Solo (500 pieces, 90 min), and r2, Duo (1000 pieces, 120 min), and no team.
func setupContest(t *testing.T, deps server.Deps) {
	t.Helper()
	apptest.SetSetup(t, deps, contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day", Date: "2026-12-20"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200},
		},
	})
}

// addTeam adds a team to the setup, its members found or added by name.
func addTeam(t *testing.T, deps server.Deps, number int, roundID string, members ...string) {
	t.Helper()
	change := func(setup contest.Setup) (contest.Setup, error) {
		return setup.WithTeam(number, roundID, members...), nil
	}
	if _, err := deps.Store.ChangeSetup(change); err != nil {
		t.Fatal(err)
	}
}

// teamsOf describes each team as "number round: name [members]".
func teamsOf(deps server.Deps) []string {
	var teams []string
	for _, team := range deps.Store.State().Teams {
		teams = append(teams, fmt.Sprintf("%d %s: %s %q", team.Number, team.RoundID, team.Name, team.Members))
	}
	return teams
}

func assertTeams(t *testing.T, deps server.Deps, want ...string) {
	t.Helper()
	if got := teamsOf(deps); !slices.Equal(got, want) {
		t.Errorf("teams\n got %q\nwant %q", got, want)
	}
}

func TestSetupFormsAreOnTheLocalhostRouterOnly(t *testing.T) {
	deps := newDeps(t)
	for _, router := range []http.Handler{server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		for _, path := range []string{"/setup/contest", "/setup/rounds", "/setup/rounds/r1", "/setup/rounds/r1/delete", "/setup/teams",
			"/setup/teams/1/delete", "/setup/teams/import", "/setup/participants", "/setup/participants/p1", "/setup/participants/p1/delete",
			"/setup/undo", "/rounds/r1/start", "/rounds/r1/start-correction"} {
			if res := post(t, router, path, url.Values{}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s answered %d", path, res.Code)
			}
		}
		for _, path := range []string{"/badges", "/setup", "/setup/teams", "/setup/participants", "/setup/import", "/setup/badges"} {
			if res := get(t, router, path); res.Code != http.StatusNotFound {
				t.Errorf("GET %s answered %d", path, res.Code)
			}
		}
	}
}

func TestImportAssignsAutomaticNumbersInFileOrder(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 2, "r1", "Existing")

	res := postCSV(t, router, "\xef\xbb\xbfround,names,number\nsolo,\"Anna, Paul\",\nDUO,Zoé,5\nSolo,Max,\n\n")
	assertRedirect(t, res, "/setup/import?undo=1")
	assertTeams(t, deps,
		`2 r1: Existing ["Existing"]`, `101 r1: Anna, Paul ["Anna" "Paul"]`, `5 r2: Zoé ["Zoé"]`, `102 r1: Max ["Max"]`)
	assertPage(t, get(t, router, "/setup/import?undo=1"), http.StatusOK, "Teams imported: 3.", "Undo")
}

func TestImportReadsASemicolonFile(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, postCSV(t, router, "number;names;round\r\n7;Anna, Paul;Solo\r\n;Zoé;Duo\r\n"), "/setup/import?undo=1")
	assertTeams(t, deps, `7 r1: Anna, Paul ["Anna" "Paul"]`, `201 r2: Zoé ["Zoé"]`)
}

func TestImportRefusesTheWholeFileAndNamesTheLine(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 4, "r1", "Existing")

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
	assertRefused(t, router, post(t, router, "/setup/teams/import", url.Values{}), "The file could not be read.")
}

func TestBadgesTabShowsNumberNameAndRoundInNumberOrder(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/badges")
	if res.Code != http.StatusFound || res.Header().Get("Location") != "/setup/badges" {
		t.Errorf("/badges answered %d to %q", res.Code, res.Header().Get("Location"))
	}

	setupContest(t, deps)
	assertPage(t, get(t, router, "/setup/badges"), http.StatusOK, "No team yet.")
	addTeam(t, deps, 12, "r2", "Zoé")
	addTeam(t, deps, 3, "r1", "Anna <b>", "Luc")
	res = get(t, router, "/setup/badges")
	assertPage(t, res, http.StatusOK, `<p class="badge-number">3</p>`, `<p class="badge-number">12</p>`, "Anna &lt;b&gt;, Luc",
		`<p class="badge-round">`, "Print the badges (2)", "Two badges per A4 page.")
	body := res.Body.String()
	if strings.Index(body, ">3<") > strings.Index(body, ">12<") {
		t.Errorf("badges not in number order:\n%s", pageInfo(t, body))
	}
	assertPage(t, get(t, router, "/static/style.css"), http.StatusOK, "@media print")
}

func TestTeamPanelOffersToPrintItsBadgeButNotForANewTeam(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 3, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/setup/teams?team=3"), http.StatusOK, "Print this badge", `class="badges badge-single"`)
	res := get(t, router, "/setup/teams?team=new")
	if strings.Contains(res.Body.String(), "Print this badge") {
		t.Errorf("a new team offers to print its badge")
	}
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
	assertPage(t, get(t, router, "/"), http.StatusOK, "left · started at ", "Correct the start time", `href="#ranking-r1"`)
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
