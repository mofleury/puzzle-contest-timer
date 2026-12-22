package server_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/internal/testlog"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/setupfile"
	"github.com/mofleury/puzzle-contest-timer/web"
)

const testPin = "123456"

// openDeps opens the contest stored in dir; close the returned log before reopening dir.
func openDeps(t *testing.T, dir string) (server.Deps, *eventlog.Log) {
	t.Helper()
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	setup, setupDoc, err := setupfile.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(log, lines, setup, setupDoc, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	w, err := web.New(web.Embedded, false, "dev")
	if err != nil {
		t.Fatal(err)
	}
	return server.Deps{Contests: fixedContest{store}, Web: w, Log: testlog.New(t), TunnelURL: func() string { return "" }, Timings: server.DefaultTimings(), Now: time.Now}, log
}

// judgeContest is the setup contest with the PIN and round r1 started; numbers 1-3 are in r1, 4 in r2.
func judgeContest(t *testing.T, deps server.Deps) {
	t.Helper()
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna")
	addTeam(t, deps, 2, "r1", "Paul")
	addTeam(t, deps, 3, "r1", "Zoé")
	addTeam(t, deps, 4, "r2", "Léa", "Marc")
	record(t, deps,
		contest.JudgePinSet{Pin: testPin},
		contest.RoundStarted{RoundID: "r1"},
	)
}

func sendJSON(t *testing.T, router http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder, wantStatus int) T {
	t.Helper()
	if res.Code != wantStatus {
		t.Fatalf("status %d, want %d: %s", res.Code, wantStatus, res.Body)
	}
	var v T
	if err := json.Unmarshal(res.Body.Bytes(), &v); err != nil {
		t.Fatalf("%v: %s", err, res.Body)
	}
	return v
}

type signInReply struct {
	ContestID  string `json:"contest_id"`
	Token      string `json:"token"`
	JudgeID    string `json:"judge_id"`
	Name       string `json:"name"`
	LaptopTime string `json:"laptop_time"`
}

type errorReply struct {
	Error      string `json:"error"`
	LaptopTime string `json:"laptop_time"`
}

func signIn(t *testing.T, router http.Handler, name, pin string) *httptest.ResponseRecorder {
	t.Helper()
	return sendJSON(t, router, http.MethodPost, "/api/judge/sign-in", "", map[string]string{"name": name, "pin": pin})
}

func signedIn(t *testing.T, router http.Handler, name string) signInReply {
	t.Helper()
	return decode[signInReply](t, signIn(t, router, name, testPin), http.StatusOK)
}

type flagReply struct {
	Code             string  `json:"code"`
	ReportKind       string  `json:"item"`
	RoundID          string  `json:"round_id"`
	Number           int     `json:"number"`
	Time             *string `json:"time"`
	ElapsedSeconds   int     `json:"elapsed_seconds"`
	TimeLimitSeconds int     `json:"time_limit_seconds"`
	Start            *string `json:"start"`
	LimitEnd         *string `json:"limit_end"`
	Other            *struct {
		ReportKind     string  `json:"item"`
		ReportID       string  `json:"item_id"`
		JudgeName      string  `json:"judge_name"`
		ByOrganizer    bool    `json:"by_organizer"`
		Mine           bool    `json:"mine"`
		Time           *string `json:"time"`
		ElapsedSeconds int     `json:"elapsed_seconds"`
		Pieces         int     `json:"pieces"`
		Mode           string  `json:"mode"`
	} `json:"other"`
}

type contestDataReply struct {
	ContestID string `json:"contest_id"`
	Rounds    []struct {
		ID               string  `json:"id"`
		Name             string  `json:"name"`
		PieceTotal       int     `json:"piece_total"`
		TimeLimitSeconds int     `json:"time_limit_seconds"`
		Start            *string `json:"start"`
	} `json:"rounds"`
	Teams []struct {
		Number  int    `json:"number"`
		Names   string `json:"names"`
		RoundID string `json:"round_id"`
	} `json:"teams"`
}

type batchReply struct {
	Results map[string]struct {
		Status string     `json:"status"`
		Flag   *flagReply `json:"flag"`
	} `json:"results"`
	LaptopTime  string            `json:"laptop_time"`
	DataVersion string            `json:"data_version"`
	Data        *contestDataReply `json:"data"`
}

type contestReply struct {
	Data        contestDataReply `json:"data"`
	DataVersion string           `json:"data_version"`
	LaptopTime  string           `json:"laptop_time"`
}

type item map[string]any

func finishItem(id string, number int, tap time.Time) item {
	return item{"id": id, "kind": "finish", "number": number, "tap_time": tap.UTC().Format("2006-01-02T15:04:05.000Z07:00"), "clock_gap_ms": 120}
}

func cancelItem(id, finishID string) item {
	return item{"id": id, "kind": "cancel", "finish_id": finishID}
}

func countItem(id string, number, pieces int, mode string, countedAt time.Time) item {
	return item{"id": id, "kind": "count", "number": number, "pieces": pieces, "mode": mode, "counted_at": countedAt.UTC().Format(time.RFC3339Nano)}
}

func sendBatch(t *testing.T, router http.Handler, token, dataVersion string, items ...item) *httptest.ResponseRecorder {
	t.Helper()
	if items == nil {
		items = []item{}
	}
	return sendJSON(t, router, http.MethodPost, "/api/judge/batch", token, map[string]any{"items": items, "data_version": dataVersion})
}

func batched(t *testing.T, router http.Handler, token string, items ...item) batchReply {
	t.Helper()
	return decode[batchReply](t, sendBatch(t, router, token, "", items...), http.StatusOK)
}

func assertStatuses(t *testing.T, reply batchReply, want map[string]string) {
	t.Helper()
	if len(reply.Results) != len(want) {
		t.Errorf("results %+v, want %v", reply.Results, want)
	}
	for id, status := range want {
		if got := reply.Results[id].Status; got != status {
			t.Errorf("%s: status %q, want %q", id, got, status)
		}
	}
}

// after is start plus d, a millisecond later so that the phone's millisecond times stay past start plus d.
func after(start time.Time, d time.Duration) time.Time { return start.Add(d + time.Millisecond) }

func startOf(deps server.Deps, roundID string) time.Time {
	for _, r := range deps.Contests.Current().State().Rounds {
		if r.ID == roundID {
			return r.Start()
		}
	}
	return time.Time{}
}

func assertRecentLaptopTime(t *testing.T, text string) {
	t.Helper()
	laptop, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t.Fatalf("laptop time %q: %v", text, err)
	}
	if !regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`).MatchString(text) {
		t.Errorf("laptop time %q is not UTC with milliseconds", text)
	}
	if gap := time.Since(laptop); gap < 0 || gap > 5*time.Second {
		t.Errorf("laptop time %s is %s away from now", text, gap)
	}
}

func TestCreatingTheContestMakesASixDigitPinShownOnTheJudgesView(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	assertRedirect(t, post(t, router, "/setup/contest", url.Values{"name": {"Puzzle day"}}), "/setup?undo=1")
	pin := deps.Contests.Current().State().JudgePin
	if !regexp.MustCompile(`^\d{6}$`).MatchString(pin) {
		t.Fatalf("PIN %q is not 6 digits", pin)
	}
	assertPage(t, get(t, router, "/judges"), http.StatusOK, pin, "New PIN…", "No judge signed in yet.")
	if strings.Contains(get(t, router, "/setup").Body.String(), pin) {
		t.Error("the setup still shows the judge PIN")
	}
}

func TestNewPinReplacesThePinForNewSignInsOnly(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	before := signedIn(t, router, "Léa")

	assertRedirect(t, post(t, router, "/judges/pin", nil), "/judges")
	pin := deps.Contests.Current().State().JudgePin
	if pin == testPin || !regexp.MustCompile(`^\d{6}$`).MatchString(pin) {
		t.Fatalf("new PIN %q", pin)
	}
	assertPage(t, get(t, router, "/judges"), http.StatusOK, pin)

	decode[contestReply](t, sendJSON(t, router, http.MethodGet, "/api/judge/contest", before.Token, nil), http.StatusOK)
	if got := decode[errorReply](t, signIn(t, router, "Paul", testPin), http.StatusForbidden); got.Error != "wrong_pin" {
		t.Errorf("old PIN: error %q", got.Error)
	}
	decode[signInReply](t, signIn(t, router, "Paul", pin), http.StatusOK)
}

func TestSignInReturnsATokenAndRecordsTheSignIn(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	reply := signedIn(t, server.NewLocalNetworkRouter(deps), "  Léa ")
	if reply.Token == "" || reply.JudgeID == "" || reply.Name != "Léa" {
		t.Fatalf("reply %+v", reply)
	}
	assertRecentLaptopTime(t, reply.LaptopTime)
	judge := deps.Contests.Current().State().Judges[reply.JudgeID]
	sum := sha256.Sum256([]byte(reply.Token))
	if judge.Name != "Léa" || judge.TokenHash != hex.EncodeToString(sum[:]) || time.Since(judge.SignedInAt) > 5*time.Second {
		t.Errorf("sign-in event gave %+v", judge)
	}
	other := signedIn(t, server.NewLocalNetworkRouter(deps), "Léa")
	if other.JudgeID == reply.JudgeID || other.Token == reply.Token {
		t.Error("two sign-ins with the same name share an ID or token")
	}
}

func TestWrongPinIsAnsweredAfterTheDelayOneAtATimeWithNoLockout(t *testing.T) {
	deps := newDeps(t)
	deps.Timings.FailedSignIn = 400 * time.Millisecond
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)

	began := time.Now()
	var wg sync.WaitGroup
	codes := make([]string, 3)
	for i, attempt := range []struct{ name, pin string }{{"Léa", "000000"}, {"Paul", ""}, {"  ", testPin}} {
		wg.Go(func() {
			codes[i] = decode[errorReply](t, signIn(t, router, attempt.name, attempt.pin), http.StatusForbidden).Error
		})
	}
	time.Sleep(100 * time.Millisecond)
	quick := time.Now()
	signedIn(t, router, "Zoé")
	if took := time.Since(quick); took > 300*time.Millisecond {
		t.Errorf("a right sign-in waited %s behind the wrong ones", took)
	}
	wg.Wait()
	if took := time.Since(began); took < 3*deps.Timings.FailedSignIn {
		t.Errorf("three failed sign-ins took %s, want %s each, one at a time", took, deps.Timings.FailedSignIn)
	}
	if codes[0] != "wrong_pin" || codes[1] != "wrong_pin" || codes[2] != "name_missing" {
		t.Errorf("errors %v", codes)
	}
	signedIn(t, router, "Léa")
}

func TestSignInBeforeAnyPinIsRefused(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	if got := decode[errorReply](t, signIn(t, server.NewLocalhostRouter(deps), "Léa", ""), http.StatusForbidden); got.Error != "wrong_pin" {
		t.Errorf("error %q", got.Error)
	}
}

func TestAdminSignsOutAJudgeWhoseItemsThenGetSignedOut(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	admin := server.NewLocalhostRouter(deps)
	phone := server.NewTunnelRouter(deps)
	lea := signedIn(t, phone, "Judith")
	paul := signedIn(t, phone, "Paul")
	signInTime := deps.Contests.Current().State().Judges[lea.JudgeID].SignedInAt.Local().Format(time.TimeOnly)
	assertPage(t, get(t, admin, "/judges"), http.StatusOK, "Judith", "Paul", "signed in at "+signInTime, "over the internet", "/judges/"+lea.JudgeID+"/sign-out")

	assertRedirect(t, post(t, admin, "/judges/"+lea.JudgeID+"/sign-out", nil), "/judges")
	page := get(t, admin, "/judges/part/table")
	if strings.Contains(page.Body.String(), "Judith") {
		t.Error("signed-out judge still listed")
	}
	assertPage(t, page, http.StatusOK, "Paul")
	assertRefused(t, admin, post(t, admin, "/judges/"+lea.JudgeID+"/sign-out", nil), "This judge is not signed in.")

	before := len(deps.Contests.Current().State().Messages)
	start := startOf(deps, "r1")
	reply := batched(t, phone, lea.Token, finishItem("f1", 1, start.Add(time.Hour)), countItem("n1", 2, 10, "placed", start.Add(2*time.Hour)), item{"id": "x", "kind": "nope"})
	assertStatuses(t, reply, map[string]string{"f1": "signed_out", "n1": "signed_out", "x": "signed_out"})
	assertRecentLaptopTime(t, reply.LaptopTime)
	if after := len(deps.Contests.Current().State().Messages); after != before {
		t.Errorf("a signed-out judge's items were logged: %d messages, want %d", after, before)
	}
	if got := decode[errorReply](t, sendJSON(t, phone, http.MethodGet, "/api/judge/contest", lea.Token, nil), http.StatusUnauthorized); got.Error != "signed_out" {
		t.Errorf("contest data for a signed-out token: error %q", got.Error)
	}
	assertStatuses(t, batched(t, phone, paul.Token, finishItem("f1", 1, start.Add(time.Hour))), map[string]string{"f1": "sent"})
}

func TestBatchLogsEachItemWithTheSignInAsTheJudge(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	lea := signedIn(t, router, "Léa")
	start := startOf(deps, "r1")
	adjusted := finishItem("f2", 2, start.Add(40*time.Minute))
	adjusted["adjusted_time"] = start.Add(39 * time.Minute).UTC().Format(time.RFC3339)
	items := []item{
		finishItem("f1", 1, start.Add(30*time.Minute)),
		adjusted,
		cancelItem("c1", "f2"),
		countItem("n1", 3, 120, "remaining", start.Add(91*time.Minute)),
	}
	reply := batched(t, router, lea.Token, items...)
	assertStatuses(t, reply, map[string]string{"f1": "sent", "f2": "sent", "c1": "sent", "n1": "sent"})
	assertRecentLaptopTime(t, reply.LaptopTime)

	state := deps.Contests.Current().State()
	want := map[string]contest.Payload{
		"f1": contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(30 * time.Minute).UTC().Truncate(time.Millisecond), ClockGapMS: 120, Judge: lea.JudgeID},
		"f2": contest.FinishRecorded{FinishID: "f2", Number: 2, TapTime: start.Add(40 * time.Minute).UTC().Truncate(time.Millisecond), AdjustedTime: start.Add(39 * time.Minute).UTC().Truncate(time.Second), ClockGapMS: 120, Judge: lea.JudgeID},
		"c1": contest.FinishCancelled{ID: "c1", FinishID: "f2", Judge: lea.JudgeID},
		"n1": contest.CountRecorded{ID: "n1", Number: 3, Pieces: 120, Mode: "remaining", Judge: lea.JudgeID, CountedAt: start.Add(91 * time.Minute).UTC()},
	}
	for id, payload := range want {
		if got := state.Messages[id]; got != payload {
			t.Errorf("%s logged as %+v, want %+v", id, got, payload)
		}
	}
}

func TestBatchRepliesFlaggedWithTheCodeAndValues(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	lea := signedIn(t, router, "Léa")
	paul := signedIn(t, router, "Paul")
	start := startOf(deps, "r1")
	assertStatuses(t, batched(t, router, lea.Token, finishItem("f1", 1, after(start, 30*time.Minute))), map[string]string{"f1": "sent"})

	reply := batched(t, router, paul.Token,
		finishItem("f2", 1, after(start, 31*time.Minute)),
		finishItem("f3", 99, after(start, 32*time.Minute)),
		finishItem("f4", 2, after(start, 100*time.Minute)),
		finishItem("f6", 2, after(start, -5*time.Minute)),
	)
	assertStatuses(t, reply, map[string]string{"f2": "flagged", "f3": "flagged", "f4": "flagged", "f6": "flagged"})

	dup := reply.Results["f2"].Flag
	if dup.Code != contest.FlagDup || dup.ReportKind != "finish" || dup.RoundID != "r1" || dup.Number != 1 || dup.ElapsedSeconds != 31*60 || dup.TimeLimitSeconds != 5400 {
		t.Errorf("dup flag %+v", dup)
	}
	if dup.Other == nil || dup.Other.ReportID != "f1" || dup.Other.JudgeName != "Léa" || dup.Other.Mine || dup.Other.ByOrganizer || dup.Other.ElapsedSeconds != 30*60 {
		t.Errorf("dup flag's other item %+v", dup.Other)
	}
	if dup.LimitEnd == nil || *dup.LimitEnd != start.Add(90*time.Minute).UTC().Format("2006-01-02T15:04:05.000Z07:00") {
		t.Errorf("dup flag's limit end %v", dup.LimitEnd)
	}
	if unknown := reply.Results["f3"].Flag; unknown.Code != contest.FlagUnknown || unknown.RoundID != "" || unknown.Number != 99 || unknown.Other != nil {
		t.Errorf("unknown flag %+v", unknown)
	}
	if late := reply.Results["f4"].Flag; late.Code != contest.FlagLate || late.ElapsedSeconds != 100*60 {
		t.Errorf("late flag %+v", late)
	}
	if early := reply.Results["f6"].Flag; early.Code != contest.FlagBeforeStart || early.Start == nil ||
		*early.Start != start.UTC().Format("2006-01-02T15:04:05.000Z07:00") {
		t.Errorf("before start flag %+v", early)
	}

	again := batched(t, router, lea.Token, finishItem("f1", 1, after(start, 30*time.Minute)), finishItem("f5", 1, after(start, 33*time.Minute)))
	assertStatuses(t, again, map[string]string{"f1": "sent", "f5": "flagged"})
	if other := again.Results["f5"].Flag.Other; other == nil || !other.Mine {
		t.Errorf("own earlier finish not marked mine: %+v", other)
	}
}

func TestKnownIDIsAcknowledgedAgainWithTheSameBodyAndAnErrorWithAnother(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	lea := signedIn(t, router, "Léa")
	start := startOf(deps, "r1")
	f1 := finishItem("f1", 1, start.Add(30*time.Minute))
	n1 := countItem("n1", 2, 10, "placed", start.Add(91*time.Minute))
	c1 := cancelItem("c1", "f9")
	assertStatuses(t, batched(t, router, lea.Token, f1, n1, c1), map[string]string{"f1": "sent", "n1": "sent", "c1": "sent"})
	events := len(deps.Contests.Current().State().Messages)

	changed := finishItem("f1", 3, start.Add(30*time.Minute))
	reply := batched(t, router, lea.Token, f1, n1, c1, changed, cancelItem("n1", "f1"), f1)
	assertStatuses(t, reply, map[string]string{"f1": "error", "n1": "error", "c1": "sent"})
	reply = batched(t, router, lea.Token, f1, n1, c1, f1)
	assertStatuses(t, reply, map[string]string{"f1": "sent", "n1": "sent", "c1": "sent"})

	twice := finishItem("f2", 2, start.Add(31*time.Minute))
	assertStatuses(t, batched(t, router, lea.Token, twice, twice), map[string]string{"f2": "sent"})
	if got := len(deps.Contests.Current().State().Messages); got != events+1 {
		t.Errorf("%d messages, want %d: a resent item was logged again", got, events+1)
	}
	if got := currentReport(deps, "f1").Number; got != 1 {
		t.Errorf("f1 number %d after a different body, want 1", got)
	}
}

func TestResentItemsOfAJudgeSignedInAgainAreAcknowledged(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	lea := signedIn(t, router, "Léa")
	f1 := finishItem("f1", 1, startOf(deps, "r1").Add(30*time.Minute))
	batched(t, router, lea.Token, f1)
	assertRedirect(t, post(t, server.NewLocalhostRouter(deps), "/judges/"+lea.JudgeID+"/sign-out", nil), "/judges")
	again := signedIn(t, router, "Léa")
	assertStatuses(t, batched(t, router, again.Token, f1), map[string]string{"f1": "sent"})
}

func TestInvalidItemsAreAnsweredInvalidAndNotLogged(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	lea := signedIn(t, router, "Léa")
	start := startOf(deps, "r1")
	badAdjusted := finishItem("i3", 1, start)
	badAdjusted["adjusted_time"] = "9:30"
	noPieces := countItem("i7", 1, 0, "placed", start)
	delete(noPieces, "pieces")
	reply := batched(t, router, lea.Token,
		item{"id": "i1", "kind": "nope"},
		finishItem("i2", 0, start),
		badAdjusted,
		item{"id": "i4", "kind": "finish", "number": 1},
		cancelItem("i5", ""),
		countItem("i6", 1, -1, "placed", start),
		noPieces,
		countItem("i8", 1, 5, "left", start),
		item{"id": "i9", "kind": "count", "number": 1, "pieces": 5, "mode": "placed"},
		item{"id": "i10", "kind": "finish", "number": "one", "tap_time": "2026-12-20T09:00:00Z"},
		countItem("ok", 1, 0, "placed", start.Add(91*time.Minute)),
	)
	want := map[string]string{"ok": "sent"}
	for _, id := range []string{"i1", "i2", "i3", "i4", "i5", "i6", "i7", "i8", "i9", "i10"} {
		want[id] = "invalid"
	}
	assertStatuses(t, reply, want)
	if got := len(deps.Contests.Current().State().Messages); got != 1 {
		t.Errorf("%d messages logged, want only the valid one", got)
	}
}

func TestMalformedRequestsAreRefused(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	lea := signedIn(t, router, "Léa")
	for _, path := range []string{"/api/judge/batch", "/api/judge/sign-in"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{not json"))
		req.Header.Set("Authorization", "Bearer "+lea.Token)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if got := decode[errorReply](t, res, http.StatusBadRequest); got.Error != "bad_request" {
			t.Errorf("%s: error %q", path, got.Error)
		}
	}
}

func TestAcknowledgedItemsAreInTheLogAfterARestart(t *testing.T) {
	dir := t.TempDir()
	deps, log := openDeps(t, dir)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	lea := signedIn(t, router, "Léa")
	f1 := finishItem("f1", 1, startOf(deps, "r1").Add(30*time.Minute))
	assertStatuses(t, batched(t, router, lea.Token, f1), map[string]string{"f1": "sent"})
	log.Close()

	reopened, log := openDeps(t, dir)
	defer log.Close()
	if _, ok := reopened.Contests.Current().State().Messages["f1"]; !ok {
		t.Fatal("acknowledged finish lost on restart")
	}
	assertStatuses(t, batched(t, server.NewLocalNetworkRouter(reopened), lea.Token, f1), map[string]string{"f1": "sent"})
}

type failingAppender struct{ fail bool }

func (a *failingAppender) Append(json.RawMessage) error { return a.AppendAll(nil) }

func (a *failingAppender) AppendAll([]json.RawMessage) error {
	if a.fail {
		return errors.New("disk full")
	}
	return nil
}

// testlogToBuffer keeps the records for the test to read: the error this test causes must not fail it.
func testlogToBuffer(buffer *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buffer, nil))
}

func TestNothingIsAcknowledgedWhenTheItemsCannotBeLogged(t *testing.T) {
	appender := &failingAppender{}
	setup, _, err := setupfile.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := contest.Open(appender, nil, setup, nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	w, err := web.New(web.Embedded, false, "dev")
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	deps := server.Deps{Contests: fixedContest{store}, Web: w, Log: testlogToBuffer(&logged), TunnelURL: func() string { return "" }, Timings: server.DefaultTimings(), Now: time.Now}
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	lea := signedIn(t, router, "Léa")
	appender.fail = true
	res := sendBatch(t, router, lea.Token, "", finishItem("f1", 1, startOf(deps, "r1").Add(time.Minute)))
	if got := decode[errorReply](t, res, http.StatusInternalServerError); got.Error != "server_error" {
		t.Errorf("error %q", got.Error)
	}
	if strings.Contains(res.Body.String(), "sent") || !strings.Contains(logged.String(), "disk full") {
		t.Errorf("reply %s, log %s", res.Body, logged.String())
	}
}

func TestBatchCarriesTheContestDataWhenItsVersionDiffers(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	lea := signedIn(t, router, "Léa")

	first := decode[batchReply](t, sendBatch(t, router, lea.Token, ""), http.StatusOK)
	if first.Data == nil || first.DataVersion == "" {
		t.Fatalf("no contest data for an unknown version: %+v", first)
	}
	data := *first.Data
	if len(data.Rounds) != 2 || data.Rounds[0].ID != "r1" || data.Rounds[0].Name != "Solo" || data.Rounds[0].PieceTotal != 500 || data.Rounds[0].TimeLimitSeconds != 5400 {
		t.Errorf("rounds %+v", data.Rounds)
	}
	if data.Rounds[0].Start == nil || *data.Rounds[0].Start != startOf(deps, "r1").UTC().Format("2006-01-02T15:04:05.000Z07:00") || data.Rounds[1].Start != nil {
		t.Errorf("starts %v, %v", data.Rounds[0].Start, data.Rounds[1].Start)
	}
	if len(data.Teams) != 4 || data.Teams[3].Number != 4 || data.Teams[3].Names != "Léa, Marc" || data.Teams[3].RoundID != "r2" {
		t.Errorf("teams %+v", data.Teams)
	}

	same := decode[batchReply](t, sendBatch(t, router, lea.Token, first.DataVersion), http.StatusOK)
	if same.Data != nil || same.DataVersion != first.DataVersion {
		t.Errorf("data sent again for an unchanged version: %+v", same)
	}
	assertRecentLaptopTime(t, same.LaptopTime)

	changeSetup := func(change func(*contest.Setup)) {
		_, err := deps.Contests.Current().ChangeSetup(func(setup contest.Setup) (contest.Setup, error) { change(&setup); return setup, nil })
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, change := range []struct {
		name string
		make func()
	}{
		{"team added", func() { addTeam(t, deps, 5, "r2", "Noé") }},
		{"round started", func() { record(t, deps, contest.RoundStarted{RoundID: "r2"}) }},
		{"start corrected", func() {
			record(t, deps, contest.RoundStartCorrected{RoundID: "r1", StartedAt: startOf(deps, "r1").Add(-time.Minute)})
		}},
		{"round added", func() {
			changeSetup(func(s *contest.Setup) {
				s.Rounds = append(s.Rounds, contest.RoundSetup{ID: "r3", Name: "Trio", PieceTotal: 300, TimeLimitSeconds: 3600})
			})
		}},
		{"team name given while its round runs", func() { changeSetup(func(s *contest.Setup) { s.Teams[0].Name = "The Puzzlers" }) }},
	} {
		version := same.DataVersion
		change.make()
		same = decode[batchReply](t, sendBatch(t, router, lea.Token, version), http.StatusOK)
		if same.Data == nil || same.DataVersion == version {
			t.Errorf("after %s: version %q unchanged or no data", change.name, version)
		}
	}

	contestData := decode[contestReply](t, sendJSON(t, router, http.MethodGet, "/api/judge/contest", lea.Token, nil), http.StatusOK)
	if contestData.DataVersion != same.DataVersion || len(contestData.Data.Teams) != 5 || len(contestData.Data.Rounds) != 3 {
		t.Errorf("contest data %+v", contestData)
	}
	assertRecentLaptopTime(t, contestData.LaptopTime)
}

func TestContestDataAndBatchRefuseAMissingOrUnknownToken(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewTunnelRouter(deps)
	for token, code := range map[string]string{"": "missing_token", "nope": "unknown_token"} {
		if got := decode[errorReply](t, sendJSON(t, router, http.MethodGet, "/api/judge/contest", token, nil), http.StatusUnauthorized); got.Error != code {
			t.Errorf("contest data with token %q: error %q, want %q", token, got.Error, code)
		}
		res := sendBatch(t, router, token, "", finishItem("f1", 1, time.Now()))
		if got := decode[errorReply](t, res, http.StatusUnauthorized); got.Error != code {
			t.Errorf("batch with token %q: error %q, want %q", token, got.Error, code)
		}
	}
	if len(deps.Contests.Current().State().Messages) != 0 {
		t.Error("an item without a valid token was logged")
	}
}

func TestEveryRouterServesTheJudgeAPI(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	for i, router := range []http.Handler{server.NewLocalhostRouter(deps), server.NewLocalNetworkRouter(deps), server.NewTunnelRouter(deps)} {
		number := i + 1
		judge := signedIn(t, router, "Léa")
		decode[contestReply](t, sendJSON(t, router, http.MethodGet, "/api/judge/contest", judge.Token, nil), http.StatusOK)
		id := "count-" + judge.JudgeID
		reply := batched(t, router, judge.Token, countItem(id, number, 3, "placed", startOf(deps, "r1").Add(91*time.Minute)))
		assertStatuses(t, reply, map[string]string{id: "sent"})
	}
}

func TestEveryResponseCarriesTheAppHeader(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	for name, router := range map[string]http.Handler{
		"localhost":     server.NewLocalhostRouter(deps),
		"local network": server.NewLocalNetworkRouter(deps),
		"tunnel":        server.NewTunnelRouter(deps),
	} {
		responses := []*httptest.ResponseRecorder{
			get(t, router, "/"),
			get(t, router, "/static/style.css"),
			get(t, router, "/screen/"),
			get(t, router, "/no-such-page"),
			signIn(t, router, "Léa", testPin),
			sendJSON(t, router, http.MethodGet, "/api/judge/contest", "", nil),
			sendBatch(t, router, "", ""),
		}
		for i, res := range responses {
			if res.Header().Get(server.AppHeader) != "1" {
				t.Errorf("%s router, response %d (%d): no app header", name, i, res.Code)
			}
		}
	}
}

type fixedContest struct{ store *contest.Store }

func (f fixedContest) Current() *contest.Store { return f.store }

func (f fixedContest) CurrentFolder() string { return "fixed" }

func (f fixedContest) List() ([]contests.Entry, error) {
	return []contests.Entry{{Folder: "fixed", Store: f.store}}, nil
}

func (f fixedContest) Create(string) (string, error) { return "", errors.New("fixed contest") }

func (f fixedContest) Switch(string) error { return errors.New("fixed contest") }

func (f fixedContest) Delete(string) error { return errors.New("fixed contest") }
