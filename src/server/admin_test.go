package server_test

import (
	"bytes"
	"fmt"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// post sends a form as a page of the open contest does.
func post(t *testing.T, router http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return postAsSent(t, router, path, ofOpenContest(t, router, form))
}

var openContestID = regexp.MustCompile(`data-open-contest="([^"]*)"`)

// ofOpenContest adds the open contest's ID to a form that names none; only the localhost router tells it.
func ofOpenContest(t *testing.T, router http.Handler, form url.Values) url.Values {
	t.Helper()
	id := openContestID.FindStringSubmatch(get(t, router, "/header/status").Body.String())
	if form.Has("contest") || id == nil {
		return form
	}
	named := url.Values{"contest": {id[1]}}
	maps.Copy(named, form)
	return named
}

func postAsSent(t *testing.T, router http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func postCSV(t *testing.T, router http.Handler, content string) *httptest.ResponseRecorder {
	t.Helper()
	return postCSVTo(t, router, "/setup/import", content)
}

func postCSVTo(t *testing.T, router http.Handler, path, content string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if id := ofOpenContest(t, router, url.Values{}).Get("contest"); id != "" {
		writer.WriteField("contest", id)
	}
	part, err := writer.CreateFormFile("csv", "teams.csv")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte(content))
	writer.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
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
		Contest: contest.Contest{Name: "Puzzle day"},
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
		return contesttest.WithTeam(setup, number, roundID, members...), nil
	}
	if _, err := deps.Contests.Current().ChangeSetup(change); err != nil {
		t.Fatal(err)
	}
}

// teamsOf describes each team as "number round: name [members]".
func teamsOf(deps server.Deps) []string {
	var teams []string
	for _, team := range deps.Contests.Current().State().Teams {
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
			"/setup/teams/1/delete", "/setup/import", "/setup/import/confirm", "/setup/import-rounds", "/setup/import-rounds/confirm", "/setup/participants", "/setup/participants/p1", "/setup/participants/p1/delete",
			"/setup/undo", "/rounds/start", "/rounds/r1/start-correction"} {
			if res := post(t, router, path, url.Values{}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s answered %d", path, res.Code)
			}
		}
		for _, path := range []string{"/badges", "/setup", "/setup/teams", "/setup/participants", "/setup/import", "/setup/export.csv", "/setup/export-rounds.csv", "/setup/badges"} {
			if res := get(t, router, path); res.Code != http.StatusNotFound {
				t.Errorf("GET %s answered %d", path, res.Code)
			}
		}
	}
}

func confirmImport(t *testing.T, router http.Handler, content string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, router, "/setup/import/confirm", url.Values{"csv": {content}})
}

func TestImportPreviewSavesNothingAndConfirmAssignsNumbersInFileOrder(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 102, "r1", "Existing")
	file := "\xef\xbb\xbfround,participant,team name\nsolo,Anna,\nSolo,Paul,\nDUO,Zoé,\nSolo,Existing,\n\n"

	assertPage(t, postCSV(t, router, file), http.StatusOK, "Teams added: 3", "Confirm the import", "Anna", "Zoé")
	assertTeams(t, deps, `102 r1: Existing ["Existing"]`)

	assertRedirect(t, confirmImport(t, router, file), "/setup/import?undo=1")
	assertTeams(t, deps, `102 r1: Existing ["Existing"]`, `101 r1: Anna ["Anna"]`, `103 r1: Paul ["Paul"]`, `201 r2: Zoé ["Zoé"]`)
	assertPage(t, get(t, router, "/setup/import?undo=1"), http.StatusOK, "Import done: 3 added, 0 changed, 0 removed.", "Undo")
}

func TestImportReadsASemicolonFileGroupsRowsByTeamNameAndIgnoresANumberColumn(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, confirmImport(t, router, "number;round;team name;participant\r\n7;Solo;;Anna\r\n;Duo;Twins;Zoé\r\n;Duo;twins;Max\r\n"), "/setup/import?undo=1")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `201 r2: Twins ["Zoé" "Max"]`)
}

func TestImportPreviewListsChangesAndRefusedLines(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 4, "r1", "Existing")
	addTeam(t, deps, 201, "r2", "Léa", "Marc")
	const kept = "round,team name,participant\nSolo,,Existing\nDuo,\"Léa, Marc\",Léa\n"

	assertPage(t, postCSV(t, router, kept+"Duo,\"Léa, Marc\",Other\n"), http.StatusOK, "Teams changed: 1", "Participants created: 1",
		"Participants removed, in no team any more: 1", "<li>Marc</li>")
	assertPage(t, postCSV(t, router, kept+"Duo,\"Léa, Marc\",Marc\n"), http.StatusOK, "No change: the file matches the setup.")
	assertPage(t, postCSV(t, router, "round,team name,participant\n"), http.StatusOK, "The file has no team.", "Nothing is imported.")
	assertPage(t, postCSV(t, router, "round,team name,participant\nSolo,,Ok\nTrio,,Lost\n"), http.StatusOK, "<li>Line 3: the round &#34;Trio&#34; does not exist.</li>", "Nothing is imported.")
	res := postCSV(t, router, "round,team name,participant\nTrio,,Lost\n")
	if strings.Contains(res.Body.String(), "Confirm the import") {
		t.Error("a refused file offers to confirm")
	}

	for name, test := range map[string]struct{ file, message string }{
		"missing column":  {"round,participant\nSolo,Ok\n", "The first line must hold the titles"},
		"the old columns": {"number,names,round\n1,Ok,Solo\n", "The first line must hold the titles"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPage(t, postCSV(t, router, test.file), http.StatusOK, test.message)
		})
	}
	if len(teamsOf(deps)) != 2 {
		t.Errorf("a preview changed the teams: %+v", teamsOf(deps))
	}
}

func TestConfirmingARefusedFileSavesNothingAndSaysWhy(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 4, "r1", "Existing")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})

	assertRefused(t, router, confirmImport(t, router, "round,team name,participant\nDuo,,Zoé\n"), "Team 4 (Existing, round Solo) is missing from the file")
	assertRefused(t, router, confirmImport(t, router, "round,team name,participant\nSolo,,Existing\nTrio,,Zoé\n"), "Line 3: the round &#34;Trio&#34; does not exist.")
	assertTeams(t, deps, `4 r1: Existing ["Existing"]`)
}

func TestImportWithoutAFileIsRefusedNotAnError(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, post(t, router, "/setup/import", url.Values{}), http.StatusOK, "The file cannot be read.")
}

func TestExportGivesTheTeamsOneRowPerParticipantOrOnlyTheHeaders(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/setup/export.csv")
	if want := "\xef\xbb\xbfround;team name;participant\r\n"; res.Body.String() != want || !strings.Contains(res.Header().Get("Content-Disposition"), `filename="teams.csv"`) {
		t.Errorf("empty export %q", res.Body)
	}
	addTeam(t, deps, 201, "r2", "Léa", "Marc")
	addTeam(t, deps, 101, "r1", "Anna")
	want := "\xef\xbb\xbfround;team name;participant\r\nSolo;;Anna\r\nDuo;Léa, Marc;Léa\r\nDuo;Léa, Marc;Marc\r\n"
	if got := get(t, router, "/setup/export.csv").Body.String(); got != want {
		t.Errorf("export %q", got)
	}
	assertPage(t, postCSV(t, router, want), http.StatusOK, "No change: the file matches the setup.")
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
		`<p class="badge-round">`, "Print the badges (2)", "Plain A4 paper to cut, 8 per page", "Label sheet 3652: 70 × 42.3 mm, 21 per page")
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
	assertPage(t, get(t, router, "/setup/teams?team=3"), http.StatusOK, "Print this badge", `class="badge-sheets badge-single"`)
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
	assertRedirect(t, post(t, router, "/rounds/start", startForm(deps, "r1", "Solo")), "/")
	started := deps.Contests.Current().State().Rounds[0].StartedAt
	if started.Before(before) || started.After(time.Now()) {
		t.Errorf("start %v not stamped by the laptop clock", started)
	}
	if !deps.Contests.Current().State().Rounds[1].StartedAt.IsZero() {
		t.Error("the other round started")
	}
	assertRefused(t, router, post(t, router, "/rounds/start", startForm(deps, "r1", "Solo")), "This action did not start: “Solo” (already started at "+started.Format(time.TimeOnly)+").")
	if !deps.Contests.Current().State().Rounds[0].StartedAt.Equal(started) {
		t.Error("a second Start moved the start")
	}
	assertRefused(t, router, post(t, router, "/rounds/start", startForm(deps, "r9", "Trio")), "This action did not start: “Trio” (no longer in the contest).")
	assertPage(t, get(t, router, "/"), http.StatusOK, "left · started at ", "Correct the start time", `href="#ranking-r1"`)
}

func TestStartCorrectionSetsTheTimeOfDayOnTheStartDate(t *testing.T) {
	deps := apptest.NewDepsAt(t, func() time.Time { return time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local) })
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertRefused(t, router, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:00:00"}}), "The round has not started yet.")
	assertRedirect(t, post(t, router, "/rounds/start", startForm(deps, "r1", "Solo")), "/")
	started := deps.Contests.Current().State().Rounds[0].StartedAt

	assertRedirect(t, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:15:30"}, "note": {"pressed late"}}), "/")
	round := deps.Contests.Current().State().Rounds[0]
	year, month, day := started.Date()
	if want := time.Date(year, month, day, 9, 15, 30, 0, started.Location()); !round.StartedAt.Equal(want) {
		t.Errorf("start %v, want %v", round.StartedAt, want)
	}
	if !round.StartCorrected || round.StartNote != "pressed late" {
		t.Errorf("round %+v", round)
	}
	assertPage(t, get(t, router, "/"), http.StatusOK, "09:15:30", "Start corrected.", "pressed late")

	assertRedirect(t, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"09:20"}}), "/")
	if got := deps.Contests.Current().State().Rounds[0].StartedAt; got.Hour() != 9 || got.Minute() != 20 {
		t.Errorf("start %v", got)
	}
	assertRefused(t, router, post(t, router, "/rounds/r1/start-correction", url.Values{"time": {"late"}}), "Enter the time as HH:MM:SS.")
}
