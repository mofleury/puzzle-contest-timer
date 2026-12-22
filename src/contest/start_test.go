package contest_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
)

// threeRounds is r1, Solo, r2, Duos, and r3, Teams. Anna is in r1 and r2, Paul in all three, Zoé in r2 only.
func threeRounds() contest.Setup {
	setup := contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day"},
		Rounds: []contest.RoundSetup{
			{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r2", Name: "Duos", PieceTotal: 500, TimeLimitSeconds: 5400},
			{ID: "r3", Name: "Teams", PieceTotal: 500, TimeLimitSeconds: 5400},
		},
	}
	setup = contesttest.WithTeam(setup, 101, "r1", "Anna")
	setup = contesttest.WithTeam(setup, 102, "r1", "Paul")
	setup = contesttest.WithTeam(setup, 201, "r2", "Anna", "Zoé")
	setup = contesttest.WithTeam(setup, 202, "r2", "Paul", "Max")
	return contesttest.WithTeam(setup, 301, "r3", "Paul", "Eva")
}

// tickingClock moves by a second each time it is read.
func tickingClock() func() time.Time {
	clock := t0
	return func() time.Time { clock = clock.Add(time.Second); return clock }
}

func startedAt(store *contest.Store) map[string]time.Time {
	starts := map[string]time.Time{}
	for _, round := range store.State().Rounds {
		if round.Started() {
			starts[round.Name] = round.StartedAt
		}
	}
	return starts
}

func TestRoundsStartedTogetherHaveOneSameTimeInTheLog(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir, tickingClock())
	setSetup(t, store, threeRounds())
	left, err := store.StartRounds([]contest.RoundShown{{ID: "r1", Name: "Solo"}, {ID: "r3", Name: "Teams"}, {ID: "r1", Name: "Solo"}})
	if err != nil || len(left) != 0 {
		t.Fatalf("%v, not started: %+v", err, left)
	}
	want := []contest.Event{{At: at(1), Payload: contest.RoundStarted{RoundID: "r1"}}, {At: at(1), Payload: contest.RoundStarted{RoundID: "r3"}}}
	if got := openStore(t, dir, tickingClock()).Events(); !reflect.DeepEqual(got, want) {
		t.Errorf("logged\n got %+v\nwant %+v", got, want)
	}
	if got, want := startedAt(store), map[string]time.Time{"Solo": at(1), "Teams": at(1)}; !reflect.DeepEqual(got, want) {
		t.Errorf("started %v, want %v", got, want)
	}
}

func TestARoundThatCannotStartAnyMoreIsGivenBackAndTheOthersStart(t *testing.T) {
	store := openStore(t, t.TempDir(), tickingClock())
	setSetup(t, store, threeRounds())
	if _, err := store.StartRounds([]contest.RoundShown{{ID: "r1"}}); err != nil {
		t.Fatal(err)
	}
	left, err := store.StartRounds([]contest.RoundShown{{ID: "r1", Name: "Solo"}, {ID: "r2", Name: "Pairs"}, {ID: "r9", Name: "Gone"}, {ID: "r3", Name: "Teams"}})
	if err != nil {
		t.Fatal(err)
	}
	var reasons []contest.NotStartedReason
	for _, round := range left {
		reasons = append(reasons, round.Reason)
	}
	if want := []contest.NotStartedReason{contest.NotStartedAlready, contest.NotStartedRenamed, contest.NotStartedGone}; !reflect.DeepEqual(reasons, want) {
		t.Errorf("not started because %v, want %v", reasons, want)
	}
	if got, want := startedAt(store), map[string]time.Time{"Solo": at(1), "Teams": at(2)}; !reflect.DeepEqual(got, want) {
		t.Errorf("started %v, want %v", got, want)
	}

	again, err := store.StartRounds([]contest.RoundShown{{ID: "r3", Name: "Teams"}})
	if err != nil || len(again) != 1 || len(store.Events()) != 2 {
		t.Errorf("a second post: %v, %+v, %d events", err, again, len(store.Events()))
	}
}

func TestNoRoundStartsWhenTheStartsCannotBeLogged(t *testing.T) {
	doc, err := contest.EncodeSetup(threeRounds())
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(failingLog{}, nil, failingSaver{}, doc, tickingClock())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.StartRounds([]contest.RoundShown{{ID: "r1"}, {ID: "r2"}}); err == nil {
		t.Error("started without logging")
	}
	if got := startedAt(store); len(got) != 0 {
		t.Errorf("started %v", got)
	}
}

func TestSharedParticipantsAreThoseInSeveralRoundsNotOver(t *testing.T) {
	store := openStore(t, t.TempDir(), func() time.Time { return t0 })
	setSetup(t, store, threeRounds())
	want := []contest.SharedParticipant{{Name: "Anna", RoundIDs: []string{"r1", "r2"}}, {Name: "Paul", RoundIDs: []string{"r1", "r2", "r3"}}}
	if got := store.SharedParticipants(t0); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, err := store.StartRounds([]contest.RoundShown{{ID: "r1"}}); err != nil {
		t.Fatal(err)
	}
	if got := store.SharedParticipants(t0.Add(time.Hour)); !reflect.DeepEqual(got, want) {
		t.Errorf("with r1 running, got %+v, want %+v", got, want)
	}
	want = []contest.SharedParticipant{{Name: "Paul", RoundIDs: []string{"r2", "r3"}}}
	if got := store.SharedParticipants(t0.Add(2 * time.Hour)); !reflect.DeepEqual(got, want) {
		t.Errorf("with r1 over, got %+v, want %+v", got, want)
	}
}
