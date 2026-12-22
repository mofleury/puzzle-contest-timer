package contest_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/contesttest"
)

// duoThenSolo lists round r2, Duo, before r1, Solo: Duo has teams 21 and 22, starts at at(1000) and ends at at(8200);
// Solo, with teams 1 to 4, ends at at(5404). A third round, r3, never starts.
func duoThenSolo(payloads ...contest.Payload) run {
	r := withTeams(2, payloads...)
	solo := r.setup.Rounds[0]
	r.setup.Rounds = []contest.RoundSetup{
		{ID: "r2", Name: "Duo", PieceTotal: 1000, TimeLimitSeconds: 7200}, solo,
		{ID: "r3", Name: "Trio", PieceTotal: 1000, TimeLimitSeconds: 7200},
	}
	r.setup = contesttest.WithTeam(r.setup, 22, "r2", "Duo B")
	r.setup = contesttest.WithTeam(r.setup, 21, "r2", "Duo A")
	r.setup = contesttest.WithTeam(r.setup, 31, "r3", "Trio A")
	return r.then(ev(1000, contest.RoundStarted{RoundID: "r2"}))
}

func toDoLines(toDo contest.ToDo) []string {
	var lines []string
	for _, line := range toDo.Lines {
		text := line.RoundID + ":"
		if line.Flag != nil {
			text += " " + line.Flag.Code + " " + line.Flag.ReportID
		}
		for _, team := range line.NoResult {
			text += fmt.Sprintf(" %d", team.Number)
		}
		lines = append(lines, text)
	}
	return lines
}

func assertToDo(t *testing.T, toDo contest.ToDo, want ...string) {
	t.Helper()
	if got := toDoLines(toDo); !reflect.DeepEqual(got, want) {
		t.Errorf("to-do lines\n got %q\nwant %q", got, want)
	}
	if toDo.Total() != len(want) {
		t.Errorf("total %d, want %d", toDo.Total(), len(want))
	}
}

func TestToDoListsUnknownNumbersThenEachRoundInTheSetupsOrderItsTeamsWithNoResultLast(t *testing.T) {
	events := duoThenSolo(
		fin("late", 1, 6000),
		fin("dup", 2, 400), fin("first", 2, 300),
		fin("unknownLater", 77, 7000), count("unknown", 78, 5, "placed", 200),
		count("early", 21, 5, "placed", 5000),
	)
	toDo := contest.ToDoAt(events.state(), at(8200))
	assertToDo(t, toDo, ": unknown unknown", ": unknown unknownLater", "r2: early early", "r2: 22", "r1: dup dup", "r1: late late", "r1: 3 4")

	for roundID, want := range map[string]contest.ToDoCount{
		"":   {Lines: 2, Flags: 2},
		"r2": {Lines: 2, Flags: 1, TeamsWithNoResult: 1},
		"r1": {Lines: 3, Flags: 2, TeamsWithNoResult: 2},
		"r3": {},
	} {
		if got := toDo.InRound(roundID); got != want {
			t.Errorf("round %q counts %+v, want %+v", roundID, got, want)
		}
	}
}

func TestTeamsWithNoResultAreToDoFromTheMomentTheirRoundsTimeLimitIsReached(t *testing.T) {
	state := duoThenSolo(fin("f1", 1, 300)).state()
	for _, c := range []struct {
		name string
		now  time.Time
		want []string
	}{
		{"just before the first limit", at(5404).Add(-time.Nanosecond), nil},
		{"at the first limit", at(5404), []string{"r1: 2 3 4"}},
		{"just before the second limit", at(8200).Add(-time.Nanosecond), []string{"r1: 2 3 4"}},
		{"at the second limit", at(8200), []string{"r2: 21 22", "r1: 2 3 4"}},
		{"long after", at(1000000), []string{"r2: 21 22", "r1: 2 3 4"}},
	} {
		t.Run(c.name, func(t *testing.T) { assertToDo(t, contest.ToDoAt(state, c.now), c.want...) })
	}
}

func TestATeamLeavesTheTeamsWithNoResultWithAResultOrAFlagAndComesBackWithout(t *testing.T) {
	over := at(5404)
	events := withTeams(2, fin("f1", 1, 300), count("k2", 2, 100, "placed", 5404), fin("late", 3, 5500))
	assertToDo(t, contest.ToDoAt(events.state(), over), "r1: late late", "r1: 4")

	events = events.then(ev(6000, contest.CountAdded{ID: "o4", Number: 4, Pieces: 10, Mode: "placed"}))
	assertToDo(t, contest.ToDoAt(events.state(), over), "r1: late late")

	events = events.then(ev(6001, contest.FinishDiscarded{FinishID: "late"}), ev(6002, contest.FinishDiscarded{FinishID: "f1"}))
	assertToDo(t, contest.ToDoAt(events.state(), over), "r1: 1 3")
}

func TestAStartCorrectedLaterPutsTheTimeLimitOff(t *testing.T) {
	events := withTeams(0).then(ev(5500, contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(200)}))
	assertToDo(t, contest.ToDoAt(events.state(), at(5500)))
	assertToDo(t, contest.ToDoAt(events.state(), at(5600)), "r1: 1 2")
}

func TestARoundIsOverFromTheMomentItsTimeLimitIsReached(t *testing.T) {
	round := contest.Round{TimeLimit: 90 * time.Minute, StartedAt: at(4)}
	if !round.LimitEnd().Equal(at(5404)) {
		t.Errorf("limit end %v", round.LimitEnd())
	}
	for _, c := range []struct {
		now  time.Time
		want contest.Stage
	}{
		{at(0), contest.StageRunning},
		{at(4), contest.StageRunning},
		{at(5404).Add(-time.Nanosecond), contest.StageRunning},
		{at(5404), contest.StageOver},
		{at(5405), contest.StageOver},
	} {
		if got := round.Stage(c.now); got != c.want {
			t.Errorf("at %v: %s, want %s", c.now, got, c.want)
		}
	}
	waiting := contest.Round{TimeLimit: 90 * time.Minute}
	if waiting.Stage(at(1000000)) != contest.StageWaiting || !waiting.LimitEnd().IsZero() {
		t.Errorf("round not started: %s, limit end %v", waiting.Stage(at(1000000)), waiting.LimitEnd())
	}
}

func TestAFinishIsLateAWholeSecondOverTheLimitAndACountEarlyUntilTheLimit(t *testing.T) {
	limitEnd := at(5404)
	finish := func(at time.Time) contest.Payload {
		return contest.FinishRecorded{FinishID: "x", Number: 1, TapTime: at, Judge: "j1"}
	}
	counted := func(at time.Time) contest.Payload {
		return contest.CountRecorded{ID: "x", Number: 1, Pieces: 5, Mode: "placed", Judge: "j1", CountedAt: at}
	}
	for _, c := range []struct {
		name   string
		report contest.Payload
		want   map[string]string
	}{
		{"finish within the second after the limit", finish(limitEnd.Add(999 * time.Millisecond)), nil},
		{"finish one second after the limit", finish(limitEnd.Add(time.Second)), map[string]string{"x": contest.FlagLate}},
		{"count just before the limit", counted(limitEnd.Add(-time.Nanosecond)), map[string]string{"x": contest.FlagEarly}},
		{"count at the limit", counted(limitEnd), nil},
	} {
		t.Run(c.name, func(t *testing.T) { assertCodes(t, withTeams(0, c.report), c.want) })
	}
}
