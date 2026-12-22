package contest_test

import (
	"math/rand"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func accept(itemID, version string) contest.Payload {
	return contest.ItemAccepted{ItemID: itemID, Version: version}
}

func withdraw(itemID, version string) contest.Payload {
	return contest.ItemAcceptanceWithdrawn{ItemID: itemID, Version: version}
}

func retime(id, corrects string, seconds int) contest.Payload {
	return contest.FinishTimeCorrected{ID: id, FinishID: "f1", Corrects: corrects, Time: at(seconds)}
}

func renumber(id, corrects string, number int) contest.Payload {
	return contest.FinishNumberCorrected{ID: id, FinishID: "f1", Corrects: corrects, Number: number}
}

func TestAnAcceptanceCoversOnlyTheVersionItNames(t *testing.T) {
	late := map[string]string{"f1": contest.FlagLate}
	start := func(seconds int) contest.Payload {
		return contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(seconds)}
	}
	for _, c := range []struct {
		name      string
		decisions []contest.Event
		want      map[string]string
	}{
		{"accepted", []contest.Event{ev(6000, accept("f1", "f1"))}, nil},
		{"then its time corrected, still late", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, retime("t1", "f1", 5490))}, late},
		{"then accepted again", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, retime("t1", "f1", 5490)), ev(6200, accept("f1", "t1"))}, nil},
		{"then its number corrected", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, renumber("n1", "f1", 2))}, late},
		{"an older version accepted after the correction", []contest.Event{ev(6100, retime("t1", "f1", 5490)), ev(6200, accept("f1", "f1"))}, late},
		{"the correction undone", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, retime("t1", "f1", 5490)), ev(6200, retime("t2", "t1", 5500))}, late},
		{"the undone correction accepted", []contest.Event{ev(6100, retime("t1", "f1", 5490)), ev(6200, retime("t2", "t1", 5500)), ev(6300, accept("f1", "t2"))}, nil},
		{"accepted by a clock moved back before the correction", []contest.Event{ev(6100, retime("t1", "f1", 5490)), ev(5900, accept("f1", "t1"))}, nil},
		{"withdrawn", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, withdraw("f1", "f1"))}, late},
		{"an older version's acceptance withdrawn", []contest.Event{ev(6000, retime("t1", "f1", 5490)), ev(6100, accept("f1", "t1")), ev(6200, withdraw("f1", "f1"))}, nil},
		{"no version named", []contest.Event{ev(6000, accept("f1", ""))}, late},
		{"the round's start corrected, still late", []contest.Event{ev(6000, accept("f1", "f1")), ev(6100, start(14))}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			events := withTeams(0, fin("f1", 1, 5500)).then(c.decisions...)
			assertCodes(t, events, c.want)
			finished := row(t, events, 1).Finished || row(t, events, 2).Finished
			if finished != (c.want == nil) {
				t.Errorf("in the ranking: %v, flags wanted %v", finished, c.want)
			}
		})
	}

	renumbered := withTeams(0, fin("f1", 1, 5500)).then(ev(6000, accept("f1", "f1")), ev(6100, renumber("n1", "f1", 2)))
	if flag := flagOf(t, renumbered, "f1"); flag.Number != 2 {
		t.Errorf("flagged under number %d, want 2", flag.Number)
	}
}

func TestTheChainOfCorrectionsGivesTheValuesWhateverTheClockAndTheLogOrder(t *testing.T) {
	base := withTeams(0, fin("f1", 99, 204))
	decisions := []contest.Event{
		ev(900, renumber("n1", "f1", 1)),
		ev(800, retime("t1", "n1", 604)),
		ev(700, retime("t2", "t1", 504)),
		ev(600, renumber("n2", "t2", 2)),
		ev(500, accept("f1", "n2")),
	}
	for seed := int64(0); seed < 20; seed++ {
		rand.New(rand.NewSource(seed)).Shuffle(len(decisions), func(i, j int) { decisions[i], decisions[j] = decisions[j], decisions[i] })
		events := base.then(decisions...)
		if r := row(t, events, 2); !r.Finished || r.Elapsed != 500*time.Second {
			t.Fatalf("seed %d: team 2 %+v", seed, r)
		}
		state := events.state()
		if version := state.Version("f1"); version != "n2" {
			t.Fatalf("seed %d: version %q, want n2", seed, version)
		}
		if !state.Decisions["f1"].Accepted {
			t.Fatalf("seed %d: the acceptance of the last version is not in effect", seed)
		}
	}
}

func TestAnItemNeverCorrectedHasItsOwnIDAsVersion(t *testing.T) {
	state := withTeams(0, fin("f1", 1, 204), count("k1", 2, 10, "placed", 5500), contest.FinishDiscarded{FinishID: "f1"}).state()
	for _, id := range []string{"f1", "k1"} {
		if version := state.Version(id); version != id {
			t.Errorf("%s has version %q", id, version)
		}
	}
}

func TestACorruptLogWhoseCorrectionsLoopStillBuilds(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 204)).then(ev(300, retime("f1", "f1", 304)), ev(310, retime("t1", "t1", 404)))
	if r := row(t, events, 1); r.Elapsed != 300*time.Second {
		t.Errorf("row %+v", r)
	}
}

func TestItemHistoryShowsTheDecisionsTheStateApplies(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 5500)).then(
		ev(6000, accept("f1", "f1")),
		ev(6300, retime("t1", "f1", 5490)),
		ev(6200, retime("t2", "t1", 5480)),
		ev(6400, accept("f1", "t1")),
		ev(6100, accept("f1", "t2")),
	)
	assertCodes(t, events, nil)
	inEffect := map[contest.Payload]bool{retime("t2", "t1", 5480): true, accept("f1", "t2"): true}
	for _, entry := range contest.ItemHistory(events.events, "f1") {
		if entry.Decision == "" {
			continue
		}
		if entry.Current != inEffect[entry.Event.Payload] || entry.NoEffect() == entry.Current {
			t.Errorf("%+v: in effect %v", entry.Event.Payload, entry.Current)
		}
	}
}
