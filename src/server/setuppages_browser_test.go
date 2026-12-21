package server_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func setupBrowser(t *testing.T, deps server.Deps) (context.Context, string) {
	t.Helper()
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	ctx := apptest.Browser(t, 60*time.Second)
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(1024, 800)); err != nil {
		t.Fatal(err)
	}
	return ctx, base
}

func waitFor(t *testing.T, ctx context.Context, what, condition string) {
	t.Helper()
	// The condition is asked again after an error too: a form post reloads the page under the script.
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		var met bool
		if met, err = chromedp.Run(ctx, chromedp.Evaluate[bool](condition)); err == nil && met {
			return
		}
	}
	t.Fatalf("%s: not met within 5 s (last error: %v)", what, err)
}

func run[T any](t *testing.T, ctx context.Context, script string) T {
	t.Helper()
	got, err := chromedp.Run(ctx, chromedp.Evaluate[T](script))
	if err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	return got
}

func act(t *testing.T, ctx context.Context, actions ...chromedp.Action[chromedp.Void]) {
	t.Helper()
	if err := chromedp.Do(ctx, actions...); err != nil {
		t.Fatal(err)
	}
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
	ctx, base := setupBrowser(t, deps)

	act(t, ctx, chromedp.Navigate(base+"/setup/participants"), chromedp.WaitVisible("#new-participant-name"),
		chromedp.SendKeys("#new-participant-name", " anna  MARTIN"))
	waitFor(t, ctx, "the taken name warns", `!document.getElementById("name-taken").hidden && document.querySelector("#new-participant button").disabled`)

	act(t, ctx, chromedp.SetValue("#new-participant-name", ""), chromedp.SendKeys("#new-participant-name", "Anna Martin (Lyon)"))
	waitFor(t, ctx, "the warning goes", `document.getElementById("name-taken").hidden && !document.querySelector("#new-participant button").disabled`)
	act(t, ctx, chromedp.Click("#new-participant button"))
	waitFor(t, ctx, "the add is confirmed", toast("Participant added: Anna Martin (Lyon)."))
	if got := len(deps.Store.Setup().Participants); got != 2 {
		t.Fatalf("%d participants", got)
	}
	if !run[bool](t, ctx, `document.getElementById("participants-list").textContent.includes("Anna Martin (Lyon)")`) {
		t.Error("the new participant is not listed")
	}
}

func TestBrowserMakesATeamFromParticipantsPickedByName(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Paul Favre")
	addParticipant(t, deps, "Zoé Pittet")
	ctx, base := setupBrowser(t, deps)

	act(t, ctx, chromedp.Navigate(base+"/setup/teams"), chromedp.WaitVisible("#new-team-link"), chromedp.Click("#new-team-link"),
		chromedp.WaitVisible("#team-form"))
	if got := run[string](t, ctx, `document.getElementById("team-number").value`); got != "102" {
		t.Errorf("number %q, want 102", got)
	}
	run[bool](t, ctx, `(() => { const s = document.getElementById("team-round"); s.value = "r2"; s.dispatchEvent(new Event("change")); return true })()`)
	if got := run[string](t, ctx, `document.getElementById("team-number").value`); got != "201" {
		t.Errorf("number %q after choosing Duo, want 201", got)
	}

	act(t, ctx, chromedp.SendKeys("#member-search", "pau"))
	waitFor(t, ctx, "Paul is suggested with his team", `document.getElementById("member-suggestions").textContent.includes("Paul Favre") && document.getElementById("member-suggestions").textContent.includes("101 · Solo")`)
	act(t, ctx, chromedp.Click("#member-suggestions button"))
	act(t, ctx, chromedp.SendKeys("#member-search", "zoe"))
	waitFor(t, ctx, "Zoé is suggested, accents aside, with no team", `document.getElementById("member-suggestions").textContent.includes("no team")`)
	act(t, ctx, chromedp.SendKeys("#member-search", "\r"))
	act(t, ctx, chromedp.SetValue("#member-search", ""), chromedp.SendKeys("#member-search", "Nobody"))
	waitFor(t, ctx, "an unknown name says to add the participant first", `!document.getElementById("member-no-match").hidden`)
	if got := run[int](t, ctx, `document.querySelectorAll("#team-members .chip").length`); got != 2 {
		t.Fatalf("%d members", got)
	}

	act(t, ctx, chromedp.Click(`#team-form button.primary`))
	waitFor(t, ctx, "the team is saved", toast("Team 201 added."))
	assertTeams(t, deps, `101 r1: Paul Favre ["Paul Favre"]`, `201 r2: Paul Favre, Zoé Pittet ["Paul Favre" "Zoé Pittet"]`)

	act(t, ctx, chromedp.Click(`#setup-toast button`))
	waitFor(t, ctx, "Undo is confirmed", toast("Change undone."))
	assertTeams(t, deps, `101 r1: Paul Favre ["Paul Favre"]`)
}

func TestBrowserShowsWhatAStartedRoundLocksAndSavesFieldsAsTheyAreLeft(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	ctx, base := setupBrowser(t, deps)

	act(t, ctx, chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"))
	if !run[bool](t, ctx, `document.getElementById("team-number").disabled && document.getElementById("team-round").disabled && document.querySelector("#team-form .lock") !== null`) {
		t.Error("the started round's team can change its number or round")
	}

	act(t, ctx, chromedp.Navigate(base+"/setup"), chromedp.WaitVisible("#round-r1-name"))
	if !run[bool](t, ctx, `document.getElementById("round-r1-pieces").disabled && document.getElementById("round-r1-minutes").disabled && !document.getElementById("round-r2-pieces").disabled`) {
		t.Error("the started round's pieces or time limit can change")
	}
	act(t, ctx, chromedp.SetValue("#round-r1-name", ""), chromedp.SendKeys("#round-r1-name", "Solo final"), chromedp.Focus("#contest-name"))
	waitFor(t, ctx, "the round name is saved as it is left", toast("Round Solo final saved."))
	if got := deps.Store.Setup().Rounds[0].Name; got != "Solo final" {
		t.Errorf("round %q", got)
	}

	act(t, ctx, chromedp.SetValue("#contest-date", ""), chromedp.SendKeys("#contest-date", "21.12.2026"), chromedp.Focus("#contest-name"))
	waitFor(t, ctx, "the date is spelled out", `document.getElementById("contest-date-long").textContent.includes("Monday 21 December 2026")`)
	if active := run[string](t, ctx, `document.activeElement.id`); active != "contest-name" {
		t.Errorf("focus on %q after the save", active)
	}

	act(t, ctx, chromedp.SetValue("#round-r2-name", ""), chromedp.SendKeys("#round-r2-name", "Solo final"), chromedp.Focus("#round-r2-pieces"))
	waitFor(t, ctx, "a refused edit is said", `document.getElementById("setup-message").textContent.includes("A round with this name already exists.")`)
	if got := deps.Store.Setup().Rounds[1].Name; got != "Duo" {
		t.Errorf("refused round name saved: %q", got)
	}
}

func TestBrowserAsksBeforeLeavingATeamWithUnsavedChanges(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addTeam(t, deps, 102, "r1", "Paul")
	ctx, base := setupBrowser(t, deps)
	dialogShows := `document.getElementById("unsaved-dialog").open && document.getElementById("unsaved-text").textContent === "Team 101 has unsaved changes."`
	otherTeam := `#teams-list tr[data-number="102"] td.num a`

	act(t, ctx, chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.Click(otherTeam))
	waitFor(t, ctx, "an unchanged team is left freely", `location.search.includes("team=102")`)

	act(t, ctx, chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.SendKeys("#team-name", "Les Rapides"),
		chromedp.Click(otherTeam))
	waitFor(t, ctx, "leaving asks", dialogShows)
	act(t, ctx, chromedp.Click(`#unsaved-dialog button[value="keep"]`))
	waitFor(t, ctx, "Keep editing stays", `!document.getElementById("unsaved-dialog").open && document.getElementById("team-name").value === "Les Rapides" && location.search.includes("team=101")`)

	act(t, ctx, chromedp.Click(`a[href="/setup/participants"]`))
	waitFor(t, ctx, "changing tab asks", dialogShows)
	act(t, ctx, chromedp.Click(`#unsaved-dialog button[value="discard"]`))
	waitFor(t, ctx, "Discard goes", `location.pathname === "/setup/participants"`)
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `102 r1: Paul ["Paul"]`)

	act(t, ctx, chromedp.Navigate(base+"/setup/teams?team=101"), chromedp.WaitVisible("#team-form"), chromedp.SendKeys("#team-name", "Les Rapides"),
		chromedp.Click(otherTeam))
	waitFor(t, ctx, "leaving asks again", dialogShows)
	act(t, ctx, chromedp.Click(`#unsaved-dialog button[value="save"]`))
	waitFor(t, ctx, "Save saves, then goes", `location.search.includes("team=102") && document.getElementById("setup-toast").textContent.includes("Team 101 saved.")`)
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
	ctx, base := setupBrowser(t, deps)

	act(t, ctx, chromedp.Navigate(base+"/setup/import"), chromedp.WaitVisible(`input[name=csv]`),
		chromedp.SetUploadFiles(`input[name=csv]`, []string{file}), chromedp.Click(`form[action="/setup/import"] button`))
	waitFor(t, ctx, "the refused line is listed and nothing can be confirmed", `document.getElementById("import-refused").textContent.includes("Line 5") && document.getElementById("import-confirm") === null`)

	if err := os.WriteFile(file, []byte(strings.Replace(content, ";Trio;;Lost\n", "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	act(t, ctx, chromedp.Navigate(base+"/setup/import"), chromedp.WaitVisible(`input[name=csv]`),
		chromedp.SetUploadFiles(`input[name=csv]`, []string{file}), chromedp.Click(`form[action="/setup/import"] button`))
	waitFor(t, ctx, "the preview lists the added team", `document.getElementById("import-added").textContent.includes("Twins") && document.getElementById("import-preview").textContent.includes("Teams added: 1")`)
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)

	act(t, ctx, chromedp.Click("#import-confirm"))
	waitFor(t, ctx, "the import is confirmed", toast("Import done: 1 added, 0 changed, 0 removed."))
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `201 r2: Twins ["Zoé" "Max"]`)

	act(t, ctx, chromedp.Click(`#setup-toast button`))
	waitFor(t, ctx, "Undo is confirmed", toast("Change undone."))
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)
}
