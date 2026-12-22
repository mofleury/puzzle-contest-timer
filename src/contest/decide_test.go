package contest_test

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// decisionStore is a store over testSetup with r1 started at at(4), then the payloads, one second apart from at(6000).
func decisionStore(t *testing.T, payloads ...contest.Payload) *contest.Store {
	t.Helper()
	clock := at(4)
	store := openStore(t, t.TempDir(), func() time.Time { return clock })
	setSetup(t, store, testSetup())
	recordIn(t, store, contest.RoundStarted{RoundID: "r1"})
	for i, p := range payloads {
		clock = at(6000 + i)
		recordIn(t, store, p)
	}
	clock = at(7000)
	return store
}

func recordIn(t *testing.T, store *contest.Store, payload contest.Payload) {
	t.Helper()
	if _, err := store.Record(payload); err != nil {
		t.Fatal(err)
	}
}

func decide(t *testing.T, store *contest.Store, id string, d contest.Decision) contest.Decided {
	t.Helper()
	decided, err := store.Decide(id, d)
	if err != nil {
		t.Fatalf("%+v: %v", d, err)
	}
	return decided
}

func storedReport(t *testing.T, store *contest.Store, id string) contest.Report {
	t.Helper()
	report, ok := store.State().Report(id)
	if !ok {
		t.Fatalf("no report %s", id)
	}
	return report
}

func lastPayload(store *contest.Store) contest.Payload {
	events := store.Events()
	return events[len(events)-1].Payload
}

func flagCodes(store *contest.Store) map[string]string {
	codes := map[string]string{}
	for id, f := range contest.FlagByReport(store.State()) {
		codes[id] = f.Code
	}
	return codes
}

func assertRefusal(t *testing.T, what string, err error, code string) {
	t.Helper()
	var refusal contest.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Errorf("%s: %v, want the refusal %s", what, err, code)
	}
}

func TestEachDecisionLogsItsEventAndClearsTheFlag(t *testing.T) {
	dup := []contest.Payload{fin("f1", 1, 604), fin("f2", 1, 1204)}
	unknown := []contest.Payload{fin("f1", 99, 604)}
	late := []contest.Payload{fin("f1", 1, 6004)}
	counted := []contest.Payload{count("c1", 1, 100, contest.CountPlaced, 6004), count("c2", 1, 120, contest.CountPlaced, 6064)}
	hasFinish := []contest.Payload{fin("f1", 1, 604), count("c1", 1, 100, contest.CountPlaced, 6004)}
	early := []contest.Payload{count("c1", 1, 100, contest.CountPlaced, 604)}
	beforeStart := []contest.Payload{fin("f1", 1, -300)}
	for _, test := range []struct {
		name     string
		reports  []contest.Payload
		flagged  string
		flag     string
		report   string
		decision contest.Decision
		want     contest.Payload
	}{
		{"dup, discard the flagged finish", dup, "f2", contest.FlagDup, "f2", contest.Decision{Action: contest.Discard, Note: "seen"}, contest.FinishDiscarded{FinishID: "f2", Note: "seen"}},
		{"dup, discard the earlier finish", dup, "f2", contest.FlagDup, "f1", contest.Decision{Action: contest.Discard}, contest.FinishDiscarded{FinishID: "f1"}},
		{"dup, correct the number", dup, "f2", contest.FlagDup, "f2", contest.Decision{Action: contest.CorrectNumber, Version: "f2", Number: 2, Note: "seen"}, contest.FinishNumberCorrected{FinishID: "f2", Corrects: "f2", Number: 2, Note: "seen"}},
		{"unknown, correct the number", unknown, "f1", contest.FlagUnknown, "f1", contest.Decision{Action: contest.CorrectNumber, Version: "f1", Number: 2}, contest.FinishNumberCorrected{FinishID: "f1", Corrects: "f1", Number: 2}},
		{"unknown, discard", unknown, "f1", contest.FlagUnknown, "f1", contest.Decision{Action: contest.Discard}, contest.FinishDiscarded{FinishID: "f1"}},
		{"late, accept", late, "f1", contest.FlagLate, "f1", contest.Decision{Action: contest.Accept, Version: "f1", Note: "seen"}, contest.ReportAccepted{ReportID: "f1", Version: "f1", Note: "seen"}},
		{"late, correct the time", late, "f1", contest.FlagLate, "f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", Time: at(604), Note: "seen"}, contest.FinishTimeCorrected{FinishID: "f1", Corrects: "f1", Time: at(604), Note: "seen"}},
		{"late, discard", late, "f1", contest.FlagLate, "f1", contest.Decision{Action: contest.Discard}, contest.FinishDiscarded{FinishID: "f1"}},
		{"counted, discard", counted, "c1", contest.FlagCounted, "c1", contest.Decision{Action: contest.Discard, Note: "seen"}, contest.CountDiscarded{CountID: "c1", Note: "seen"}},
		{"hasFinish, discard the count", hasFinish, "c1", contest.FlagHasFinish, "c1", contest.Decision{Action: contest.Discard}, contest.CountDiscarded{CountID: "c1"}},
		{"hasFinish, discard the finish", hasFinish, "c1", contest.FlagHasFinish, "f1", contest.Decision{Action: contest.Discard}, contest.FinishDiscarded{FinishID: "f1"}},
		{"early, accept", early, "c1", contest.FlagEarly, "c1", contest.Decision{Action: contest.Accept, Version: "c1"}, contest.ReportAccepted{ReportID: "c1", Version: "c1"}},
		{"early, discard", early, "c1", contest.FlagEarly, "c1", contest.Decision{Action: contest.Discard}, contest.CountDiscarded{CountID: "c1"}},
		{"beforeStart, discard", beforeStart, "f1", contest.FlagBeforeStart, "f1", contest.Decision{Action: contest.Discard}, contest.FinishDiscarded{FinishID: "f1"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := decisionStore(t, test.reports...)
			if code := flagCodes(store)[test.flagged]; code != test.flag {
				t.Fatalf("%s is flagged %q before", test.flagged, code)
			}
			decided := decide(t, store, test.report, test.decision)
			if got := withoutID(t, lastPayload(store)); got != test.want {
				t.Errorf("logged %#v, want %#v", got, test.want)
			}
			if report := storedReport(t, store, test.report); decided.Report != report {
				t.Errorf("gives %+v, the state %+v", decided.Report, report)
			}
			if code, open := flagCodes(store)[test.flagged]; open {
				t.Errorf("%s is still flagged %s", test.flagged, code)
			}
		})
	}
}

// withoutID gives a logged correction without the version ID made for it, which must be there.
func withoutID(t *testing.T, logged contest.Payload) contest.Payload {
	t.Helper()
	switch p := logged.(type) {
	case contest.FinishNumberCorrected:
		if p.ID == "" {
			t.Error("a correction without an ID")
		}
		p.ID = ""
		return p
	case contest.FinishTimeCorrected:
		if p.ID == "" {
			t.Error("a correction without an ID")
		}
		p.ID = ""
		return p
	}
	return logged
}

func TestTheUndoOfADecisionPutsTheReportBack(t *testing.T) {
	adjusted := fin("f1", 1, 6004)
	adjusted.AdjustedTime = at(5944).Add(123 * time.Millisecond)
	for name, test := range map[string]struct {
		report   string
		decision contest.Decision
	}{
		"discard a finish":  {"f1", contest.Decision{Action: contest.Discard}},
		"discard a count":   {"c1", contest.Decision{Action: contest.Discard}},
		"accept a finish":   {"f1", contest.Decision{Action: contest.Accept, Version: "f1"}},
		"accept a count":    {"c1", contest.Decision{Action: contest.Accept, Version: "c1"}},
		"correct a number":  {"f1", contest.Decision{Action: contest.CorrectNumber, Version: "f1", Number: 2}},
		"correct a time":    {"f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", TimeOfDay: "10:20:00"}},
		"correct it far":    {"f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", Time: at(300_000)}},
		"correct it before": {"f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", Time: at(-300_000)}},
	} {
		t.Run(name, func(t *testing.T) {
			store := decisionStore(t, adjusted, count("c1", 2, 10, contest.CountPlaced, 604))
			before := storedReport(t, store, test.report)
			decided := decide(t, store, test.report, test.decision)
			if decided.Report == before || decided.Undo == nil {
				t.Fatalf("decided %+v", decided)
			}
			undone := decide(t, store, test.report, *decided.Undo).Report
			if !undone.Time.Equal(before.Time) || undone.Number != before.Number || undone.Discarded || undone.Accepted {
				t.Errorf("Undo gives %+v, want %+v", undone, before)
			}
		})
	}

	store := decisionStore(t, adjusted)
	discarded := decide(t, store, "f1", contest.Decision{Action: contest.Discard})
	if restored := decide(t, store, "f1", *discarded.Undo); restored.Undo != nil {
		t.Errorf("a restore has the Undo %+v", restored.Undo)
	}
}

func TestADecisionAboutAnotherVersionIsRefusedAndLogsNothing(t *testing.T) {
	store := decisionStore(t, fin("f1", 1, 6004))
	first := decide(t, store, "f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", Time: at(5704)})
	logged := len(store.Events())
	for _, version := range []string{"f1", "", "other"} {
		for _, d := range []contest.Decision{
			{Action: contest.Accept}, {Action: contest.WithdrawAcceptance},
			{Action: contest.CorrectTime, Time: at(604)}, {Action: contest.CorrectNumber, Number: 2},
		} {
			d.Version = version
			_, err := store.Decide("f1", d)
			assertRefusal(t, string(d.Action)+" of version "+version, err, contest.RefusedStale)
		}
	}
	if after := len(store.Events()); after != logged {
		t.Errorf("refused decisions logged %d events", after-logged)
	}

	decide(t, store, "f1", contest.Decision{Action: contest.CorrectNumber, Version: first.Report.Version, Number: 2})
	_, err := store.Decide("f1", *first.Undo)
	assertRefusal(t, "the Undo of a correction corrected since", err, contest.RefusedStale)
	decide(t, store, "f1", contest.Decision{Action: contest.Discard, Version: "f1"})
}

func TestDecisionsThatMakeNoSenseAreRefusedAndLogNothing(t *testing.T) {
	store := decisionStore(t, fin("f1", 1, 604), count("c1", 2, 10, contest.CountPlaced, 6004))
	logged := len(store.Events())
	for _, test := range []struct {
		report   string
		decision contest.Decision
		code     string
	}{
		{"nope", contest.Decision{Action: contest.Discard}, "report_unknown"},
		{"f1", contest.Decision{Action: "explode"}, "report_unknown"},
		{"c1", contest.Decision{Action: contest.CorrectNumber, Version: "c1", Number: 1}, "report_not_finish"},
		{"c1", contest.Decision{Action: contest.CorrectTime, Version: "c1", TimeOfDay: "10:00"}, "report_not_finish"},
		{"f1", contest.Decision{Action: contest.CorrectNumber, Version: "f1"}, "report_number"},
		{"f1", contest.Decision{Action: contest.CorrectTime, Version: "f1", TimeOfDay: "noon"}, "report_time"},
		{"f1", contest.Decision{Action: contest.CorrectTime, Version: "f1"}, "report_time"},
	} {
		_, err := store.Decide(test.report, test.decision)
		assertRefusal(t, string(test.decision.Action)+" on "+test.report, err, test.code)
	}
	_, err := store.AddFinish(0, "10:00", "")
	assertRefusal(t, "a finish of no number", err, "add_number")
	_, err = store.AddFinish(1, "25:00", "")
	assertRefusal(t, "a finish at no time", err, "add_time")
	_, err = store.AddCount(-1, 3, contest.CountPlaced, "")
	assertRefusal(t, "a count of no number", err, "add_number")
	_, err = store.AddCount(1, -1, contest.CountPlaced, "")
	assertRefusal(t, "a count of no pieces", err, "add_pieces")
	_, err = store.AddCount(1, 3, "some", "")
	assertRefusal(t, "a count of no mode", err, "add_mode")
	assertRefusal(t, "the start of no round", store.CorrectStart("r9", "10:00", ""), "round_unknown")
	assertRefusal(t, "a start at no time", store.CorrectStart("r1", "soon", ""), "start_time")
	if after := len(store.Events()); after != logged {
		t.Errorf("refusals logged %d events", after-logged)
	}

	waiting := openStore(t, t.TempDir(), func() time.Time { return t0 })
	setSetup(t, waiting, testSetup())
	assertRefusal(t, "the start of a round not started", waiting.CorrectStart("r1", "10:00", ""), "start_not_started")
}

func TestOfConcurrentDecisionsAboutOneVersionOneIsRecordedAndTheOthersRefused(t *testing.T) {
	store := decisionStore(t, fin("f1", 1, 6004))
	before := len(store.Events())
	decisions := []contest.Decision{
		{Action: contest.CorrectTime, Version: "f1", Time: at(604)},
		{Action: contest.CorrectNumber, Version: "f1", Number: 2},
	}
	const each = 10
	errs := make([]error, len(decisions)*each)
	var ready sync.WaitGroup
	ready.Add(len(errs))
	var group sync.WaitGroup
	for i := range errs {
		group.Go(func() {
			ready.Done()
			ready.Wait()
			_, errs[i] = store.Decide("f1", decisions[i%len(decisions)])
		})
	}
	group.Wait()
	if accepted := slices.Index(errs, nil); accepted < 0 {
		t.Error("none was recorded")
	} else {
		errs = slices.Delete(errs, accepted, accepted+1)
	}
	for _, err := range errs {
		assertRefusal(t, "another decision about the same version", err, contest.RefusedStale)
	}
	if after := len(store.Events()); after != before+1 {
		t.Errorf("%d events logged, want 1", after-before)
	}
}

func TestAReportAddedByHandIsTheOrganizersAndItsUndoDiscardsIt(t *testing.T) {
	store := decisionStore(t)
	finish, err := store.AddFinish(1, at(604).Local().Format(time.TimeOnly), "phone died")
	if err != nil {
		t.Fatal(err)
	}
	added, _ := lastPayload(store).(contest.FinishAdded)
	if want := (contest.FinishAdded{FinishID: finish.Report.ID, Number: 1, Time: added.Time, Note: "phone died"}); added != want || added.FinishID == "" || !added.Time.Equal(at(604)) {
		t.Errorf("logged %#v", lastPayload(store))
	}
	if !finish.HasElapsed || finish.Elapsed != 10*time.Minute {
		t.Errorf("elapsed %v %s, want 10 min", finish.HasElapsed, finish.Elapsed)
	}
	count, err := store.AddCount(2, 0, contest.CountRemaining, "by me")
	if err != nil {
		t.Fatal(err)
	}
	if got := lastPayload(store); got != (contest.CountAdded{ID: count.Report.ID, Number: 2, Pieces: 0, Mode: contest.CountRemaining, Note: "by me"}) {
		t.Errorf("logged %#v", got)
	}
	if count.HasElapsed {
		t.Error("a count has an elapsed time")
	}
	for _, d := range []contest.Decided{finish, count} {
		if !reflect.DeepEqual(d.Undo, &contest.Decision{Action: contest.Discard}) {
			t.Fatalf("Undo %+v", d.Undo)
		}
		if !decide(t, store, d.Report.ID, *d.Undo).Report.Discarded {
			t.Errorf("%s still counts after its Undo", d.Report.ID)
		}
	}
}

func TestNothingIsDecidedWhenItCannotBeLogged(t *testing.T) {
	setup, err := contest.EncodeSetup(testSetup())
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(failingLog{}, nil, failingSaver{}, setup, func() time.Time { return t0 })
	if err != nil {
		t.Fatal(err)
	}
	var refusal contest.Refusal
	if _, err := store.AddCount(1, 3, contest.CountPlaced, ""); err == nil || errors.As(err, &refusal) {
		t.Errorf("adding a count without logging it gives %v", err)
	}
	if reports := store.State().Reports(); len(reports) != 0 {
		t.Errorf("reports %+v", reports)
	}
}
