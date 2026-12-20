package contest_test

import (
	"testing"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func TestScreenKeySurvivesTheLog(t *testing.T) {
	e := contest.Event{At: at(0), Payload: contest.ScreenKeyCreated{Key: "k3y"}}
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

func TestFirstScreenKeyStays(t *testing.T) {
	state := contest.Build(contest.Setup{}, []contest.Event{
		{At: at(2), Payload: contest.ScreenKeyCreated{Key: "second"}},
		{At: at(1), Payload: contest.ScreenKeyCreated{Key: "first"}},
	})
	if state.ScreenKey != "first" {
		t.Errorf("screen key %q, want first", state.ScreenKey)
	}
}
