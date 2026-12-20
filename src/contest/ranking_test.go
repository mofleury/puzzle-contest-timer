package contest_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func fin(id string, number, tapSeconds int) contest.FinishRecorded {
	return contest.FinishRecorded{FinishID: id, Number: number, TapTime: at(tapSeconds).Add(250 * time.Millisecond), Judge: "j1"}
}

func count(id string, number, pieces int, mode string, countedSeconds int) contest.CountRecorded {
	return contest.CountRecorded{ID: id, Number: number, Pieces: pieces, Mode: mode, Judge: "j1", CountedAt: at(countedSeconds)}
}

// run is a setup and the events logged over it.
type run struct {
	setup  contest.Setup
	events []contest.Event
}

func (r run) then(events ...contest.Event) run {
	return run{setup: r.setup, events: slices.Concat(r.events, events)}
}

func (r run) state() contest.State { return contest.Build(r.setup, r.events) }

// withTeams is the test setup with extra teams numbered from 3, then the payloads logged one second apart.
func withTeams(extra int, payloads ...contest.Payload) run {
	r := run{setup: testSetup(), events: startEvents()}
	for n := 3; n < 3+extra; n++ {
		r.setup = r.setup.WithTeam(n, "r1", fmt.Sprintf("T%d", n))
	}
	for i, p := range payloads {
		r.events = append(r.events, contest.Event{At: at(100 + i), Payload: p})
	}
	return r
}

func rank(r run) []contest.RankedTeam {
	return contest.Ranking(r.state(), "r1")
}

func ranks(rows []contest.RankedTeam) (numbers, rankValues []int) {
	for _, r := range rows {
		numbers = append(numbers, r.Number)
		rankValues = append(rankValues, r.Rank)
	}
	return
}

func assertInts(t *testing.T, name string, got, want []int) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestJudgeEventsSurviveTheLog(t *testing.T) {
	adjusted := fin("f1", 1, 70)
	adjusted.AdjustedTime = at(65)
	for _, p := range []contest.Payload{adjusted, fin("f2", 2, 80), contest.FinishCancelled{ID: "c1", FinishID: "f1", Judge: "j1"}, count("k1", 2, 40, "placed", 90)} {
		e := contest.Event{At: at(1), Payload: p}
		line, err := contest.Encode(e)
		if err != nil {
			t.Fatal(err)
		}
		got, err := contest.Decode(line)
		if err != nil {
			t.Fatal(err)
		}
		if got.Payload != p {
			t.Errorf("%s: got %+v, want %+v", line, got.Payload, p)
		}
	}
}

func TestFinishersRankByElapsedTimeFastestFirst(t *testing.T) {
	rows := rank(withTeams(0, fin("f1", 1, 304), fin("f2", 2, 204)))
	numbers, rankValues := ranks(rows)
	assertInts(t, "numbers", numbers, []int{2, 1})
	assertInts(t, "ranks", rankValues, []int{1, 2})
	if rows[0].Elapsed != 200*time.Second || !rows[0].Finished || rows[0].FinishID != "f2" {
		t.Errorf("row %+v", rows[0])
	}
}

func TestAdjustedTimeReplacesTheTapTime(t *testing.T) {
	adjusted := fin("f1", 1, 1000)
	adjusted.AdjustedTime = at(104)
	rows := rank(withTeams(0, adjusted, fin("f2", 2, 304)))
	numbers, _ := ranks(rows)
	assertInts(t, "numbers", numbers, []int{1, 2})
	if rows[0].Elapsed != 100*time.Second {
		t.Errorf("elapsed %v", rows[0].Elapsed)
	}
}

func TestCancelRemovesItsFinishEvenWhenItComesFirst(t *testing.T) {
	cancel := contest.FinishCancelled{ID: "c1", FinishID: "f1", Judge: "j1"}
	for name, payloads := range map[string][]contest.Payload{
		"after":  {fin("f1", 1, 304), cancel},
		"before": {cancel, fin("f1", 1, 304)},
	} {
		rows := rank(withTeams(0, payloads...))
		if rows[0].Finished || rows[0].Rank != 0 {
			t.Errorf("%s: row %+v", name, rows[0])
		}
	}
}

func TestElapsedIsTruncatedToTheSecondAndTiesShareARank(t *testing.T) {
	a, b := fin("f1", 1, 304), fin("f2", 2, 304)
	b.TapTime = at(304).Add(900 * time.Millisecond)
	rows := rank(withTeams(0, a, b))
	_, rankValues := ranks(rows)
	assertInts(t, "ranks", rankValues, []int{1, 1})
	if rows[1].Elapsed != 300*time.Second {
		t.Errorf("elapsed %v", rows[1].Elapsed)
	}
}

func TestPiecesPlacedFromPlacedAndRemaining(t *testing.T) {
	rows := rank(withTeams(1,
		count("k1", 1, 100, "placed", 90),
		count("k2", 2, 300, "remaining", 90),
		count("k3", 3, 900, "remaining", 90)))
	numbers, rankValues := ranks(rows)
	assertInts(t, "numbers", numbers, []int{2, 1, 3})
	assertInts(t, "ranks", rankValues, []int{1, 2, 3})
	if rows[0].PiecesPlaced != 200 || rows[2].PiecesPlaced != 0 || rows[0].CountID != "k2" {
		t.Errorf("rows %+v", rows)
	}
}

func TestLatestCountReplacesAnEarlierOne(t *testing.T) {
	rows := rank(withTeams(0, count("k2", 1, 100, "placed", 80), count("k1", 1, 150, "placed", 90)))
	if rows[0].PiecesPlaced != 150 {
		t.Errorf("row %+v", rows[0])
	}
}

func TestRanksAreOneTwoTwoFour(t *testing.T) {
	rows := rank(withTeams(2,
		fin("f1", 1, 204),
		fin("f2", 2, 304), fin("f3", 3, 304),
		fin("f4", 4, 404)))
	numbers, rankValues := ranks(rows)
	assertInts(t, "numbers", numbers, []int{1, 2, 3, 4})
	assertInts(t, "ranks", rankValues, []int{1, 2, 2, 4})
}

func TestFinishersThenCountedThenUnrankedByNumber(t *testing.T) {
	rows := rank(withTeams(3,
		count("k1", 1, 50, "placed", 90),
		fin("f1", 4, 304),
		count("k2", 3, 20, "placed", 90)))
	numbers, rankValues := ranks(rows)
	assertInts(t, "numbers", numbers, []int{4, 1, 3, 2, 5})
	assertInts(t, "ranks", rankValues, []int{1, 2, 3, 0, 0})
}

func TestShuffledMessagesAndLaptopTimesGiveTheSameRanking(t *testing.T) {
	adjusted := fin("f5", 5, 1000)
	adjusted.AdjustedTime = at(354)
	payloads := []contest.Payload{
		fin("f1", 1, 204), fin("f2", 2, 304), fin("f3", 3, 304), fin("f4", 4, 904), adjusted,
		contest.FinishCancelled{ID: "c1", FinishID: "f4", Judge: "j2"},
		count("k1", 4, 100, "placed", 80), count("k2", 4, 120, "placed", 90),
		count("k3", 6, 200, "remaining", 90), count("k4", 7, 120, "placed", 90),
	}
	setup := withTeams(5)
	want := rank(setup.then(judgeEvents(payloads, nil)...))
	if len(want) != 7 || want[0].Number != 1 {
		t.Fatalf("reference ranking %+v", want)
	}
	for seed := int64(1); seed <= 50; seed++ {
		r := rand.New(rand.NewSource(seed))
		events := judgeEvents(payloads, r)
		r.Shuffle(len(events), func(i, j int) { events[i], events[j] = events[j], events[i] })
		got := rank(setup.then(events...))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: got %+v, want %+v", seed, got, want)
		}
	}
}

func judgeEvents(payloads []contest.Payload, r *rand.Rand) []contest.Event {
	events := make([]contest.Event, len(payloads))
	for i, p := range payloads {
		laptop := at(100 + i)
		if r != nil {
			laptop = at(100 + r.Intn(1000))
		}
		events[i] = contest.Event{At: laptop, Payload: p}
	}
	return events
}
