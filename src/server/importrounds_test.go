package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func postRoundsCSV(t *testing.T, router http.Handler, content string) *httptest.ResponseRecorder {
	t.Helper()
	return postCSVTo(t, router, "/setup/import-rounds", content)
}

func confirmRoundsImport(t *testing.T, router http.Handler, content string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, router, "/setup/import-rounds/confirm", url.Values{"csv": {content}})
}

// roundsOf describes each round as "id name pieces seconds".
func roundsOf(deps server.Deps) []string {
	var rounds []string
	for _, round := range deps.Contests.Current().Setup().Rounds {
		rounds = append(rounds, strings.Join([]string{round.ID, round.Name, strconv.Itoa(round.PieceTotal), strconv.Itoa(round.TimeLimitSeconds)}, " "))
	}
	return rounds
}

func assertRounds(t *testing.T, deps server.Deps, want ...string) {
	t.Helper()
	if got := roundsOf(deps); !slices.Equal(got, want) {
		t.Errorf("rounds\n got %q\nwant %q", got, want)
	}
}

func TestRoundsExportThenImportChangesNothing(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	res := get(t, router, "/setup/export-rounds.csv")
	want := "\xef\xbb\xbfround;pieces;time limit (minutes)\r\nSolo;500;90\r\nDuo;1000;120\r\n"
	if res.Body.String() != want || !strings.Contains(res.Header().Get("Content-Disposition"), `filename="rounds.csv"`) {
		t.Errorf("export %q, %q", res.Body, res.Header().Get("Content-Disposition"))
	}
	assertPage(t, postRoundsCSV(t, router, want), http.StatusOK, "No change: the file matches the setup.")
}

func TestRoundsImportStartsAContestFromTwoFiles(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, post(t, router, "/setup/contest", url.Values{"name": {"Puzzle day"}}), http.StatusSeeOther)
	assertPage(t, get(t, router, "/setup/import"), http.StatusOK, "Download the rounds (CSV)", "Import the rounds above first")

	rounds := "round,pieces,time limit (minutes)\nSolo,500,90\nDuo,1000,120\n"
	assertPage(t, postRoundsCSV(t, router, rounds), http.StatusOK, "Rounds added: 2", "Solo · 500 pieces · 90 min", "Confirm the import")
	assertRounds(t, deps)
	assertRedirect(t, confirmRoundsImport(t, router, rounds), "/setup/import?undo=2")
	assertRounds(t, deps, "r1 Solo 500 5400", "r2 Duo 1000 7200")
	assertPage(t, get(t, router, "/setup/import?undo=2"), http.StatusOK, "Rounds imported: 2 added, 0 changed, 0 deleted with 0 teams.")

	assertRedirect(t, confirmImport(t, router, "number,round,team name,participant\n,Solo,,Anna\n,Duo,,Zoé\n"), "/setup/import?undo=3")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `201 r2: Zoé ["Zoé"]`)
}

func TestTheQuickStartDemoFilesImport(t *testing.T) {
	read := func(name string) string {
		data, err := os.ReadFile("../../docs/demo/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, post(t, router, "/setup/contest", url.Values{"name": {"Demo"}}), http.StatusSeeOther)
	assertRedirect(t, confirmRoundsImport(t, router, read("rounds.csv")), "/setup/import?undo=2")
	assertRounds(t, deps, "r1 Solo 500 5400", "r2 Pairs 1000 7200", "r3 Teams 1000 5400")
	assertRedirect(t, confirmImport(t, router, read("teams.csv")), "/setup/import?undo=3")
	if teams := teamsOf(deps); len(teams) != 12 {
		t.Errorf("teams %q, want 12", teams)
	}
}

func TestRoundsImportWarnsAboutTheTeamsItDeletes(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	addTeam(t, deps, 201, "r2", "Léa")
	addTeam(t, deps, 202, "r2", "Marc")
	file := "round;pieces;time limit (minutes)\nSolo;500;90\nTrio;750;100\n"

	assertPage(t, postRoundsCSV(t, router, file), http.StatusOK, "Rounds deleted: 1", "Duo · 1000 pieces · 120 min · Teams: 2",
		"Their teams are deleted with them: 2.", "Confirm the import and delete 2 teams", "Rounds added: 1")
	assertRedirect(t, confirmRoundsImport(t, router, file), "/setup/import?undo=1")
	assertRounds(t, deps, "r1 Solo 500 5400", "r3 Trio 750 6000")
	assertTeams(t, deps)
	assertPage(t, get(t, router, "/setup/import?undo=1"), http.StatusOK, "Rounds imported: 1 added, 0 changed, 1 deleted with 2 teams.")
}

func TestRoundsImportListsEveryRefusedLineAndSavesNothing(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	file := "round;pieces;time limit (minutes)\nSolo;many;90\n;10;10\n"

	res := postRoundsCSV(t, router, file)
	assertPage(t, res, http.StatusOK, "Nothing is imported.", "Line 2: the pieces must be a whole number above 0.",
		"Line 3: the round&#39;s name is missing.", "Round Duo has started: it cannot be deleted.")
	if strings.Contains(res.Body.String(), "Confirm the import") {
		t.Error("a refused file offers to confirm")
	}
	assertPage(t, postRoundsCSV(t, router, "round;pieces\nSolo;500\n"), http.StatusOK,
		"The first line must hold the titles round, pieces, time limit (minutes).")
	assertPage(t, postRoundsCSV(t, router, "round;pieces;time limit (minutes)\n"), http.StatusOK, "The file has no round.")
	assertRefused(t, router, confirmRoundsImport(t, router, "round;pieces;time limit (minutes)\nSolo;500;90\nDuo;1000;60\n"),
		"Line 3: round Duo has started: its pieces and time limit cannot change.")
	assertRounds(t, deps, "r1 Solo 500 5400", "r2 Duo 1000 7200")
}
