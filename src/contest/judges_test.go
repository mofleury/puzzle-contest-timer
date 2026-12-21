package contest_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
)

func TestSignInEventsSurviveTheLog(t *testing.T) {
	for _, p := range []contest.Payload{
		contest.JudgePinSet{Pin: "012345"},
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "abc"},
		contest.JudgeSignedIn{JudgeID: "j2", Name: "Paul", TokenHash: "def", Route: contest.RouteInternet},
		contest.JudgeSignedOut{JudgeID: "j1"},
	} {
		e := contest.Event{At: at(1), Payload: p}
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

func TestLatestPinByLaptopTimeWins(t *testing.T) {
	state := contest.Build(contest.Setup{}, []contest.Event{
		ev(2, contest.JudgePinSet{Pin: "222222"}),
		ev(1, contest.JudgePinSet{Pin: "111111"}),
	})
	if state.JudgePin != "222222" {
		t.Errorf("PIN %q, want 222222", state.JudgePin)
	}
}

func TestSignedOutJudgeLeavesTheSignedInList(t *testing.T) {
	state := contest.Build(contest.Setup{}, []contest.Event{
		ev(1, contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "h1"}),
		ev(2, contest.JudgeSignedIn{JudgeID: "j2", Name: "Léa", TokenHash: "h2"}),
		ev(3, contest.JudgeSignedOut{JudgeID: "j1"}),
		ev(4, contest.JudgeSignedOut{JudgeID: "nobody"}),
	})
	want := []contest.Judge{{ID: "j2", Name: "Léa", TokenHash: "h2", SignedInAt: at(2)}}
	if got := contest.SignedInJudges(state); !reflect.DeepEqual(got, want) {
		t.Errorf("signed in: got %+v, want %+v", got, want)
	}
	judge, ok := contest.JudgeByTokenHash(state, "h1")
	if !ok || !judge.SignedOut {
		t.Errorf("token h1: got %+v, %v, want j1 signed out", judge, ok)
	}
	if _, ok := contest.JudgeByTokenHash(state, "h3"); ok {
		t.Error("unknown token found")
	}
}

func TestAJudgeKeepsTheRouteOfTheirSignInAndAnOldSignInHasNone(t *testing.T) {
	state := contest.Build(contest.Setup{}, []contest.Event{
		ev(1, contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "h1", Route: contest.RouteInternet}),
		ev(2, contest.JudgeSignedIn{JudgeID: "j2", Name: "Paul", TokenHash: "h2", Route: contest.RouteLocal}),
		ev(3, contest.JudgeSignedIn{JudgeID: "j3", Name: "Anna", TokenHash: "h3"}),
	})
	for id, want := range map[string]string{"j1": contest.RouteInternet, "j2": contest.RouteLocal, "j3": ""} {
		if got := state.Judges[id].Route; got != want {
			t.Errorf("%s: route %q, want %q", id, got, want)
		}
	}
}

func TestMessagesKeepEveryJudgeItemByItsOwnID(t *testing.T) {
	first := contest.FinishCancelled{ID: "c1", FinishID: "f1", Judge: "j1"}
	second := contest.FinishCancelled{ID: "c2", FinishID: "f1", Judge: "j1"}
	finish := contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: at(100), Judge: "j1"}
	count := contest.CountRecorded{ID: "n1", Number: 2, Pieces: 10, Mode: contest.CountPlaced, Judge: "j1", CountedAt: at(200)}
	state := contest.Build(contest.Setup{}, []contest.Event{ev(1, finish), ev(2, first), ev(3, second), ev(4, count)})
	want := map[string]contest.Payload{"f1": finish, "c1": first, "c2": second, "n1": count}
	if !reflect.DeepEqual(state.Messages, want) {
		t.Errorf("messages: got %+v, want %+v", state.Messages, want)
	}
}

func TestRecordFromSeesTheStateAndWritesNothingWhenItPicksNothing(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir, func() time.Time { return t0 })
	pick := func(state contest.State) []contest.Payload {
		if state.JudgePin != "" {
			return nil
		}
		return []contest.Payload{contest.JudgePinSet{Pin: "123456"}}
	}
	for range 2 {
		state, err := store.RecordFrom(pick)
		if err != nil {
			t.Fatal(err)
		}
		if state.JudgePin != "123456" {
			t.Fatalf("PIN %q after RecordFrom", state.JudgePin)
		}
	}
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	log.Close()
	if len(lines) != 1 {
		t.Errorf("%d lines logged, want 1", len(lines))
	}
}
