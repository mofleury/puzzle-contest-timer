package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// liveServer is the laptop app over a real listener, restartable on the same data folder.
type liveServer struct {
	t    *testing.T
	dir  string
	mu   sync.RWMutex
	srv  *httptest.Server
	log  *eventlog.Log
	deps server.Deps
}

func startLiveServer(t *testing.T, dir string) *liveServer {
	l := &liveServer{t: t, dir: dir}
	l.open()
	return l
}

func (l *liveServer) open() {
	l.deps, l.log = openDeps(l.t, l.dir)
	l.srv = httptest.NewServer(server.NewTunnelRouter(l.deps))
}

func (l *liveServer) close() {
	l.srv.Close()
	l.log.Close()
}

func (l *liveServer) restart() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.close()
	l.open()
}

func (l *liveServer) url() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.srv.URL
}

// simJudge is one phone: an outbox of every item made, in order, and the IDs the laptop acknowledged.
type simJudge struct {
	name    string
	rng     *rand.Rand
	token   string
	judgeID string
	outbox  []item
	want    map[string]contest.Payload
	acked   map[string]bool
	live    []item
	nextID  int
	start   time.Time
}

const simTimeLayout = "2006-01-02T15:04:05.000Z07:00"

func (j *simJudge) id() string {
	j.nextID++
	return fmt.Sprintf("%s-%d", j.name, j.nextID)
}

func (j *simJudge) at(minutes float64) time.Time {
	return j.start.Add(time.Duration(minutes * float64(time.Minute))).UTC().Truncate(time.Millisecond)
}

func (j *simJudge) finish(number int, tap time.Time) {
	f := item{"id": j.id(), "kind": "finish", "number": number, "tap_time": tap.Format(simTimeLayout), "clock_gap_ms": j.rng.IntN(800) - 400}
	p := contest.FinishRecorded{FinishID: f["id"].(string), Number: number, TapTime: tap, ClockGapMS: f["clock_gap_ms"].(int), Judge: j.judgeID}
	if j.rng.IntN(3) > 0 {
		next := contest.ClockGap{MS: p.ClockGapMS, ErrorMS: 20}
		if j.rng.IntN(5) == 0 {
			next.MS += 5000
		}
		p.PhoneTapTime, p.ClockGapErrorMS, p.NextClockGap = tap.Add(time.Duration(p.ClockGapMS)*time.Millisecond), 30, next
		f["phone_tap_time"], f["clock_gap_error_ms"] = p.PhoneTapTime.Format(simTimeLayout), 30
		f["next_clock_gap"] = map[string]int{"ms": next.MS, "error_ms": next.ErrorMS}
	}
	if j.rng.IntN(5) == 0 {
		p.AdjustedTime = tap.Add(-time.Second)
		f["adjusted_time"] = p.AdjustedTime.Format(simTimeLayout)
	}
	j.add(f, p)
	j.live = append(j.live, f)
}

func (j *simJudge) cancel() (tap time.Time, ok bool) {
	if len(j.live) == 0 {
		return time.Time{}, false
	}
	i := j.rng.IntN(len(j.live))
	f := j.live[i]
	j.live = append(j.live[:i], j.live[i+1:]...)
	c := item{"id": j.id(), "kind": "cancel", "finish_id": f["id"]}
	j.add(c, contest.FinishCancelled{ID: c["id"].(string), FinishID: f["id"].(string), Judge: j.judgeID})
	tap, _ = time.Parse(time.RFC3339, f["tap_time"].(string))
	return tap.UTC(), true
}

func (j *simJudge) count() {
	number, pieces := 1+j.rng.IntN(30), j.rng.IntN(500)
	mode := []string{contest.CountPlaced, contest.CountRemaining}[j.rng.IntN(2)]
	countedAt := j.at(88 + 6*j.rng.Float64())
	c := item{"id": j.id(), "kind": "count", "number": number, "pieces": pieces, "mode": mode, "counted_at": countedAt.Format(simTimeLayout)}
	j.add(c, contest.CountRecorded{ID: c["id"].(string), Number: number, Pieces: pieces, Mode: mode, Judge: j.judgeID, CountedAt: countedAt})
}

func (j *simJudge) add(i item, p contest.Payload) {
	j.outbox = append(j.outbox, i)
	j.want[i["id"].(string)] = p
}

// act makes one judge action: a finish, a correction (a cancel and a new finish with the same tap), a deletion or a
// count. Numbers above 25 are unknown to the contest.
func (j *simJudge) act() {
	switch roll := j.rng.IntN(100); {
	case roll < 45:
		j.finish(1+j.rng.IntN(30), j.at(20+80*j.rng.Float64()))
	case roll < 60:
		if tap, ok := j.cancel(); ok {
			j.finish(1+j.rng.IntN(30), tap)
		}
	case roll < 70:
		j.cancel()
	case roll < 90:
		j.count()
	}
}

func (j *simJudge) unsent(resendSome bool) []item {
	var items []item
	for _, i := range j.outbox {
		if !j.acked[i["id"].(string)] || (resendSome && j.rng.IntN(4) == 0) {
			items = append(items, i)
		}
	}
	return items
}

// send posts the items and gives the reply, or nil when the request failed (the laptop restarting).
func send(t *testing.T, client *http.Client, url, token string, items []item) *batchReply {
	body, err := json.Marshal(map[string]any{"items": items, "data_version": ""})
	if err != nil {
		t.Error(err)
		return nil
	}
	req, err := http.NewRequest(http.MethodPost, url+"/api/judge/batch", bytes.NewReader(body))
	if err != nil {
		t.Error(err)
		return nil
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("batch answered %d", res.StatusCode)
		return nil
	}
	var reply batchReply
	if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
		return nil
	}
	return &reply
}

func (j *simJudge) take(t *testing.T, reply *batchReply) {
	for id, result := range reply.Results {
		switch result.Status {
		case "sent", "flagged":
			j.acked[id] = true
		default:
			t.Errorf("%s: %s answered %q", j.name, id, result.Status)
		}
	}
}

func (j *simJudge) signIn(t *testing.T, client *http.Client, url string) {
	body, _ := json.Marshal(map[string]string{"name": j.name, "pin": testPin})
	res, err := client.Post(url+"/api/judge/sign-in", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var reply signInReply
	if err := json.NewDecoder(res.Body).Decode(&reply); err != nil || reply.Token == "" {
		t.Fatalf("%s cannot sign in: %v %+v", j.name, err, reply)
	}
	j.token, j.judgeID = reply.Token, reply.JudgeID
}

func TestSimulatedJudgesGetEveryItemLoggedExactlyOnce(t *testing.T) {
	const judges, steps, restartAfter = 8, 30, 100
	dir := t.TempDir()
	live := startLiveServer(t, dir)
	setupContest(t, live.deps)
	record(t, live.deps, contest.JudgePinSet{Pin: testPin})
	for n := 1; n <= 25; n++ {
		roundID := "r1"
		if n > 20 {
			roundID = "r2"
		}
		addTeam(t, live.deps, n, roundID, fmt.Sprintf("Team %d", n))
	}
	record(t, live.deps, contest.RoundStarted{RoundID: "r1"})
	start := startOf(live.deps, "r1")

	client := &http.Client{Timeout: 10 * time.Second}
	var requests atomic.Int64
	var restartOnce sync.Once
	restarted := make(chan struct{})
	post := func(token string, items []item) *batchReply {
		if requests.Add(1) == restartAfter {
			restartOnce.Do(func() {
				go func() {
					live.restart()
					close(restarted)
				}()
			})
		}
		return send(t, client, live.url(), token, items)
	}

	sims := make([]*simJudge, judges)
	var wg sync.WaitGroup
	for n := range judges {
		j := &simJudge{
			name:  fmt.Sprintf("judge%d", n),
			rng:   rand.New(rand.NewPCG(2026, uint64(n))),
			want:  map[string]contest.Payload{},
			acked: map[string]bool{},
			start: start,
		}
		j.signIn(t, client, live.url())
		sims[n] = j
		wg.Go(func() {
			for range steps {
				j.act()
				if j.rng.IntN(7) == 0 {
					continue
				}
				items := j.unsent(j.rng.IntN(5) == 0)
				copies := 1
				if j.rng.IntN(7) == 0 {
					copies = 2
				}
				replies := make([]*batchReply, copies)
				var sends sync.WaitGroup
				for k := range replies {
					sends.Go(func() { replies[k] = post(j.token, items) })
				}
				sends.Wait()
				for _, reply := range replies {
					if reply != nil && j.rng.IntN(10) >= 3 {
						j.take(t, reply)
					}
				}
			}
		})
	}
	wg.Wait()
	select {
	case <-restarted:
	case <-time.After(30 * time.Second):
		t.Fatalf("the laptop never restarted: %d requests", requests.Load())
	}

	for _, j := range sims {
		for try := 0; len(j.unsent(false)) > 0; try++ {
			if try == 20 {
				t.Fatalf("%s: items never acknowledged", j.name)
			}
			if reply := send(t, client, live.url(), j.token, j.unsent(false)); reply != nil {
				j.take(t, reply)
			}
		}
	}
	final := live.deps.Contests.Current().State()
	live.close()

	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	logged := map[string]int{}
	var reference []contest.Event
	for _, line := range lines {
		e, err := contest.Decode(line)
		if err != nil {
			t.Fatal(err)
		}
		switch p := e.Payload.(type) {
		case contest.FinishRecorded:
			logged[p.FinishID]++
		case contest.FinishCancelled:
			logged[p.ID]++
		case contest.CountRecorded:
			logged[p.ID]++
		default:
			reference = append(reference, e)
		}
	}
	made := 0
	for _, j := range sims {
		for id, p := range j.want {
			made++
			if logged[id] != 1 {
				t.Errorf("%s logged %d times", id, logged[id])
			}
			reference = append(reference, contest.Event{At: start, Payload: p})
		}
	}
	if len(logged) != made {
		t.Errorf("%d item IDs logged, %d made", len(logged), made)
	}
	if made < judges*steps/2 {
		t.Errorf("only %d items made", made)
	}

	want := contest.Build(live.deps.Contests.Current().Setup(), reference)
	for _, roundID := range []string{"r1", "r2"} {
		if got, want := contest.Ranking(final, roundID), contest.Ranking(want, roundID); !reflect.DeepEqual(got, want) {
			t.Errorf("ranking of %s\n got %+v\nwant %+v", roundID, got, want)
		}
	}
	gotFlags, wantFlags := contest.Flags(final), contest.Flags(want)
	if !reflect.DeepEqual(gotFlags, wantFlags) {
		t.Errorf("flags\n got %+v\nwant %+v", gotFlags, wantFlags)
	}
	if len(wantFlags) == 0 {
		t.Error("no flag at all: the simulation does not exercise the flags")
	}
	if !slices.ContainsFunc(wantFlags, func(f contest.Flag) bool { return f.Code == contest.FlagUncertain }) {
		t.Error("no uncertain time: the simulation does not exercise the clock gaps")
	}
	t.Logf("%d items, %d requests, %d flags", made, requests.Load(), len(wantFlags))
}
