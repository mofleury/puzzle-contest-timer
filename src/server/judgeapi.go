// The judge page's JSON API, served by every router: sign-in, contest data and the batch of a phone's outbox. Every
// reply carries the laptop's time. Times are RFC 3339 strings; replies give them in UTC with milliseconds.
package server

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

const apiTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// failedSignIns serves failed sign-ins one at a time, across every router, so the delay also slows parallel guesses.
var failedSignIns sync.Mutex

const (
	statusSent      = "sent"
	statusFlagged   = "flagged"
	statusError     = "error"
	statusInvalid   = "invalid"
	statusSignedOut = "signed_out"
)

const (
	authMissingToken = "missing_token"
	authUnknownToken = "unknown_token"
	authSignedOut    = "signed_out"
)

func (h handlers) addJudgeAPI(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/judge/sign-in", h.signIn)
	mux.HandleFunc("GET /api/judge/contest", h.judgeContest)
	mux.HandleFunc("POST /api/judge/batch", h.batch)
}

func apiTime(t time.Time) string { return t.UTC().Format(apiTimeLayout) }

func optionalAPITime(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	text := apiTime(t)
	return &text
}

func parseAPITime(text string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, text)
	return t.UTC(), err == nil
}

func (h handlers) laptopTime() string { return apiTime(h.Now()) }

type errorReply struct {
	Error      string `json:"error"`
	LaptopTime string `json:"laptop_time"`
}

func (h handlers) writeJSON(w http.ResponseWriter, status int, reply any) {
	body, err := json.Marshal(reply)
	if err != nil {
		h.Log.Error("cannot encode the reply", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(body)
}

func (h handlers) writeError(w http.ResponseWriter, status int, code string) {
	h.writeJSON(w, status, errorReply{Error: code, LaptopTime: h.laptopTime()})
}

func readJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, into any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(into) == nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type signInRequest struct {
	Name string `json:"name"`
	Pin  string `json:"pin"`
}

type signInReply struct {
	ContestID  string `json:"contest_id"`
	Token      string `json:"token"`
	JudgeID    string `json:"judge_id"`
	Name       string `json:"name"`
	LaptopTime string `json:"laptop_time"`
}

func (h handlers) signIn(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	var req signInRequest
	if !readJSON(w, r, 64<<10, &req) {
		h.writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	name := strings.TrimSpace(req.Name)
	pin := store.State().JudgePin
	switch {
	case name == "":
		h.refuseSignIn(w, "name_missing")
		return
	case pin == "" || subtle.ConstantTimeCompare([]byte(req.Pin), []byte(pin)) != 1:
		h.refuseSignIn(w, "wrong_pin")
		return
	}
	token, judgeID := rand.Text(), rand.Text()
	if _, err := store.Record(contest.JudgeSignedIn{JudgeID: judgeID, Name: name, TokenHash: tokenHash(token), Route: h.route}); err != nil {
		h.Log.Error("cannot record the sign-in", "err", err)
		h.writeError(w, http.StatusInternalServerError, "server_error")
		return
	}
	h.writeJSON(w, http.StatusOK, signInReply{ContestID: store.State().ContestID, Token: token, JudgeID: judgeID, Name: name, LaptopTime: h.laptopTime()})
}

func (h handlers) refuseSignIn(w http.ResponseWriter, code string) {
	failedSignIns.Lock()
	time.Sleep(h.Timings.FailedSignIn)
	failedSignIns.Unlock()
	h.writeError(w, http.StatusForbidden, code)
}

func bearerToken(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return strings.TrimSpace(token)
}

// authenticate gives the judge of the token, or the reason it is refused.
func authenticate(state contest.State, token string) (contest.Judge, string) {
	if token == "" {
		return contest.Judge{}, authMissingToken
	}
	judge, ok := contest.JudgeByTokenHash(state, tokenHash(token))
	switch {
	case !ok:
		return contest.Judge{}, authUnknownToken
	case judge.SignedOut:
		return contest.Judge{}, authSignedOut
	}
	return judge, ""
}

type roundData struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	PieceTotal       int     `json:"piece_total"`
	TimeLimitSeconds int     `json:"time_limit_seconds"`
	Start            *string `json:"start"`
}

type teamData struct {
	Number  int    `json:"number"`
	Names   string `json:"names"`
	RoundID string `json:"round_id"`
}

type contestData struct {
	ContestID string      `json:"contest_id"`
	Rounds    []roundData `json:"rounds"`
	Teams     []teamData  `json:"teams"`
}

func newContestData(state contest.State) contestData {
	data := contestData{ContestID: state.ContestID, Rounds: []roundData{}, Teams: []teamData{}}
	for _, round := range state.Rounds {
		data.Rounds = append(data.Rounds, roundData{
			ID:               round.ID,
			Name:             round.Name,
			PieceTotal:       round.PieceTotal,
			TimeLimitSeconds: int(round.TimeLimit / time.Second),
			Start:            optionalAPITime(round.Start()),
		})
	}
	teams := append([]contest.Team(nil), state.Teams...)
	sortTeams(teams)
	for _, team := range teams {
		data.Teams = append(data.Teams, teamData{Number: team.Number, Names: team.Name, RoundID: team.RoundID})
	}
	return data
}

// version changes whenever anything the phone shows from the data changes.
func (data contestData) version() string {
	body, _ := json.Marshal(data)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:8])
}

type contestReply struct {
	Data        contestData `json:"data"`
	DataVersion string      `json:"data_version"`
	LaptopTime  string      `json:"laptop_time"`
}

func (h handlers) judgeContest(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	state := store.State()
	if _, refused := authenticate(state, bearerToken(r)); refused != "" {
		h.writeError(w, http.StatusUnauthorized, refused)
		return
	}
	data := newContestData(state)
	h.writeJSON(w, http.StatusOK, contestReply{Data: data, DataVersion: data.version(), LaptopTime: h.laptopTime()})
}

type batchRequest struct {
	Items       []json.RawMessage `json:"items"`
	DataVersion string            `json:"data_version"`
}

type batchItem struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Number       int    `json:"number"`
	TapTime      string `json:"tap_time"`
	AdjustedTime string `json:"adjusted_time"`
	ClockGapMS   int    `json:"clock_gap_ms"`
	// PhoneTapTime and the two fields after it come only from phones that correct their times.
	PhoneTapTime    string           `json:"phone_tap_time"`
	ClockGapErrorMS int              `json:"clock_gap_error_ms"`
	NextClockGap    contest.ClockGap `json:"next_clock_gap"`
	FinishID        string           `json:"finish_id"`
	Pieces          *int             `json:"pieces"`
	Mode            string           `json:"mode"`
	CountedAt       string           `json:"counted_at"`
}

type itemResult struct {
	Status string    `json:"status"`
	Flag   *flagData `json:"flag,omitempty"`
}

type batchReply struct {
	Results     map[string]itemResult `json:"results"`
	LaptopTime  string                `json:"laptop_time"`
	DataVersion string                `json:"data_version,omitempty"`
	Data        *contestData          `json:"data,omitempty"`
}

// message is one item of a batch: its contest event without the judge, or nil when the item is invalid.
type message struct {
	id      string
	payload contest.Payload
}

// batch logs the new items of one request with a single sync before replying, so an acknowledged item is on disk.
func (h handlers) batch(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	var req batchRequest
	if !readJSON(w, r, 8<<20, &req) {
		h.writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	messages := make([]message, len(req.Items))
	for i, raw := range req.Items {
		messages[i] = parseItem(raw)
	}
	token := bearerToken(r)
	var judge contest.Judge
	refused := ""
	results := map[string]itemResult{}
	known := map[string]bool{}
	conflicting := map[string]bool{}
	state, err := store.RecordFrom(func(state contest.State) []contest.Payload {
		if judge, refused = authenticate(state, token); refused != "" {
			return nil
		}
		var payloads []contest.Payload
		pending := map[string]contest.Payload{}
		for _, m := range messages {
			if m.payload == nil {
				results[m.id] = itemResult{Status: statusInvalid}
				continue
			}
			p := withJudge(m.payload, judge.ID)
			logged, ok := state.Messages[m.id]
			if !ok {
				logged, ok = pending[m.id]
			}
			switch {
			case !ok:
				pending[m.id] = p
				payloads = append(payloads, p)
				known[m.id] = true
			case sameMessage(logged, p):
				known[m.id] = true
			default:
				conflicting[m.id] = true
			}
		}
		return payloads
	})
	if err != nil {
		h.Log.Error("cannot record the batch", "err", err)
		h.writeError(w, http.StatusInternalServerError, "server_error")
		return
	}
	switch refused {
	case authMissingToken, authUnknownToken:
		h.writeError(w, http.StatusUnauthorized, refused)
		return
	case authSignedOut:
		for _, m := range messages {
			results[m.id] = itemResult{Status: statusSignedOut}
		}
		h.writeJSON(w, http.StatusOK, batchReply{Results: results, LaptopTime: h.laptopTime()})
		return
	}
	flags := contest.FlagByReport(state)
	for id := range conflicting {
		results[id] = itemResult{Status: statusError}
	}
	for id := range known {
		if conflicting[id] {
			continue
		}
		flag, flagged := flags[id]
		if !flagged {
			results[id] = itemResult{Status: statusSent}
			continue
		}
		results[id] = itemResult{Status: statusFlagged, Flag: newFlagData(state, flag, judge.ID)}
	}
	data := newContestData(state)
	reply := batchReply{Results: results, LaptopTime: h.laptopTime(), DataVersion: data.version()}
	if req.DataVersion != reply.DataVersion {
		reply.Data = &data
	}
	h.writeJSON(w, http.StatusOK, reply)
}

func parseItem(raw json.RawMessage) message {
	var item batchItem
	if err := json.Unmarshal(raw, &item); err != nil {
		var withID struct {
			ID string `json:"id"`
		}
		json.Unmarshal(raw, &withID)
		return message{id: withID.ID}
	}
	m := message{id: item.ID}
	if item.ID == "" {
		return m
	}
	switch item.Kind {
	case "finish":
		tap, tapOK := parseAPITime(item.TapTime)
		var adjusted time.Time
		adjustedOK := true
		if item.AdjustedTime != "" {
			adjusted, adjustedOK = parseAPITime(item.AdjustedTime)
		}
		var phoneTap time.Time
		phoneTapOK := true
		if item.PhoneTapTime != "" {
			phoneTap, phoneTapOK = parseAPITime(item.PhoneTapTime)
		}
		if item.Number > 0 && tapOK && adjustedOK && phoneTapOK {
			m.payload = contest.FinishRecorded{
				FinishID:        item.ID,
				Number:          item.Number,
				TapTime:         tap,
				AdjustedTime:    adjusted,
				ClockGapMS:      item.ClockGapMS,
				PhoneTapTime:    phoneTap,
				ClockGapErrorMS: item.ClockGapErrorMS,
				NextClockGap:    item.NextClockGap,
			}
		}
	case "cancel":
		if item.FinishID != "" {
			m.payload = contest.FinishCancelled{ID: item.ID, FinishID: item.FinishID}
		}
	case "count":
		countedAt, countedOK := parseAPITime(item.CountedAt)
		validMode := item.Mode == contest.CountPlaced || item.Mode == contest.CountRemaining
		if item.Number > 0 && item.Pieces != nil && *item.Pieces >= 0 && validMode && countedOK {
			m.payload = contest.CountRecorded{
				ID:        item.ID,
				Number:    item.Number,
				Pieces:    *item.Pieces,
				Mode:      item.Mode,
				CountedAt: countedAt,
			}
		}
	}
	return m
}

func withJudge(p contest.Payload, judge string) contest.Payload {
	switch m := p.(type) {
	case contest.FinishRecorded:
		m.Judge = judge
		return m
	case contest.FinishCancelled:
		m.Judge = judge
		return m
	case contest.CountRecorded:
		m.Judge = judge
		return m
	}
	return p
}

// sameMessage compares two messages without their judge: a judge signed out and in again resends their queued items
// under a new sign-in ID.
func sameMessage(a, b contest.Payload) bool {
	lineA, errA := contest.Encode(contest.Event{Payload: withJudge(a, "")})
	lineB, errB := contest.Encode(contest.Event{Payload: withJudge(b, "")})
	return errA == nil && errB == nil && string(lineA) == string(lineB)
}

// flagData is what the phone needs to word a flag. RoundID is empty for an unknown number; Time is the report's finish
// time or count time; Start and LimitEnd are null while the round is not started.
type flagData struct {
	Code             string         `json:"code"`
	ReportKind       string         `json:"item"`
	RoundID          string         `json:"round_id"`
	Number           int            `json:"number"`
	Time             *string        `json:"time"`
	ElapsedSeconds   int            `json:"elapsed_seconds"`
	TimeLimitSeconds int            `json:"time_limit_seconds"`
	Start            *string        `json:"start"`
	LimitEnd         *string        `json:"limit_end"`
	Other            *flagOtherData `json:"other"`
}

type flagOtherData struct {
	ReportKind     string  `json:"item"`
	ReportID       string  `json:"item_id"`
	JudgeName      string  `json:"judge_name"`
	ByOrganizer    bool    `json:"by_organizer"`
	Mine           bool    `json:"mine"`
	Time           *string `json:"time"`
	ElapsedSeconds int     `json:"elapsed_seconds"`
	Pieces         int     `json:"pieces"`
	Mode           string  `json:"mode"`
}

func newFlagData(state contest.State, flag contest.Flag, judgeID string) *flagData {
	data := &flagData{
		Code:             flag.Code,
		ReportKind:       flag.ReportKind,
		RoundID:          flag.RoundID,
		Number:           flag.Number,
		Time:             optionalAPITime(flag.Time),
		ElapsedSeconds:   int(flag.Elapsed / time.Second),
		TimeLimitSeconds: int(flag.TimeLimit / time.Second),
		Start:            optionalAPITime(flag.Start),
		LimitEnd:         optionalAPITime(flag.LimitEnd),
	}
	if other := flag.Other; other.ReportID != "" {
		data.Other = &flagOtherData{
			ReportKind:     other.ReportKind,
			ReportID:       other.ReportID,
			JudgeName:      state.Judges[other.Judge].Name,
			ByOrganizer:    other.Judge == contest.Organizer,
			Mine:           other.Judge == judgeID,
			Time:           optionalAPITime(other.Time),
			ElapsedSeconds: int(other.Elapsed / time.Second),
			Pieces:         other.Pieces,
			Mode:           other.Mode,
		}
	}
	return data
}
