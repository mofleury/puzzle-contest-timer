package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func gap(ms int) contest.ClockGap { return contest.ClockGap{MS: ms, ErrorMS: 40} }

// correctedFinish is a finish tapped at a laptop time, by a phone that corrected it with one gap and then measured the
// next.
func correctedFinish(id string, number int, tap time.Time, judge string, applied, next contest.ClockGap) contest.FinishRecorded {
	return contest.FinishRecorded{FinishID: id, Number: number, TapTime: tap, Judge: judge,
		PhoneTapTime: tap.Add(applied.Duration()), ClockGapMS: applied.MS, ClockGapErrorMS: applied.ErrorMS, NextClockGap: next}
}

func correctedItem(id string, number int, tap time.Time, applied, next int) item {
	i := finishItem(id, number, tap)
	i["phone_tap_time"] = tap.Add(time.Duration(applied) * time.Millisecond).UTC().Format(simTimeLayout)
	i["clock_gap_ms"], i["clock_gap_error_ms"] = applied, 40
	i["next_clock_gap"] = map[string]int{"ms": next, "error_ms": 40}
	return i
}

func TestABatchKeepsThePhonesOwnTimeAndBothGapsAndIsSafeToResend(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	lea := signedIn(t, router, "Léa")
	tap := startOf(deps, "r1").Add(30 * time.Minute).UTC().Truncate(time.Millisecond)
	items := []item{
		correctedItem("steady", 1, tap, -3000, -3010),
		correctedItem("moved", 2, tap, -3000, 6000),
		finishItem("old", 3, tap),
	}
	want := map[string]string{"steady": "sent", "moved": "flagged", "old": "sent"}
	assertStatuses(t, batched(t, router, lea.Token, items...), want)
	logged := len(deps.Contests.Current().Events())
	again := batched(t, router, lea.Token, items...)
	assertStatuses(t, again, want)
	if n := len(deps.Contests.Current().Events()); n != logged {
		t.Errorf("the resend logged %d events", n-logged)
	}
	if code := again.Results["moved"].Flag.Code; code != contest.FlagUncertain {
		t.Errorf("flag %q", code)
	}
	messages := deps.Contests.Current().State().Messages
	if got, want := messages["moved"], correctedFinish("moved", 2, tap, lea.JudgeID, gap(-3000), gap(6000)); got != want {
		t.Errorf("logged %+v, want %+v", got, want)
	}
	if old := messages["old"].(contest.FinishRecorded); old.ClockCorrected() || !old.TapTime.Equal(tap) {
		t.Errorf("an item of the old kind was logged as %+v", old)
	}
	bad := correctedItem("bad", 1, tap, 0, 0)
	bad["phone_tap_time"] = "noon"
	assertStatuses(t, batched(t, router, lea.Token, bad), map[string]string{"bad": "invalid"})
}

func TestTheClockGapIsInWordsAndOnlyTheUnusualIsPointedOut(t *testing.T) {
	const moved, far = "its clock has changed: check its last finishes", "unusually far: check its finish times"
	oldKind := func(ms int) contest.FinishRecorded { return contest.FinishRecorded{ClockGapMS: ms} }
	newKind := func(applied, next contest.ClockGap) contest.FinishRecorded {
		return correctedFinish("", 0, time.Now(), "", applied, next)
	}
	for _, c := range []struct {
		name          string
		finishes      []contest.FinishRecorded
		en, fr, alert string
	}{
		{"below the rounding", []contest.FinishRecorded{newKind(gap(-450), gap(-480))}, "clock right", "horloge juste", ""},
		{"behind", []contest.FinishRecorded{newKind(gap(-1000), gap(-1010))}, "phone 1\u00a0s behind, corrected", "téléphone en retard de 1\u00a0s, corrigé", ""},
		{"ahead", []contest.FinishRecorded{newKind(gap(59_000), gap(59_010))}, "phone 59\u00a0s ahead, corrected", "téléphone en avance de 59\u00a0s, corrigé", ""},
		{"over a minute", []contest.FinishRecorded{newKind(gap(-185_000), gap(-185_000))}, "phone 3\u00a0min 5\u00a0s behind, corrected", "téléphone en retard de 3\u00a0min 5\u00a0s, corrigé", far},
		{"over an hour", []contest.FinishRecorded{newKind(gap(3_725_000), gap(3_725_000))}, "phone 1\u00a0h 2\u00a0min ahead, corrected", "téléphone en avance de 1\u00a0h 2\u00a0min, corrigé", far},
		{"moved between the last two measures", []contest.FinishRecorded{newKind(gap(-3000), gap(6000))}, "phone 6\u00a0s ahead, corrected", "téléphone en avance de 6\u00a0s, corrigé", moved},
		{"steady since", []contest.FinishRecorded{newKind(gap(-3000), gap(6000)), newKind(gap(6000), gap(6010))}, "phone 6\u00a0s ahead, corrected", "téléphone en avance de 6\u00a0s, corrigé", ""},
		{"a slow reply", []contest.FinishRecorded{newKind(gap(-3000), contest.ClockGap{MS: -500, ErrorMS: 3000})}, "phone 3\u00a0s behind, corrected", "téléphone en retard de 3\u00a0s, corrigé", ""},
		{"recorded before gaps were corrected", []contest.FinishRecorded{oldKind(-1500)}, "phone 2\u00a0s behind", "téléphone en retard de 2\u00a0s", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			deps := newDeps(t)
			start := liveContest(t, deps)
			record(t, deps, contest.JudgeSignedIn{JudgeID: "j1", Name: "Judith", TokenHash: "h1"}, contest.JudgeSignedIn{JudgeID: "j2", Name: "Silent", TokenHash: "h2"})
			for i, f := range c.finishes {
				f.FinishID, f.Number, f.Judge = string(rune('a'+i)), i+1, "j1"
				f.TapTime = start.Add(time.Duration(10+i) * time.Minute)
				record(t, deps, f)
			}
			router := server.NewLocalhostRouter(deps)
			class := "clock-gap"
			if c.alert != "" {
				class += " clock-gap-bad"
			}
			table := get(t, router, "/judges/part/table").Body.String()
			assertContains(t, table, `<span class="`+class+`">`+c.en+`</span>`)
			assertContains(t, between(table, `<tr id="judge-j2">`, `</tr>`), "<td>-</td>")
			if hinted := strings.Contains(table, "clock-hint"); hinted != (c.alert != "") || !strings.Contains(table, c.alert) {
				t.Errorf("want the hint %q in:\n%s", c.alert, table)
			}
			assertContains(t, get(t, router, "/judges/part/table?lang=fr").Body.String(), ">"+c.fr+"</span>")
			slot := "Clocks in sync"
			if c.alert != "" {
				slot = "Clock off: Judith"
			}
			assertContains(t, get(t, router, "/header/status").Body.String(), slot)
		})
	}
}

func TestTheToDoLineOfAnUncertainTimeSaysThePhonesTimeAndBothGaps(t *testing.T) {
	deps := newDeps(t)
	start := liveContest(t, deps)
	record(t, deps,
		correctedFinish("f1", 1, start.Add(10*time.Minute), "j1", gap(-3000), gap(6000)),
		correctedFinish("late", 2, start.Add(100*time.Minute), "j1", gap(0), gap(-120_000)),
	)
	router := server.NewLocalhostRouter(deps)
	line := func(id, lang string) string {
		body := get(t, router, "/rounds/todo?lang="+lang).Body.String()
		return between(body, `<li class="todo-line todo-flag" id="todo-`+id+`"`, `</li>`)
	}
	assertContains(t, line("f1", "en"), "Uncertain time", "It counts for now.",
		"The phone&#39;s own time at the tap: 09:09:57. Gap corrected: phone 3\u00a0s behind. Gap measured next: phone 6\u00a0s ahead; the tap would then be at 09:09:51.",
		`formaction="/reports/f1/accept"`, `formaction="/reports/f1/correct-time"`, `value="09:10:00"`, `action="/reports/f1/discard"`)
	assertContains(t, line("f1", "fr"), "Heure incertaine", "Elle compte pour l&#39;instant.",
		"Heure du téléphone à la pression\u00a0: 09:09:57. Écart corrigé\u00a0: téléphone en retard de 3\u00a0s. Écart mesuré ensuite\u00a0: téléphone en avance de 6\u00a0s\u00a0; la pression serait alors à 09:09:51.")
	assertContains(t, line("late", "en"), "Past the time limit",
		"Gap corrected: clock right. Gap measured next: phone 2\u00a0min 0\u00a0s behind; the tap would then be at 10:42:00.")

	for _, decision := range []struct {
		path string
		form url.Values
	}{
		{"accept", url.Values{}},
		{"correct-time", url.Values{"time": {"09:09:51"}}},
		{"discard", url.Values{}},
	} {
		decision.form.Set("version", currentVersion(deps))
		code, answer := fetch(t, router, "/reports/f1/"+decision.path, decision.form)
		if _, open := openFlags(deps)["f1"]; code != http.StatusOK || open {
			t.Errorf("%s answered %d, still flagged %v", decision.path, code, open)
		}
		undoIt(t, router, answer)
		if got := openFlags(deps)["f1"]; got != contest.FlagUncertain {
			t.Errorf("after the Undo of %s the flag is %q", decision.path, got)
		}
	}
}
