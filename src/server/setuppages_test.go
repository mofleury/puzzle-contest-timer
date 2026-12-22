package server_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func addParticipant(t *testing.T, deps server.Deps, name string) {
	t.Helper()
	_, err := deps.Contests.Current().ChangeSetup(func(setup contest.Setup) (contest.Setup, error) {
		setup.Participants = append(setup.Participants, contest.Participant{ID: setup.NewParticipantID(), Name: name})
		return setup, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func participantID(t *testing.T, deps server.Deps, name string) string {
	t.Helper()
	for _, p := range deps.Contests.Current().Setup().Participants {
		if p.Name == name {
			return p.ID
		}
	}
	t.Fatalf("no participant %q", name)
	return ""
}

func TestSetupHasASubTabPerThing(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)
	tabs := []string{`href="/setup"`, `href="/setup/teams"`, `href="/setup/participants"`, `href="/setup/import"`, `href="/setup/badges"`}
	for path, want := range map[string]string{
		"/setup":              `<a href="/setup" aria-current="page">Contest and rounds</a>`,
		"/setup/teams":        `<a href="/setup/teams" aria-current="page">Teams (1)</a>`,
		"/setup/participants": `<a href="/setup/participants" aria-current="page">Participants (1)</a>`,
		"/setup/import":       `action="/setup/import"`,
		"/setup/badges":       `Print the badges (1)`,
	} {
		assertPage(t, get(t, router, path), http.StatusOK, append(tabs, want, `<a href="/setup" aria-current="page">Setup</a>`)...)
	}
	assertPage(t, get(t, router, "/setup/teams?lang=fr"), http.StatusOK, "Équipes (1)", "Concours et manches", "Import et export",
		"Choisissez une équipe dans la liste pour la modifier, ou ajoutez-en une.")
	assertPage(t, get(t, router, "/setup/participants"), http.StatusOK, "Pick a participant to correct their name")
}

func TestTheFirstContestHasADefaultNameToRename(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/setup?lang=fr"), http.StatusOK, `value="Puzzle contest"`)

	assertRefused(t, router, post(t, router, "/setup/contest", url.Values{"name": {" "}}), "Enter a contest name.")
	if got := deps.Contests.Current().State().Contest.Name; got != "Puzzle contest" {
		t.Fatalf("a refused name changed the contest to %q", got)
	}

	assertRedirect(t, post(t, router, "/setup/contest", url.Values{"name": {" Puzzle day "}}), "/setup?undo=1")
	if got := deps.Contests.Current().State(); got.Contest.Name != "Puzzle day" || got.JudgePin == "" {
		t.Fatalf("contest %+v", got.Contest)
	}
	assertPage(t, get(t, router, "/setup?undo=1"), http.StatusOK, `value="Puzzle day"`, "Contest saved.")
}

func TestARoundNumberTooLargeToReadIsRefused(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	before := deps.Contests.Current().Setup().Rounds
	const tooLarge = "99999999999999999999"

	for _, path := range []string{"/setup/rounds", "/setup/rounds/r1"} {
		assertRefused(t, router, post(t, router, path, url.Values{"name": {"Trio"}, "piece_total": {tooLarge}, "time_limit_minutes": {"60"}}), "The number of pieces")
		assertRefused(t, router, post(t, router, path, url.Values{"name": {"Trio"}, "piece_total": {"300"}, "time_limit_minutes": {tooLarge}}), "The time limit")
	}
	if after := deps.Contests.Current().Setup().Rounds; !slices.Equal(after, before) {
		t.Errorf("rounds %+v, want %+v", after, before)
	}
}

func TestRoundFieldsSaveAndLockOnceTheRoundStarted(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/setup/rounds", url.Values{"name": {"Trio"}, "piece_total": {"300"}, "time_limit_minutes": {"60"}, "back": {"/setup"}}), "/setup?undo=1")
	assertRefused(t, router, post(t, router, "/setup/rounds", url.Values{"name": {"solo"}, "piece_total": {"5"}, "time_limit_minutes": {"5"}}), "A round with this name already exists.")
	assertRefused(t, router, post(t, router, "/setup/rounds", url.Values{"name": {"Quad"}, "piece_total": {"x"}, "time_limit_minutes": {"5"}}), "The number of pieces")
	assertRedirect(t, post(t, router, "/setup/rounds/r1", url.Values{"name": {"Solo A"}, "piece_total": {"600"}, "time_limit_minutes": {"80"}}), "/setup?undo=2")
	if round := deps.Contests.Current().Setup().Rounds[0]; round.Name != "Solo A" || round.PieceTotal != 600 || round.TimeLimitSeconds != 4800 {
		t.Errorf("round %+v", round)
	}

	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	page := get(t, router, "/setup")
	assertPage(t, page, http.StatusOK, `id="round-r1-pieces" name="piece_total" type="number" min="1" value="600" required disabled`,
		"Locked: the round has started, only its name can change.", "Delete the round and its teams (0)")
	if strings.Contains(page.Body.String(), `action="/setup/rounds/r1/delete"`) {
		t.Error("a started round can be deleted")
	}
	assertRedirect(t, post(t, router, "/setup/rounds/r1", url.Values{"name": {"Solo"}}), "/setup?undo=3")
	if round := deps.Contests.Current().Setup().Rounds[0]; round.Name != "Solo" || round.PieceTotal != 600 {
		t.Errorf("round %+v", round)
	}
	assertRefused(t, router, post(t, router, "/setup/rounds/r1", url.Values{"name": {"Solo"}, "piece_total": {"700"}}), "Round Solo has started")
	assertRefused(t, router, post(t, router, "/setup/rounds/r1/delete", url.Values{}), "Round Solo has started")
}

func TestDeletingARoundDeletesItsTeamsButNotItsParticipants(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 201, "r2", "Zoé", "Léa")
	addTeam(t, deps, 101, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/setup"), http.StatusOK, "Teams deleted with it: 1. The participants stay.", "Delete the round and its teams (1)")

	assertRedirect(t, post(t, router, "/setup/rounds/r2/delete", url.Values{}), "/setup?undo=1")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)
	if got := len(deps.Contests.Current().Setup().Participants); got != 3 {
		t.Errorf("%d participants left", got)
	}
}

func TestParticipantsAreAddedRenamedAndDeletedOnlyWhenInNoTeam(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/setup/participants", url.Values{"name": {"  Paul   Martin "}, "back": {"/setup/participants?q=pa"}}), "/setup/participants?q=pa&undo=1")
	paul := participantID(t, deps, "Paul Martin")
	assertRefused(t, router, post(t, router, "/setup/participants", url.Values{"name": {"paul martin"}}), "There is already a participant named paul martin.")
	assertPage(t, get(t, router, "/setup/participants"), http.StatusOK, `id="name-taken" hidden`, `["Anna","Paul Martin"]`)

	assertRedirect(t, post(t, router, "/setup/participants/"+paul, url.Values{"name": {"Paul Martin (Lyon)"}}), "/setup/participants?undo=2")
	assertPage(t, get(t, router, "/setup/participants?p="+paul), http.StatusOK, `value="Paul Martin (Lyon)"`, "No team.", "Delete the participant</button>")

	anna := participantID(t, deps, "Anna")
	assertPage(t, get(t, router, "/setup/participants?p="+anna), http.StatusOK, "101 · Solo · Anna", "disabled>Delete the participant", "Only possible when they are in no team.")
	assertRefused(t, router, post(t, router, "/setup/participants/"+anna+"/delete", url.Values{}), "Anna is in a team")

	assertRedirect(t, post(t, router, "/setup/participants/"+paul+"/delete", url.Values{"back": {"/setup/participants?p=" + paul}}), "/setup/participants?undo=3")
	if got := len(deps.Contests.Current().Setup().Participants); got != 1 {
		t.Errorf("%d participants", got)
	}
}

func TestANewTeamGetsItsRoundsNextNumber(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addParticipant(t, deps, "Paul")
	addParticipant(t, deps, "Zoé")
	router := server.NewLocalhostRouter(deps)

	assertPage(t, get(t, router, "/setup/teams?team=new"), http.StatusOK, `id="team-number" name="number" value="102"`,
		`<option value="r1" data-next="102" selected>Solo</option>`, `<option value="r2" data-next="201">Duo</option>`)
	assertPage(t, get(t, router, "/setup/teams?team=new&round=r2"), http.StatusOK, `value="201"`)
	assertPage(t, get(t, router, "/setup/teams?team=new&number=9"), http.StatusOK, `id="team-number" name="number" value="9"`)

	paul, zoe := participantID(t, deps, "Paul"), participantID(t, deps, "Zoé")
	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"number": {""}, "round_id": {"r2"}, "name": {"Les Rapides"}, "member": {paul, zoe, paul}, "back": {"/setup/teams?team=new&number=&round=r2"}}),
		"/setup/teams?round=r2&team=201&undo=1")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `201 r2: Les Rapides ["Paul" "Zoé"]`)
	assertPage(t, get(t, router, "/setup/teams?team=201&undo=1"), http.StatusOK, "Team 201 added.", "Team 201</h2>", `value="Les Rapides"`, `data-dirty="false"`)
}

func TestARefusedTeamComesBackWithItsUnsavedEdits(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addTeam(t, deps, 102, "r1", "Paul")
	router := server.NewLocalhostRouter(deps)
	anna, paul := participantID(t, deps, "Anna"), participantID(t, deps, "Paul")

	res := post(t, router, "/setup/teams", url.Values{"orig": {"102"}, "number": {"101"}, "round_id": {"r1"}, "name": {"Renamed"}, "member": {paul}, "back": {"/setup/teams?team=102"}})
	assertPage(t, res, http.StatusUnprocessableEntity, "This number is already used", `data-dirty="true"`, `value="Renamed"`, `id="team-number" name="number" value="101"`, "Team 102</h2>")
	res = post(t, router, "/setup/teams", url.Values{"orig": {"102"}, "number": {"102"}, "round_id": {"r1"}, "name": {"Pair"}, "member": {paul, anna}})
	assertPage(t, res, http.StatusUnprocessableEntity, "Anna is already in another team of round Solo.")
	res = post(t, router, "/setup/teams", url.Values{"orig": {"102"}, "number": {"102"}, "round_id": {"r1"}, "member": {paul, anna}})
	assertPage(t, res, http.StatusUnprocessableEntity, "A team of two or more needs a team name.", `data-dirty="true"`)
	res = post(t, router, "/setup/teams", url.Values{"orig": {""}, "number": {"103"}, "round_id": {"r1"}})
	assertPage(t, res, http.StatusUnprocessableEntity, "Add at least one participant to the team.", "New team</h2>")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`, `102 r1: Paul ["Paul"]`)
}

func TestAStartedRoundsTeamKeepsItsNumberAndRound(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addParticipant(t, deps, "Paul")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	router := server.NewLocalhostRouter(deps)
	paul := participantID(t, deps, "Paul")

	assertPage(t, get(t, router, "/setup/teams?team=101"), http.StatusOK, `value="101" inputmode="numeric" size="6" disabled`,
		`<select id="team-round" name="round_id" disabled>`, "Locked: the round has started", `class="danger" disabled>Delete the team`)
	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"orig": {"101"}, "member": {paul}, "back": {"/setup/teams?team=101"}}), "/setup/teams?team=101&undo=1")
	assertTeams(t, deps, `101 r1: Paul ["Paul"]`)
	res := post(t, router, "/setup/teams", url.Values{"orig": {"101"}, "number": {"105"}, "member": {paul}})
	assertPage(t, res, http.StatusUnprocessableEntity, "Team 101&#39;s round has started")
	assertRefused(t, router, post(t, router, "/setup/teams/101/delete", url.Values{}), "Team 101&#39;s round has started")

	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"number": {""}, "round_id": {"r1"}, "member": {participantID(t, deps, "Anna")}}), "/setup/teams?team=102&undo=2")
}

func TestUndoPutsBackTheSetupBeforeTheLastSave(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)

	assertRedirect(t, post(t, router, "/setup/teams/101/delete", url.Values{"back": {"/setup/teams?team=101&q=an"}}), "/setup/teams?q=an&undo=1")
	assertTeams(t, deps)
	assertPage(t, get(t, router, "/setup/teams?q=an&undo=1"), http.StatusOK, "Team 101 deleted.", `<input type="hidden" name="id" value="1">`, ">Undo</button>")
	assertRedirect(t, post(t, router, "/setup/undo", url.Values{"id": {"1"}, "back": {"/setup/teams?q=an&undo=1"}}), "/setup/teams?q=an&undone=1")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)
	assertPage(t, get(t, router, "/setup/teams?undone=1&lang=fr"), http.StatusOK, "Modification annulée.")
	assertRefused(t, router, post(t, router, "/setup/undo", url.Values{"id": {"1"}}), "Nothing was undone")

	assertRedirect(t, post(t, router, "/setup/rounds/r2", url.Values{"name": {"Duos"}}), "/setup?undo=2")
	addTeam(t, deps, 102, "r1", "Paul")
	assertRefused(t, router, post(t, router, "/setup/undo", url.Values{"id": {"2"}}), "the setup has changed since")
	if got := deps.Contests.Current().Setup().Rounds[1].Name; got != "Duos" {
		t.Errorf("round %q", got)
	}
}

func TestUndoFollowsTheEditRules(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addParticipant(t, deps, "Anna")
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"number": {""}, "round_id": {"r1"}, "member": {participantID(t, deps, "Anna")}}), "/setup/teams?team=101&undo=1")
	record(t, deps, contest.RoundStarted{RoundID: "r1"})
	assertRefused(t, router, post(t, router, "/setup/undo", url.Values{"id": {"1"}}), "Team 101&#39;s round has started")
	assertTeams(t, deps, `101 r1: Anna ["Anna"]`)
}

func TestSetupTabsAskForARoundFirst(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertPage(t, get(t, router, "/setup/teams"), http.StatusOK, "Add a round first, in the tab:")
	assertPage(t, get(t, router, "/setup/import"), http.StatusOK, "Import the rounds above first, or add them in the tab:")
}

func TestAnUndoNeverCrossesToAnotherContest(t *testing.T) {
	all, err := contests.Open(t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { all.Close() })
	deps := newDeps(t)
	deps.Contests = all
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/setup/contest", url.Values{"name": {"Puzzle day"}}), "/setup?undo=1")
	other, err := all.Create("Other")
	if err != nil {
		t.Fatal(err)
	}
	if err := all.Switch(other); err != nil {
		t.Fatal(err)
	}
	sameAsSaved := func(s contest.Setup) (contest.Setup, error) {
		s.Contest = contest.Contest{Name: "Puzzle day"}
		return s, nil
	}
	if _, err := all.Current().ChangeSetup(sameAsSaved); err != nil {
		t.Fatal(err)
	}
	before := all.Current().Setup()
	assertRefused(t, router, post(t, router, "/setup/undo", url.Values{"id": {"1"}}), "Nothing was undone")
	if after := all.Current().Setup(); after.Contest != before.Contest || len(after.Rounds) != len(before.Rounds) {
		t.Errorf("the other contest changed: %+v, was %+v", after, before)
	}
}

func TestSetupPagesShowTheContestOpenNow(t *testing.T) {
	all, err := contests.Open(t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { all.Close() })
	deps := newDeps(t)
	deps.Contests = all
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/setup/contest", url.Values{"name": {"Rehearsal"}}), "/setup?undo=1")
	other, err := all.Create("Other")
	if err != nil {
		t.Fatal(err)
	}
	if err := all.Switch(other); err != nil {
		t.Fatal(err)
	}
	if page := get(t, router, "/setup").Body.String(); strings.Contains(page, "Rehearsal") {
		t.Error("the setup page still shows the contest open before the switch")
	}
}

func TestTypedNamesAreSavedWithoutExtraSpaces(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/setup/participants", url.Values{"name": {"  Zoé   Blanc "}}), "/setup/participants?undo=1")
	assertRedirect(t, post(t, router, "/setup/participants", url.Values{"name": {"Paul"}}), "/setup/participants?undo=2")
	paul := participantID(t, deps, "Paul")
	assertRedirect(t, post(t, router, "/setup/participants/"+paul, url.Values{"name": {" Paul  Noir"}}), "/setup/participants?undo=3")
	assertRedirect(t, post(t, router, "/setup/teams", url.Values{"number": {""}, "round_id": {"r2"}, "name": {" Les   Rapides "},
		"member": {participantID(t, deps, "Zoé Blanc"), paul}}), "/setup/teams?team=201&undo=4")
	assertTeams(t, deps, `201 r2: Les Rapides ["Zoé Blanc" "Paul Noir"]`)
}

func TestAnImportCleansTheNamesSavedWithExtraSpacesAndShowsIt(t *testing.T) {
	deps := newDeps(t)
	apptest.SetSetup(t, deps, contest.Setup{
		Contest:      contest.Contest{Name: "Puzzle day"},
		Rounds:       []contest.RoundSetup{{ID: "r1", Name: "Solo  A", PieceTotal: 500, TimeLimitSeconds: 5400}},
		Participants: []contest.Participant{{ID: "p1", Name: "Anna  Martin"}, {ID: "p2", Name: "Paul"}},
		Teams:        []contest.TeamSetup{{Number: 101, RoundID: "r1", MemberIDs: []string{"p1"}}, {Number: 102, RoundID: "r1", Name: "The  one", MemberIDs: []string{"p2"}}},
	})
	router := server.NewLocalhostRouter(deps)
	file := get(t, router, "/setup/export.csv").Body.String()
	assertPage(t, postCSV(t, router, file), http.StatusOK, "Teams changed: 2", "101 · Solo  A · Anna  Martin &rarr; 101 · Solo  A · Anna Martin",
		"102 · Solo  A · The  one · Paul &rarr; 102 · Solo  A · The one · Paul")
	assertTeams(t, deps, `101 r1: Anna  Martin ["Anna  Martin"]`, `102 r1: The  one ["Paul"]`)
	assertRedirect(t, confirmImport(t, router, file), "/setup/import?undo=1")
	assertTeams(t, deps, `101 r1: Anna Martin ["Anna Martin"]`, `102 r1: The one ["Paul"]`)
	assertPage(t, postCSV(t, router, file), http.StatusOK, "No change: the file matches the setup.")
}

func TestASavedTeamLeadsToNextOnlyWithinTheApp(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	router := server.NewLocalhostRouter(deps)
	anna := participantID(t, deps, "Anna")
	for _, test := range []struct{ next, want string }{
		{"", "/setup/teams?team=101&undo=1"},
		{"/log?number=101#top", "/log?number=101#top"},
		{"/setup/participants?q=an", "/setup/participants?q=an&undo=3"},
		{`/\evil.example`, "/setup/teams?team=101&undo=4"},
		{"//evil.example", "/setup/teams?team=101&undo=5"},
		{"https://evil.example", "/setup/teams?team=101&undo=6"},
		{"/\t/evil.example", "/setup/teams?team=101&undo=7"},
	} {
		assertRedirect(t, post(t, router, "/setup/teams", url.Values{"orig": {"101"}, "member": {anna}, "next": {test.next}}), test.want)
	}
}
