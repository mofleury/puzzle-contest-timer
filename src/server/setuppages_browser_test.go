package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func setupBrowser(t *testing.T, deps server.Deps) (browserPage, string) {
	t.Helper()
	return openPage(t, 1024, 800), apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
}

func toast(text string) string {
	return `document.getElementById("setup-toast").textContent.includes(` + jsString(text) + `)`
}

func jsString(text string) string {
	quoted := []rune{'"'}
	for _, r := range text {
		if r == '"' || r == '\\' {
			quoted = append(quoted, '\\')
		}
		quoted = append(quoted, r)
	}
	return string(append(quoted, '"'))
}

func TestBrowserAddsAParticipantAndWarnsOfATakenName(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addParticipant(t, deps, "Anna Martin")
	p, base := setupBrowser(t, deps)

	p.do(chromedp.Navigate(base+"/setup/participants"), chromedp.WaitVisible("#new-participant-name"),
		chromedp.SendKeys("#new-participant-name", " anna  MARTIN"))
	p.waitFor(`!document.getElementById("name-taken").hidden && document.querySelector("#new-participant button").disabled`)

	p.do(chromedp.SetValue("#new-participant-name", ""), chromedp.SendKeys("#new-participant-name", "Anna Martin (Lyon)"))
	p.waitFor(`document.getElementById("name-taken").hidden && !document.querySelector("#new-participant button").disabled`)
	p.do(chromedp.Click("#new-participant button"))
	p.waitFor(toast("Participant added: Anna Martin (Lyon)."))
	if got := len(deps.Contests.Current().Setup().Participants); got != 2 {
		t.Fatalf("%d participants", got)
	}
	if !eval[bool](p, `document.getElementById("participants-list").textContent.includes("Anna Martin (Lyon)")`) {
		t.Error("the new participant is not listed")
	}
}

func TestBrowserMakesATeamFromParticipantsPickedByName(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Paul Favre")
	addParticipant(t, deps, "Zoé Pittet")
	p, base := setupBrowser(t, deps)

	p.do(chromedp.Navigate(base+"/setup/teams"), chromedp.WaitVisible("#new-team-link"), chromedp.Click("#new-team-link"),
		chromedp.WaitVisible("#team-form"))
	if got := eval[string](p, `document.getElementById("team-number").value`); got != "102" {
		t.Errorf("number %q, want 102", got)
	}
	eval[bool](p, `(() => { const s = document.getElementById("team-round"); s.value = "r2"; s.dispatchEvent(new Event("change")); return true })()`)
	if got := eval[string](p, `document.getElementById("team-number").value`); got != "201" {
		t.Errorf("number %q after choosing Duo, want 201", got)
	}

	p.do(chromedp.SendKeys("#member-search", "pau"))
	p.waitFor(`document.getElementById("member-suggestions").textContent.includes("Paul Favre") && document.getElementById("member-suggestions").textContent.includes("101 · Solo")`)
	p.do(chromedp.Click("#member-suggestions button"))
	p.do(chromedp.SendKeys("#member-search", "zoe"))
	p.waitFor(`document.getElementById("member-suggestions").textContent.includes("no team")`)
	p.do(chromedp.SendKeys("#member-search", "\r"))
	p.do(chromedp.SetValue("#member-search", ""), chromedp.SendKeys("#member-search", "Nobody"))
	p.waitFor(`!document.getElementById("member-no-match").hidden`)
	if got := eval[int](p, `document.querySelectorAll("#team-members .chip").length`); got != 2 {
		t.Fatalf("%d members", got)
	}

	p.do(chromedp.Click(`#team-form button.primary`))
	p.waitFor(toast("Team 201 added."))
	assertTeams(t, deps, `101 r1: Paul Favre ["Paul Favre"]`, `201 r2: Paul Favre, Zoé Pittet ["Paul Favre" "Zoé Pittet"]`)

	p.do(chromedp.Click(`#setup-toast button`))
	p.waitFor(toast("Change undone."))
	assertTeams(t, deps, `101 r1: Paul Favre ["Paul Favre"]`)
}

func TestBrowserShowsWhatAStartedRoundLocksAndSavesFieldsAsTheyAreLeft(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	p, base := setupBrowser(t, deps)

	p.do(chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"))
	if !eval[bool](p, `document.getElementById("team-number").disabled && document.getElementById("team-round").disabled && document.querySelector("#team-form .lock") !== null`) {
		t.Error("the started round's team can change its number or round")
	}

	p.do(chromedp.Navigate(base+"/setup"), chromedp.WaitVisible("#round-r1-name"))
	if !eval[bool](p, `document.getElementById("round-r1-pieces").disabled && document.getElementById("round-r1-minutes").disabled && !document.getElementById("round-r2-pieces").disabled`) {
		t.Error("the started round's pieces or time limit can change")
	}
	p.do(chromedp.SetValue("#round-r1-name", ""), chromedp.SendKeys("#round-r1-name", "Solo final"), chromedp.Focus("#contest-name"))
	p.waitFor(toast("Round Solo final saved."))
	if got := deps.Contests.Current().Setup().Rounds[0].Name; got != "Solo final" {
		t.Errorf("round %q", got)
	}

	p.do(chromedp.SetValue("#contest-date", ""), chromedp.SendKeys("#contest-date", "21.12.2026"), chromedp.Focus("#contest-name"))
	p.waitFor(`document.getElementById("contest-date-long").textContent.includes("Monday 21 December 2026")`)
	if active := eval[string](p, `document.activeElement.id`); active != "contest-name" {
		t.Errorf("focus on %q after the save", active)
	}

	p.do(chromedp.SetValue("#round-r2-name", ""), chromedp.SendKeys("#round-r2-name", "Solo final"), chromedp.Focus("#round-r2-pieces"))
	p.waitFor(`document.getElementById("setup-message").textContent.includes("A round with this name already exists.")`)
	if got := deps.Contests.Current().Setup().Rounds[1].Name; got != "Duo" {
		t.Errorf("refused round name saved: %q", got)
	}
}

func TestBrowserAsksBeforeLeavingATeamWithUnsavedChanges(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addTeam(t, deps, 102, "r1", "Paul")
	p, base := setupBrowser(t, deps)
	dialogShows := `document.getElementById("unsaved-dialog").open && document.getElementById("unsaved-text").textContent === "Team 101 has unsaved changes."`
	otherTeam := `#teams-list tr[data-number="102"] td.num a`

	p.do(chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.Click(otherTeam))
	p.waitFor(`location.search.includes("team=102")`)

	p.do(chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.SendKeys("#team-name", "Les Rapides"),
		chromedp.Click(otherTeam))
	p.waitFor(dialogShows)
	p.do(chromedp.Click(`#unsaved-dialog button[value="keep"]`))
	p.waitFor(`!document.getElementById("unsaved-dialog").open && document.getElementById("team-name").value === "Les Rapides" && location.search.includes("team=101")`)

	p.do(chromedp.Click(`a[href="/setup/participants"]`))
	p.waitFor(dialogShows)
	p.do(chromedp.Click(`#unsaved-dialog button[value="discard"]`))
	p.waitFor(`location.pathname === "/setup/participants"`)
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `102 r1: Paul ["Paul"]`)

	p.do(chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.SendKeys("#team-name", "Les Rapides"),
		chromedp.Click(otherTeam))
	p.waitFor(dialogShows)
	p.do(chromedp.Click(`#unsaved-dialog button[value="save"]`))
	p.waitFor(`location.search.includes("team=102") && document.getElementById("setup-toast").textContent.includes("Team 101 saved.")`)
	assertTeams(t, deps, `101 r1: Les Rapides ["Anna"]`, `102 r1: Paul ["Paul"]`)
}

func TestBrowserImportsACSVThroughPreviewAndConfirmThenUndoes(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	file := filepath.Join(t.TempDir(), "teams.csv")
	content := "number;round;team name;participant\n101;Solo;;Anna\n;Duo;Twins;Zoé\n;Duo;Twins;Max\n;Trio;;Lost\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	p, base := setupBrowser(t, deps)

	p.do(chromedp.Navigate(base+"/setup/import"), chromedp.WaitVisible(`input[name=csv]`),
		chromedp.SetUploadFiles(`input[name=csv]`, []string{file}), chromedp.Click(`form[action="/setup/import"] button`))
	p.waitFor(`document.getElementById("import-refused").textContent.includes("Line 5") && document.getElementById("import-confirm") === null`)

	if err := os.WriteFile(file, []byte(strings.Replace(content, ";Trio;;Lost\n", "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	p.do(chromedp.Navigate(base+"/setup/import"), chromedp.WaitVisible(`input[name=csv]`),
		chromedp.SetUploadFiles(`input[name=csv]`, []string{file}), chromedp.Click(`form[action="/setup/import"] button`))
	p.waitFor(`document.getElementById("import-added").textContent.includes("Twins") && document.getElementById("import-preview").textContent.includes("Teams added: 1")`)
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)

	p.do(chromedp.Click("#import-confirm"))
	p.waitFor(toast("Import done: 1 added, 0 changed, 0 removed."))
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `201 r2: Twins ["Zoé" "Max"]`)

	p.do(chromedp.Click(`#setup-toast button`))
	p.waitFor(toast("Change undone."))
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)
}
