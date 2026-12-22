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

// startForm is what the dialog posts for rounds given as ID, name pairs.
func startForm(deps server.Deps, idsAndNames ...string) url.Values {
	form := url.Values{"contest": {deps.Contests.Current().State().ContestID}}
	for i := 0; i < len(idsAndNames); i += 2 {
		form.Add("round", idsAndNames[i])
		form.Add("name", idsAndNames[i+1])
	}
	return form
}

func startedRounds(deps server.Deps) string {
	var started []string
	for _, round := range deps.Contests.Current().State().Rounds {
		if round.Started() {
			started = append(started, round.ID)
		}
	}
	return strings.Join(started, " ")
}

func TestStartingRoundsTogetherTellsWhichOneThisActionDidNotStart(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local)
	deps := apptest.NewDepsAt(t, func() time.Time { return now })
	waitingRounds(t, deps, "Solo", "Duo", "Trio", "Quatuor")
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/rounds/r1/start", url.Values{}), "/")

	now = now.Add(time.Minute)
	assertRedirect(t, post(t, router, "/rounds/start", startForm(deps, "r2", "Duo", "r3", "Trio")), "/")
	if started := startedRounds(deps); started != "r1 r2 r3" {
		t.Errorf("started %q", started)
	}
	res := post(t, router, "/rounds/start?lang=fr", startForm(deps, "r1", "Solo", "r9", "Enfants", "r4", "Quatuor"))
	assertPage(t, get(t, router, res.Header().Get("Location")+"&lang=fr"), http.StatusOK, "Cette action n&#39;a pas démarré : « Solo » (déjà démarrée à 09:00:00), « Enfants » (ne fait plus partie du concours).")
	if started := startedRounds(deps); started != "r1 r2 r3 r4" {
		t.Errorf("started %q", started)
	}
}

func TestOnlyTheRoundsTheDialogShowedStart(t *testing.T) {
	deps := newDeps(t)
	waitingRounds(t, deps, "Solo", "Duo")
	router := server.NewLocalhostRouter(deps)
	before := len(deps.Contests.Current().Events())

	assertRefused(t, router, post(t, router, "/rounds/start", startForm(deps, "r1", "Enfants")), "“Enfants” (now “Solo”: check it, then start it)")
	other := startForm(deps, "r1", "Solo")
	other.Set("contest", "another")
	assertRefused(t, router, post(t, router, "/rounds/start", other), "Nothing was started: another contest was opened in the meantime.")
	for _, form := range []url.Values{startForm(deps), {"contest": other["contest"], "round": {"r1"}}} {
		if res := post(t, router, "/rounds/start", form); res.Code != http.StatusBadRequest {
			t.Errorf("%v answered %d", form, res.Code)
		}
	}
	if after := len(deps.Contests.Current().Events()); after != before {
		t.Errorf("%d events logged", after-before)
	}
}

// waitingRounds is a contest with these rounds, r1, r2, ..., of 90 min, with no team.
func waitingRounds(t *testing.T, deps server.Deps, names ...string) {
	t.Helper()
	setup := contest.Setup{Contest: contest.Contest{Name: "Fête du puzzle"}}
	for _, name := range names {
		setup.Rounds = append(setup.Rounds, contest.RoundSetup{ID: setup.NewRoundID(), Name: name, PieceTotal: 500, TimeLimitSeconds: 5400})
	}
	apptest.SetSetup(t, deps, setup)
}
