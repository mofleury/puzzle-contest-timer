package contest_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
	"github.com/mofleury/puzzle-contest-timer/setupfile"
)

var t0 = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

func at(seconds int) time.Time { return t0.Add(time.Duration(seconds) * time.Second) }

// testSetup is the contest the tests run: round r1, Solo, with teams 1 and 2.
func testSetup() contest.Setup {
	setup := contest.Setup{
		Contest: contest.Contest{Name: "Puzzle day"},
		Rounds:  []contest.RoundSetup{{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400}},
	}
	return contesttest.WithTeam(contesttest.WithTeam(setup, 1, "r1", "Anna"), 2, "r1", "Paul", "Zoé")
}

// startEvents start r1 at at(4).
func startEvents() []contest.Event {
	return []contest.Event{{At: at(4), Payload: contest.RoundStarted{RoundID: "r1"}}}
}

func setupState() contest.State {
	return contest.State{
		Contest: contest.Contest{Name: "Puzzle day"},
		Rounds:  []contest.Round{{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimit: 90 * time.Minute, StartedAt: at(4)}},
		Teams: []contest.Team{
			{Number: 1, Name: "Anna", Members: []string{"Anna"}, RoundID: "r1"},
			{Number: 2, Name: "Paul, Zoé", Members: []string{"Paul", "Zoé"}, RoundID: "r1"},
		},
	}
}

func assertState(t *testing.T, got, want contest.State) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("state\n got %+v\nwant %+v", got, want)
	}
}

func TestBuildShowsTheSetupWithTheEventsApplied(t *testing.T) {
	assertState(t, contest.Build(testSetup(), startEvents()), setupState())
}

func TestBuildOrdersEventsByLaptopTimeNotLogPosition(t *testing.T) {
	events := []contest.Event{
		{At: at(20), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(4)}},
		{At: at(10), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-10)}},
		{At: at(4), Payload: contest.RoundStarted{RoundID: "r1"}},
	}
	if round := contest.Build(testSetup(), events).Rounds[0]; !round.StartedAt.Equal(at(4)) {
		t.Errorf("start %v, want the correction logged last by laptop time", round.StartedAt)
	}
}

func TestSecondStartDoesNotMoveTheStart(t *testing.T) {
	events := append(startEvents(), contest.Event{At: at(60), Payload: contest.RoundStarted{RoundID: "r1"}})
	assertState(t, contest.Build(testSetup(), events), setupState())
}

func TestDecodeRefusesAnUnknownKind(t *testing.T) {
	if _, err := contest.Decode(json.RawMessage(`{"at":"2026-12-20T09:00:00Z","kind":"nope","data":{}}`)); err == nil {
		t.Fatal("unknown kind decoded")
	}
}

type failingLog struct{}

func (failingLog) Append(json.RawMessage) error      { return errors.New("disk full") }
func (failingLog) AppendAll([]json.RawMessage) error { return errors.New("disk full") }

type failingSaver struct{}

func (failingSaver) Save(json.RawMessage) error { return errors.New("disk full") }

func TestNothingChangesWhenTheEventCannotBeLogged(t *testing.T) {
	store, err := contest.Open(failingLog{}, nil, failingSaver{}, nil, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Record(contest.JudgePinSet{Pin: "123456"}); err == nil {
		t.Fatal("Record succeeded without logging")
	}
	assertState(t, store.State(), contest.State{})
}

// openStore opens the store as the app does at start, over the log and setup in dir.
func openStore(t *testing.T, dir string, now func() time.Time) *contest.Store {
	t.Helper()
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { log.Close() })
	file, doc, err := setupfile.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(log, lines, file, doc, now)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// setSetup replaces the store's setup with setup.
func setSetup(t *testing.T, store *contest.Store, setup contest.Setup) {
	t.Helper()
	if _, err := store.ChangeSetup(func(contest.Setup) (contest.Setup, error) { return setup, nil }); err != nil {
		t.Fatal(err)
	}
}

func TestSetupAndEventsAreOnDiskAndBackAfterARestart(t *testing.T) {
	dir := t.TempDir()
	clock := t0
	now := func() time.Time { clock = clock.Add(time.Second); return clock }
	store := openStore(t, dir, now)
	setSetup(t, store, testSetup())
	if _, err := store.Record(contest.RoundStarted{RoundID: "r1"}); err != nil {
		t.Fatal(err)
	}

	reader, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()
	if len(lines) != 1 {
		t.Fatalf("%d lines on disk, want the round start only", len(lines))
	}

	restarted := openStore(t, dir, now)
	assertState(t, restarted.State(), store.State())
	if restarted.State().Contest.Name != "Puzzle day" || len(restarted.State().Teams) != 2 || !restarted.State().Rounds[0].Started() {
		t.Errorf("restarted state %+v", restarted.State())
	}
}

func TestLatestCorrectionByLaptopTimeGivesTheStart(t *testing.T) {
	events := append(startEvents(),
		contest.Event{At: at(20), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-10), Note: "second"}},
		contest.Event{At: at(10), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-20), Note: "first"}},
	)
	round := contest.Build(testSetup(), events).Rounds[0]
	if !round.StartedAt.Equal(at(-10)) || round.StartNote != "second" {
		t.Errorf("start %v note %q", round.StartedAt, round.StartNote)
	}
}

func TestCorrectionOfARoundNotStartedChangesNothing(t *testing.T) {
	events := []contest.Event{{At: at(10), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-10)}}}
	if round := contest.Build(testSetup(), events).Rounds[0]; round.Started() || round.StartCorrected {
		t.Errorf("round %+v", round)
	}
}

func TestRecordAllIsOneAtomicBatchOnDiskAndInTheState(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir, func() time.Time { return t0 })
	events, err := store.RecordAll(
		contest.ScreenKeyCreated{Key: "key"},
		contest.JudgePinSet{Pin: "123456"},
	)
	if err != nil || len(events) != 2 {
		t.Fatalf("%v, %d events", err, len(events))
	}
	if state := store.State(); state.ScreenKey != "key" || state.JudgePin != "123456" {
		t.Errorf("state %+v", state)
	}
	if restarted := openStore(t, dir, func() time.Time { return t0 }).State(); restarted.ScreenKey != "key" || restarted.JudgePin != "123456" {
		t.Errorf("restarted state %+v", restarted)
	}
}

func TestRecordAllChangesNothingWhenTheBatchCannotBeLogged(t *testing.T) {
	store, err := contest.Open(failingLog{}, nil, failingSaver{}, nil, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordAll(contest.JudgePinSet{Pin: "1"}, contest.JudgePinSet{Pin: "2"}); err == nil {
		t.Fatal("RecordAll succeeded without logging")
	}
	assertState(t, store.State(), contest.State{})
}

// unlistedPayload is a kind added to the code but not to those that can be read back.
type unlistedPayload struct{ contest.JudgePinSet }

func (unlistedPayload) Kind() string { return "unlisted" }

func TestAnEventThatCouldNotBeReadBackIsRefusedAndNothingIsWritten(t *testing.T) {
	good := contest.JudgePinSet{Pin: "123456"}
	for name, record := range map[string]func(*contest.Store, contest.Payload) error{
		"Record":    func(s *contest.Store, p contest.Payload) error { _, err := s.Record(p); return err },
		"RecordAll": func(s *contest.Store, p contest.Payload) error { _, err := s.RecordAll(good, p); return err },
		"RecordFrom": func(s *contest.Store, p contest.Payload) error {
			_, err := s.RecordFrom(func(contest.State) []contest.Payload { return []contest.Payload{good, p} })
			return err
		},
	} {
		for what, payload := range map[string]contest.Payload{"unknown kind": unlistedPayload{good}, "pointer": &good} {
			t.Run(name+", "+what, func(t *testing.T) {
				dir := t.TempDir()
				store := openStore(t, dir, func() time.Time { return t0 })
				if err := record(store, payload); err == nil {
					t.Error("recorded")
				}
				assertState(t, store.State(), contest.State{})
				if events := openStore(t, dir, func() time.Time { return t0 }).Events(); len(events) != 0 || len(store.Events()) != 0 {
					t.Errorf("%d events in memory, %d on disk", len(store.Events()), len(events))
				}
			})
		}
	}
}
