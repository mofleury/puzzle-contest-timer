package contest_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
)

var t0 = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

func at(seconds int) time.Time { return t0.Add(time.Duration(seconds) * time.Second) }

func setupEvents() []contest.Event {
	return []contest.Event{
		{At: at(0), Payload: contest.ContestCreated{Name: "Puzzle day", Date: "2026-12-20"}},
		{At: at(1), Payload: contest.RoundAdded{RoundID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 5400}},
		{At: at(2), Payload: contest.TeamAdded{Number: 1, Names: "Anna", RoundID: "r1"}},
		{At: at(3), Payload: contest.TeamAdded{Number: 2, Names: "Paul, Zoé", RoundID: "r1"}},
		{At: at(4), Payload: contest.RoundStarted{RoundID: "r1"}},
		{At: at(5), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-30), Note: "pressed late"}},
	}
}

func setupState() contest.State {
	return contest.State{
		Contest: contest.Contest{Name: "Puzzle day", Date: "2026-12-20"},
		Rounds:  []contest.Round{{ID: "r1", Name: "Solo", PieceTotal: 500, TimeLimit: 90 * time.Minute, StartedAt: at(-30), StartCorrected: true, StartNote: "pressed late"}},
		Teams:   []contest.Team{{Number: 1, Names: "Anna", RoundID: "r1"}, {Number: 2, Names: "Paul, Zoé", RoundID: "r1"}},
	}
}

func assertState(t *testing.T, got, want contest.State) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("state\n got %+v\nwant %+v", got, want)
	}
}

func TestRebuildAppliesTheSetupEvents(t *testing.T) {
	assertState(t, contest.Rebuild(setupEvents()), setupState())
}

func TestRebuildOrdersEventsByLaptopTimeNotLogPosition(t *testing.T) {
	events := setupEvents()
	reversed := make([]contest.Event, 0, len(events))
	for i := len(events) - 1; i >= 0; i-- {
		reversed = append(reversed, events[i])
	}
	assertState(t, contest.Rebuild(reversed), setupState())
}

func TestSecondStartDoesNotMoveTheStart(t *testing.T) {
	events := append(setupEvents(), contest.Event{At: at(60), Payload: contest.RoundStarted{RoundID: "r1"}})
	assertState(t, contest.Rebuild(events), setupState())
}

func TestEveryEventKindSurvivesTheLog(t *testing.T) {
	for _, e := range setupEvents() {
		line, err := contest.Encode(e)
		if err != nil {
			t.Fatal(err)
		}
		got, err := contest.Decode(line)
		if err != nil {
			t.Fatal(err)
		}
		if !got.At.Equal(e.At) || got.Payload != e.Payload {
			t.Errorf("%s: got %+v, want %+v", line, got, e)
		}
	}
}

func TestDecodeRefusesAnUnknownKind(t *testing.T) {
	if _, err := contest.Decode(json.RawMessage(`{"at":"2026-12-20T09:00:00Z","kind":"nope","data":{}}`)); err == nil {
		t.Fatal("unknown kind decoded")
	}
}

type failingLog struct{}

func (failingLog) Append(json.RawMessage) error      { return errors.New("disk full") }
func (failingLog) AppendAll([]json.RawMessage) error { return errors.New("disk full") }

func TestNothingChangesWhenTheEventCannotBeLogged(t *testing.T) {
	store, err := contest.Open(failingLog{}, nil, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Record(contest.ContestCreated{Name: "Puzzle day"}); err == nil {
		t.Fatal("Record succeeded without logging")
	}
	assertState(t, store.State(), contest.State{})
}

func openStore(t *testing.T, dir string, now func() time.Time) *contest.Store {
	t.Helper()
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { log.Close() })
	store, err := contest.Open(log, lines, now)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestRecordedEventIsOnDiskAndBackAfterARestart(t *testing.T) {
	dir := t.TempDir()
	clock := t0
	now := func() time.Time { clock = clock.Add(time.Second); return clock }
	store := openStore(t, dir, now)
	for _, e := range setupEvents() {
		if _, err := store.Record(e.Payload); err != nil {
			t.Fatal(err)
		}
	}

	reader, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()
	if len(lines) != len(setupEvents()) {
		t.Fatalf("%d lines on disk, want %d", len(lines), len(setupEvents()))
	}

	restarted := openStore(t, dir, now)
	assertState(t, restarted.State(), store.State())
	if restarted.State().Contest.Name != "Puzzle day" || len(restarted.State().Teams) != 2 {
		t.Errorf("restarted state %+v", restarted.State())
	}
}

func TestLatestCorrectionByLaptopTimeGivesTheStart(t *testing.T) {
	events := setupEvents()
	events = append(events,
		contest.Event{At: at(20), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-10), Note: "second"}},
		contest.Event{At: at(10), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-20), Note: "first"}},
	)
	round := contest.Rebuild(events).Rounds[0]
	if !round.StartedAt.Equal(at(-10)) || round.StartNote != "second" {
		t.Errorf("start %v note %q", round.StartedAt, round.StartNote)
	}
}

func TestCorrectionOfARoundNotStartedChangesNothing(t *testing.T) {
	events := setupEvents()[:4]
	events = append(events, contest.Event{At: at(10), Payload: contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-10)}})
	if round := contest.Rebuild(events).Rounds[0]; round.Started() || round.StartCorrected {
		t.Errorf("round %+v", round)
	}
}

func TestRecordAllIsOneAtomicBatchOnDiskAndInTheState(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir, func() time.Time { return t0 })
	events, err := store.RecordAll(
		contest.ContestCreated{Name: "Puzzle day", Date: "2026-12-20"},
		contest.RoundAdded{RoundID: "r1", Name: "Solo", PieceTotal: 500, TimeLimitSeconds: 60},
		contest.TeamAdded{Number: 1, Names: "Anna", RoundID: "r1"},
	)
	if err != nil || len(events) != 3 {
		t.Fatalf("%v, %d events", err, len(events))
	}
	if len(store.State().Teams) != 1 {
		t.Errorf("state %+v", store.State())
	}
	if restarted := openStore(t, dir, func() time.Time { return t0 }); len(restarted.State().Teams) != 1 || restarted.State().Contest.Name != "Puzzle day" {
		t.Errorf("restarted state %+v", restarted.State())
	}
}

func TestRecordAllChangesNothingWhenTheBatchCannotBeLogged(t *testing.T) {
	store, err := contest.Open(failingLog{}, nil, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordAll(contest.ContestCreated{Name: "a"}, contest.ContestCreated{Name: "b"}); err == nil {
		t.Fatal("RecordAll succeeded without logging")
	}
	assertState(t, store.State(), contest.State{})
}
