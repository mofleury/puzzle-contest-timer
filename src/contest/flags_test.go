package contest_test

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The setup's round r1 starts at at(4) with a 90 min limit: the limit ends at at(5404).

func ev(seconds int, p contest.Payload) contest.Event {
	return contest.Event{At: at(seconds), Payload: p}
}

func by(judge string, f contest.FinishRecorded) contest.FinishRecorded {
	f.Judge = judge
	return f
}

func assertCodes(t *testing.T, events run, want map[string]string) {
	t.Helper()
	got := map[string]string{}
	for id, f := range contest.FlagByReport(events.state()) {
		got[id] = f.Code
	}
	if len(want) == 0 && len(got) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("flags: got %v, want %v", got, want)
	}
}

func flagOf(t *testing.T, events run, reportID string) contest.Flag {
	t.Helper()
	f, ok := contest.FlagByReport(events.state())[reportID]
	if !ok {
		t.Fatalf("%s not flagged", reportID)
	}
	return f
}

func row(t *testing.T, events run, number int) contest.RankedTeam {
	t.Helper()
	for _, r := range rank(events) {
		if r.Number == number {
			return r
		}
	}
	t.Fatalf("team %d not in the ranking", number)
	return contest.RankedTeam{}
}

func TestDupKeepsTheEarliestFinishAndFlagsTheOthers(t *testing.T) {
	events := withTeams(0, by("j2", fin("f2", 1, 304)), fin("f1", 1, 204))
	assertCodes(t, events, map[string]string{"f2": contest.FlagDup})
	flag := flagOf(t, events, "f2")
	want := contest.FlagOther{ReportKind: contest.ReportFinish, ReportID: "f1", Judge: "j1", Time: at(204).Add(250 * time.Millisecond), Elapsed: 200 * time.Second}
	if flag.Number != 1 || flag.ReportKind != contest.ReportFinish || flag.RoundID != "r1" || flag.Judge != "j2" || flag.Other != want {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); r.FinishID != "f1" || r.Elapsed != 200*time.Second || r.Rank != 1 {
		t.Errorf("row %+v", r)
	}
}

func TestUnknownNumberIsInNoRanking(t *testing.T) {
	events := withTeams(0, fin("f1", 99, 204), count("k1", 98, 10, "placed", 5500))
	assertCodes(t, events, map[string]string{"f1": contest.FlagUnknown, "k1": contest.FlagUnknown})
	if flag := flagOf(t, events, "f1"); flag.Number != 99 || flag.RoundID != "" {
		t.Errorf("flag %+v", flag)
	}
	numbers, rankValues := ranks(rank(events))
	assertInts(t, "numbers", numbers, []int{1, 2})
	assertInts(t, "ranks", rankValues, []int{0, 0})
}

func TestLateFinishIsOutOfTheRankingAndItsCountIsNotFlagged(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 5500), count("k1", 1, 100, "placed", 5600), fin("f2", 2, 5404))
	assertCodes(t, events, map[string]string{"f1": contest.FlagLate})
	flag := flagOf(t, events, "f1")
	if flag.Elapsed != 5496*time.Second || flag.TimeLimit != 90*time.Minute || !flag.LimitEnd.Equal(at(5404)) {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); r.Finished || !r.Counted || r.CountID != "k1" || r.Rank != 2 {
		t.Errorf("late team %+v", r)
	}
	if r := row(t, events, 2); !r.Finished || r.Elapsed != 5400*time.Second || r.Rank != 1 {
		t.Errorf("finish at the limit %+v", r)
	}
}

func TestFinishBeforeTheStartIsOutOfTheRankingAndItsCountIsNotFlagged(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 2), count("k1", 1, 100, "placed", 5600), fin("f2", 2, 304))
	assertCodes(t, events, map[string]string{"f1": contest.FlagBeforeStart})
	if flag := flagOf(t, events, "f1"); !flag.Start.Equal(at(4)) || flag.ReportKind != contest.ReportFinish || flag.RoundID != "r1" {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); r.Finished || !r.Counted || r.CountID != "k1" || r.Rank != 2 {
		t.Errorf("team finishing before the start %+v", r)
	}
	if r := row(t, events, 2); !r.Finished || r.Rank != 1 {
		t.Errorf("finisher %+v", r)
	}
}

func TestFinishesAfterTheStartCountWhateverTheFinishesBeforeIt(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 1), fin("f2", 1, 2), fin("f3", 1, 304), fin("f4", 1, 404))
	assertCodes(t, events, map[string]string{"f1": contest.FlagBeforeStart, "f2": contest.FlagBeforeStart, "f4": contest.FlagDup})
	if flag := flagOf(t, events, "f4"); flag.Other.ReportID != "f3" {
		t.Errorf("dup flag %+v", flag)
	}
	if r := row(t, events, 1); r.FinishID != "f3" || r.Elapsed != 300*time.Second {
		t.Errorf("row %+v", r)
	}
}

func TestFinishBeforeTheStartClearsWithACorrection(t *testing.T) {
	early := withTeams(0, fin("f1", 1, 2))
	for _, c := range []struct {
		name    string
		events  run
		elapsed time.Duration
	}{
		{"time corrected", early.then(ev(200, contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "f1", Time: at(604)})), 600 * time.Second},
		{"start corrected", early.then(ev(200, contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(-98)})), 100 * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			assertCodes(t, c.events, nil)
			if r := row(t, c.events, 1); !r.Finished || r.Elapsed != c.elapsed {
				t.Errorf("row %+v", r)
			}
		})
	}
}

func TestSeveralCountsKeepTheLatestByPhoneTime(t *testing.T) {
	events := withTeams(0, count("k1", 1, 150, "placed", 5600), count("k2", 1, 100, "placed", 5500))
	assertCodes(t, events, map[string]string{"k2": contest.FlagCounted})
	want := contest.FlagOther{ReportKind: contest.ReportCount, ReportID: "k1", Judge: "j1", Time: at(5600), Pieces: 150, Mode: "placed"}
	if flag := flagOf(t, events, "k2"); flag.Other != want {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); r.PiecesPlaced != 150 || r.CountID != "k1" {
		t.Errorf("row %+v", r)
	}
}

func TestCountForATeamWithAFinishIsIgnored(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 204), count("k1", 1, 100, "placed", 5500))
	assertCodes(t, events, map[string]string{"k1": contest.FlagHasFinish})
	if flag := flagOf(t, events, "k1"); flag.Other.ReportID != "f1" || flag.Other.Elapsed != 200*time.Second {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); !r.Finished || r.Counted {
		t.Errorf("row %+v", r)
	}
}

func TestCountBeforeTheTimeLimitCounts(t *testing.T) {
	events := withTeams(0, count("k1", 1, 100, "placed", 1000))
	assertCodes(t, events, map[string]string{"k1": contest.FlagEarly})
	if flag := flagOf(t, events, "k1"); !flag.LimitEnd.Equal(at(5404)) || !flag.Time.Equal(at(1000)) {
		t.Errorf("flag %+v", flag)
	}
	if r := row(t, events, 1); !r.Counted || r.PiecesPlaced != 100 || r.Rank != 1 {
		t.Errorf("row %+v", r)
	}
}

func TestDiscardAndRestore(t *testing.T) {
	dup := withTeams(0, fin("f1", 1, 204), fin("f2", 1, 304))
	counts := withTeams(0, count("k1", 1, 150, "placed", 5500), count("k2", 1, 100, "placed", 5600))
	for _, c := range []struct {
		name      string
		events    run
		want      map[string]string
		wantRowID string
	}{
		{"discard the later finish", dup.then(ev(200, contest.FinishDiscarded{FinishID: "f2", Note: "double tap"})), nil, "f1"},
		{"discard the earlier finish", dup.then(ev(200, contest.FinishDiscarded{FinishID: "f1"})), nil, "f2"},
		{"restore a finish", dup.then(ev(200, contest.FinishDiscarded{FinishID: "f2"}), ev(210, contest.FinishRestored{FinishID: "f2"})),
			map[string]string{"f2": contest.FlagDup}, "f1"},
		{"discard the counting count", counts.then(ev(200, contest.CountDiscarded{CountID: "k2"})), nil, "k1"},
		{"restore a count", counts.then(ev(200, contest.CountDiscarded{CountID: "k2"}), ev(210, contest.CountRestored{CountID: "k2"})),
			map[string]string{"k1": contest.FlagCounted}, "k2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			assertCodes(t, c.events, c.want)
			if r := row(t, c.events, 1); r.FinishID+r.CountID != c.wantRowID {
				t.Errorf("row %+v", r)
			}
		})
	}
}

func TestNumberCorrectionMakesTheFinishCountForThatTeam(t *testing.T) {
	events := withTeams(0, fin("f1", 99, 204), contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 2, Note: "badge misread"})
	assertCodes(t, events, nil)
	if r := row(t, events, 2); r.FinishID != "f1" || r.Rank != 1 {
		t.Errorf("row %+v", r)
	}
}

func TestTimeCorrectionReplacesTheAdjustedTime(t *testing.T) {
	late := fin("f1", 1, 5500)
	late.AdjustedTime = at(5490)
	events := withTeams(0, late, contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "f1", Time: at(1004)})
	assertCodes(t, events, nil)
	if r := row(t, events, 1); r.Elapsed != 1000*time.Second || !r.Finished {
		t.Errorf("row %+v", r)
	}
	finish := contest.LiveFinishes(events.state())[0]
	if !finish.TapTime.Equal(late.TapTime) || !finish.TimeChanged || !finish.Time.Equal(at(1004)) {
		t.Errorf("finish %+v", finish)
	}
}

func TestAcceptedLateFinishRanksAfterTheFinishersAndItsCountIsIgnored(t *testing.T) {
	events := withTeams(1,
		fin("f1", 1, 5500), count("k1", 1, 400, "placed", 5600),
		fin("f2", 2, 5000),
		count("k3", 3, 450, "placed", 5600),
		contest.ReportAccepted{ReportID: "f1", Version: "f1", Note: "judge was late to tap"})
	assertCodes(t, events, nil)
	rows := rank(events)
	numbers, rankValues := ranks(rows)
	assertInts(t, "numbers", numbers, []int{2, 1, 3})
	assertInts(t, "ranks", rankValues, []int{1, 2, 3})
	if !rows[1].Finished || !rows[1].LateAccepted || rows[1].Counted || rows[1].Elapsed != 5496*time.Second {
		t.Errorf("accepted late row %+v", rows[1])
	}
}

func TestAcceptedEarlyCountIsNoLongerFlagged(t *testing.T) {
	events := withTeams(0, count("k1", 1, 100, "placed", 1000), contest.ReportAccepted{ReportID: "k1", Version: "k1"})
	assertCodes(t, events, nil)
	if r := row(t, events, 1); r.PiecesPlaced != 100 {
		t.Errorf("row %+v", r)
	}
}

func TestWithdrawnAcceptanceFlagsTheReportAgain(t *testing.T) {
	events := withTeams(1, fin("f1", 1, 5500), count("k2", 2, 100, "placed", 1000)).then(
		ev(6000, contest.ReportAccepted{ReportID: "f1", Version: "f1"}),
		ev(6001, contest.ReportAccepted{ReportID: "k2", Version: "k2"}),
		ev(6100, contest.ReportAcceptanceWithdrawn{ReportID: "f1", Version: "f1", Note: "undo"}),
		ev(6101, contest.ReportAcceptanceWithdrawn{ReportID: "k2", Version: "k2"}),
	)
	assertCodes(t, events, map[string]string{"f1": contest.FlagLate, "k2": contest.FlagEarly})
	if r := row(t, events, 1); r.Finished {
		t.Errorf("team 1 still ranks with its withdrawn late finish: %+v", r)
	}
}

func TestFinishAddedByTheOrganizerCounts(t *testing.T) {
	events := withTeams(0, contest.FinishAdded{FinishID: "o1", Number: 2, Time: at(404), Note: "paper list"})
	assertCodes(t, events, nil)
	if r := row(t, events, 2); r.FinishID != "o1" || r.Elapsed != 400*time.Second {
		t.Errorf("row %+v", r)
	}
	if f := reportOf(t, events, "o1"); f.Judge != contest.Organizer {
		t.Errorf("finish %+v", f)
	}
}

func TestCountAddedByTheOrganizerReplacesTheJudgesCounts(t *testing.T) {
	events := withTeams(0, count("k1", 1, 150, "placed", 5500), count("k2", 1, 100, "placed", 7000)).then(
		ev(6000, contest.CountAdded{ID: "o1", Number: 1, Pieces: 300, Mode: "remaining"}))
	assertCodes(t, events, nil)
	if r := row(t, events, 1); r.CountID != "o1" || r.PiecesPlaced != 200 {
		t.Errorf("row %+v", r)
	}
	if c := reportOf(t, events, "o1"); c.Judge != contest.Organizer || !c.Time.Equal(at(6000)) {
		t.Errorf("count %+v", c)
	}
}

func TestTheLatestDiscardByLaptopTimeAndTheLastCorrectionOfTheChainWinWhateverTheLogOrder(t *testing.T) {
	judge := withTeams(1, fin("f1", 1, 204), fin("f2", 98, 304), count("k1", 3, 100, "placed", 5500))
	decisions := []contest.Event{
		ev(300, contest.FinishDiscarded{FinishID: "f1"}),
		ev(400, contest.FinishRestored{FinishID: "f1"}),
		ev(500, contest.FinishNumberCorrected{ID: "n1", FinishID: "f2", Corrects: "f2", Number: 99}),
		ev(600, contest.FinishNumberCorrected{ID: "n2", FinishID: "f2", Corrects: "n1", Number: 2}),
		ev(700, contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "f1", Time: at(604)}),
		ev(650, contest.FinishTimeCorrected{ID: "t2", FinishID: "f1", Corrects: "t1", Time: at(504)}),
		ev(800, contest.CountDiscarded{CountID: "k1"}),
		ev(750, contest.CountRestored{CountID: "k1"}),
	}
	reversed := slices.Clone(decisions)
	slices.Reverse(reversed)
	for name, order := range map[string][]contest.Event{"forward": decisions, "reversed": reversed} {
		t.Run(name, func(t *testing.T) {
			events := judge.then(order...)
			assertCodes(t, events, nil)
			rows := rank(events)
			numbers, rankValues := ranks(rows)
			assertInts(t, "numbers", numbers, []int{2, 1, 3})
			assertInts(t, "ranks", rankValues, []int{1, 2, 0})
			if rows[1].Elapsed != 500*time.Second {
				t.Errorf("team 1 %+v", rows[1])
			}
		})
	}
}

func TestEqualLaptopTimesFallBackToLogOrder(t *testing.T) {
	events := withTeams(0, fin("f1", 1, 204))
	events = events.then(ev(300, contest.FinishDiscarded{FinishID: "f1"}), ev(300, contest.FinishRestored{FinishID: "f1"}))
	if r := row(t, events, 1); !r.Finished {
		t.Errorf("row %+v", r)
	}
}

func TestJudgesCancelRemovesTheFinishWhateverWasDecided(t *testing.T) {
	decisions := []contest.Event{
		ev(200, contest.FinishDiscarded{FinishID: "f1"}),
		ev(210, contest.FinishRestored{FinishID: "f1"}),
		ev(220, contest.ReportAccepted{ReportID: "f1", Version: "f1"}),
		ev(230, contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 2}),
		ev(240, contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "n1", Time: at(304)}),
	}
	for name, cancelAt := range map[string]int{"cancel after the decisions": 900, "cancel before the decisions": 150} {
		t.Run(name, func(t *testing.T) {
			events := withTeams(0, fin("f1", 1, 5500)).then(decisions...)
			events = events.then(ev(cancelAt, contest.FinishCancelled{ID: "c1", FinishID: "f1", Judge: "j1"}),
				ev(1000, contest.FinishRestored{FinishID: "f1"}))
			assertCodes(t, events, nil)
			_, rankValues := ranks(rank(events))
			assertInts(t, "ranks", rankValues, []int{0, 0})
		})
	}
}

func TestFlagsClearOrAppearWhenTheFactsChange(t *testing.T) {
	t.Run("a start correction brings a late finish within the limit", func(t *testing.T) {
		events := withTeams(0, fin("f1", 1, 5500))
		assertCodes(t, events, map[string]string{"f1": contest.FlagLate})
		events = events.then(ev(6000, contest.RoundStartCorrected{RoundID: "r1", StartedAt: at(200), Note: "Start pressed late"}))
		assertCodes(t, events, nil)
		if r := row(t, events, 1); r.Elapsed != 5300*time.Second {
			t.Errorf("row %+v", r)
		}
	})
	t.Run("a team added makes an unknown number known", func(t *testing.T) {
		events := withTeams(0, fin("f1", 9, 204))
		assertCodes(t, events, map[string]string{"f1": contest.FlagUnknown})
		events.setup = events.setup.WithTeam(9, "r1", "Late entry")
		assertCodes(t, events, nil)
		if r := row(t, events, 9); r.FinishID != "f1" || r.Rank != 1 {
			t.Errorf("row %+v", r)
		}
	})
	t.Run("a number corrected onto a team that finished raises dup", func(t *testing.T) {
		events := withTeams(0, fin("f1", 1, 204), fin("f2", 2, 304))
		assertCodes(t, events, nil)
		events = events.then(ev(400, contest.FinishNumberCorrected{ID: "n1", FinishID: "f2", Corrects: "f2", Number: 1}))
		assertCodes(t, events, map[string]string{"f2": contest.FlagDup})
		if flag := flagOf(t, events, "f2"); flag.Number != 1 || flag.Other.ReportID != "f1" {
			t.Errorf("flag %+v", flag)
		}
	})
}

func TestRoundFlagsListsOneRoundsFlags(t *testing.T) {
	events := withTeams(0, fin("f1", 99, 204), fin("f2", 1, 204), fin("f3", 1, 304))
	state := events.state()
	if flags := contest.RoundFlags(state, "r1"); len(flags) != 1 || flags[0].ReportID != "f3" {
		t.Errorf("r1 flags %+v", flags)
	}
	if flags := contest.RoundFlags(state, ""); len(flags) != 1 || flags[0].ReportID != "f1" {
		t.Errorf("flags with no round %+v", flags)
	}
}

func TestDecisionEventsSurviveTheLog(t *testing.T) {
	for _, p := range []contest.Payload{
		contest.FinishDiscarded{FinishID: "f1", Note: "double tap"},
		contest.FinishRestored{FinishID: "f1"},
		contest.CountDiscarded{CountID: "k1", Note: "n"},
		contest.CountRestored{CountID: "k1"},
		contest.FinishNumberCorrected{ID: "n1", FinishID: "f1", Corrects: "f1", Number: 7, Note: "n"},
		contest.FinishTimeCorrected{ID: "t1", FinishID: "f1", Corrects: "n1", Time: at(300), Note: "n"},
		contest.ReportAccepted{ReportID: "k1", Version: "k1", Note: "n"},
		contest.ReportAcceptanceWithdrawn{ReportID: "k1", Version: "k1", Note: "n"},
		contest.FinishAdded{FinishID: "o1", Number: 3, Time: at(400), Note: "paper list"},
		contest.CountAdded{ID: "o2", Number: 3, Pieces: 20, Mode: "remaining", Note: "n"},
	} {
		line, err := contest.Encode(contest.Event{At: at(1), Payload: p})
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

func TestShuffledMessagesAndDecisionsGiveTheSameRankingAndFlags(t *testing.T) {
	adjusted := fin("f5", 5, 1000)
	adjusted.AdjustedTime = at(354)
	payloads := []contest.Payload{
		fin("f1", 1, 204), fin("f2", 2, 304), fin("f3", 3, 304), fin("f4", 4, 904), adjusted,
		by("j2", fin("f6", 1, 404)), fin("f7", 6, 5600), fin("f8", 99, 1004),
		contest.FinishCancelled{ID: "c1", FinishID: "f4", Judge: "j1"},
		count("k1", 4, 100, "placed", 5500), count("k2", 4, 120, "placed", 5600),
		count("k3", 6, 200, "remaining", 5500), count("k4", 7, 120, "placed", 5500), count("k5", 2, 50, "placed", 1000),
		count("k6", 8, 10, "placed", 5500), count("k7", 8, 20, "placed", 5600),
	}
	decisions := []contest.Event{
		ev(500, contest.FinishDiscarded{FinishID: "f3"}),
		ev(650, contest.FinishRestored{FinishID: "f3"}),
		ev(520, contest.FinishNumberCorrected{ID: "n1", FinishID: "f8", Corrects: "f8", Number: 6}),
		ev(610, contest.FinishNumberCorrected{ID: "n2", FinishID: "f8", Corrects: "n1", Number: 7}),
		ev(530, contest.ReportAccepted{ReportID: "f7", Version: "f7"}),
		ev(560, contest.FinishTimeCorrected{ID: "t2", FinishID: "f5", Corrects: "t1", Time: at(384)}),
		ev(540, contest.FinishTimeCorrected{ID: "t1", FinishID: "f5", Corrects: "f5", Time: at(404)}),
		ev(590, contest.CountDiscarded{CountID: "k1"}),
		ev(570, contest.CountDiscarded{CountID: "k1"}),
		ev(580, contest.CountRestored{CountID: "k1"}),
		ev(6000, contest.CountAdded{ID: "o1", Number: 8, Pieces: 30, Mode: "placed"}),
	}
	setup := withTeams(6)
	reference := setup.then(judgeEvents(payloads, nil)...).then(decisions...).state()
	want, wantFlags := contest.Ranking(reference, "r1"), contest.Flags(reference)
	assertCodes(t, setup.then(judgeEvents(payloads, nil)...).then(decisions...), map[string]string{
		"f6": contest.FlagDup, "k4": contest.FlagHasFinish, "k5": contest.FlagHasFinish,
	})
	numbers, _ := ranks(want)
	assertInts(t, "reference numbers", numbers, []int{1, 2, 3, 5, 7, 6, 4, 8})
	for seed := int64(1); seed <= 50; seed++ {
		r := rand.New(rand.NewSource(seed))
		events := append(judgeEvents(payloads, r), decisions...)
		r.Shuffle(len(events), func(i, j int) { events[i], events[j] = events[j], events[i] })
		state := setup.then(events...).state()
		if got := contest.Ranking(state, "r1"); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: ranking\n got %+v\nwant %+v", seed, got, want)
		}
		if got := contest.Flags(state); !reflect.DeepEqual(got, wantFlags) {
			t.Fatalf("seed %d: flags\n got %+v\nwant %+v", seed, got, wantFlags)
		}
	}
}
