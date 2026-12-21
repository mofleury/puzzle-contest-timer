package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func folders(t *testing.T, deps server.Deps) []string {
	t.Helper()
	entries, err := deps.Contests.List()
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, entry := range entries {
		found = append(found, entry.Folder)
	}
	return found
}

func otherContest(t *testing.T, deps server.Deps, name string) string {
	t.Helper()
	folder, err := deps.Contests.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestCreatingAContestOpensItOnSetupWithItsNameDateAndCodes(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	before := deps.Contests.CurrentFolder()

	assertRedirect(t, post(t, router, "/contests/create", url.Values{"name": {" Practice "}, "date": {"28.02.2027"}}), "/setup?switched=1")

	if deps.Contests.CurrentFolder() == before {
		t.Fatal("the new contest is not open")
	}
	state := deps.Contests.Current().State()
	if state.Contest.Name != "Practice" || state.Contest.Date != "2027-02-28" || state.JudgePin == "" || state.ScreenKey == "" || state.ContestID == "" {
		t.Errorf("state of the new contest: %+v", state)
	}
	assertPage(t, get(t, router, "/setup?switched=1"), http.StatusOK,
		"Practice is open. The judges&#39; QR codes changed (new judge PIN): judges sign in again.", `data-contest-id="`+state.ContestID+`"`)
	if page := get(t, router, "/setup").Body.String(); strings.Contains(page, "QR codes changed") {
		t.Error("the notice shows without a switch")
	}
}

func TestCreatingAContestRefusesAnEmptyNameAndABadDate(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	before := folders(t, deps)

	assertRedirect(t, post(t, router, "/contests/create", url.Values{"name": {"  "}, "date": {"28.02.2027"}, "back": {"/judges?lang=en"}}),
		"/judges?contest_error=contest_name&lang=en")
	assertRedirect(t, post(t, router, "/contests/create", url.Values{"name": {"Practice"}, "date": {"2027-02-28"}, "back": {"/log"}}),
		"/log?contest_error=contest_date")

	if got := folders(t, deps); strings.Join(got, ",") != strings.Join(before, ",") {
		t.Errorf("folders %v, want %v", got, before)
	}
	assertPage(t, get(t, router, "/log?contest_error=contest_date"), http.StatusOK, "Enter the date day first")
}

func TestOpeningAContestSwitchesToIt(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	other := otherContest(t, deps, "Next year")

	assertRedirect(t, post(t, router, "/contests/"+other+"/open", url.Values{}), "/?switched=1")

	if deps.Contests.CurrentFolder() != other {
		t.Errorf("open contest %q, want %q", deps.Contests.CurrentFolder(), other)
	}
	assertPage(t, get(t, router, "/?switched=1"), http.StatusOK, "Unnamed contest is open.")
	assertPage(t, post(t, router, "/contests/nowhere-abcd/open", url.Values{}), http.StatusNotFound)
}

func TestDeletingAContestAsksForItsNameAndRefusesTheOpenOne(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	open := deps.Contests.CurrentFolder()
	other := otherContest(t, deps, "Old")
	entries, _ := deps.Contests.List()
	for _, entry := range entries {
		if entry.Folder == other {
			setName(t, entry.Store, "Old contest")
		}
	}

	assertRedirect(t, post(t, router, "/contests/"+open+"/delete", url.Values{"name": {"Unnamed contest"}, "back": {"/setup"}}), "/setup?contest_error=contest_open")
	assertRedirect(t, post(t, router, "/contests/"+other+"/delete", url.Values{"name": {"Old"}, "back": {"/setup"}}), "/setup?contest_error=contest_wrong_name")
	if len(folders(t, deps)) != 2 {
		t.Fatalf("folders %v after the refusals", folders(t, deps))
	}

	assertRedirect(t, post(t, router, "/contests/"+other+"/delete", url.Values{"name": {" Old contest "}, "back": {"/setup?switched=1&undo=2"}}), "/setup")
	if got := folders(t, deps); len(got) != 1 || got[0] != open {
		t.Errorf("folders %v, want only %q", got, open)
	}
}

func setName(t *testing.T, store *contest.Store, name string) {
	t.Helper()
	_, err := store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		setup.Contest = contest.Contest{Name: name, Date: "2026-03-15"}
		return setup, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheMenuListsTheContestsWithTheRunningBadgeOnlyWhereARoundRuns(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	setupContest(t, deps)
	older := otherContest(t, deps, "Older")
	newer := otherContest(t, deps, "Newer")
	entries, _ := deps.Contests.List()
	for _, entry := range entries {
		switch entry.Folder {
		case older:
			setName(t, entry.Store, "Older contest")
		case newer:
			setName(t, entry.Store, "Newer contest")
			_, err := entry.Store.ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
				setup.Contest.Date = "2027-01-01"
				setup.Rounds = []contest.RoundSetup{{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400}}
				return setup.WithTeam(1, "r1", "Anna"), nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	menu := get(t, router, "/contests/menu?lang=en&back=/judges").Body.String()
	assertPage(t, get(t, router, "/contests/menu?lang=en"), http.StatusOK,
		"Puzzle day", "20.12.2026 · 2 rounds · 0 teams", "01.01.2027 · 1 round · 1 team", "15.03.2026 · 0 rounds · 0 teams",
		`action="/contests/`+newer+`/open"`, `action="/contests/`+older+`/delete"`, `action="/contests/create"`, `data-running="false"`)
	if strings.Contains(menu, `action="/contests/`+deps.Contests.CurrentFolder()+`/open"`) || strings.Contains(menu, `action="/contests/`+deps.Contests.CurrentFolder()+`/delete"`) {
		t.Error("the open contest has an open or delete form")
	}
	if strings.Index(menu, "Puzzle day") > strings.Index(menu, "Newer contest") || strings.Index(menu, "Newer contest") > strings.Index(menu, "Older contest") {
		t.Error("rows are not the open contest, then the newest first")
	}
	if strings.Contains(menu, "Round running") {
		t.Error("a round runs in no contest yet")
	}

	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	menu = get(t, router, "/contests/menu?lang=en").Body.String()
	if strings.Count(menu, "Round running") != 1 || !strings.Contains(menu, `data-running="true"`) {
		t.Errorf("badge count %d, want 1 on the open contest", strings.Count(menu, "Round running"))
	}
}

func TestTheContestMenuRoutesAnswer404OnThePhoneRouters(t *testing.T) {
	deps := newDeps(t)
	other := otherContest(t, deps, "Other")
	for name, router := range map[string]http.Handler{
		"local network": server.NewLocalNetworkRouter(deps),
		"tunnel":        server.NewTunnelRouter(deps),
	} {
		if res := get(t, router, "/contests/menu"); res.Code != http.StatusNotFound {
			t.Errorf("%s router: menu answered %d", name, res.Code)
		}
		for _, path := range []string{"/contests/create", "/contests/" + other + "/open", "/contests/" + other + "/delete"} {
			if res := post(t, router, path, url.Values{"name": {"x"}, "date": {"01.01.2027"}}); res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s router: POST %s answered %d", name, path, res.Code)
			}
		}
	}
	if got := len(folders(t, deps)); got != 2 {
		t.Errorf("%d contests, want 2", got)
	}
}

func TestTheStatusFragmentCarriesTheOpenContestID(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	setupContest(t, deps)
	id := deps.Contests.Current().State().ContestID
	assertPage(t, get(t, router, "/header/status"), http.StatusOK, `data-open-contest="`+id+`"`)
}
