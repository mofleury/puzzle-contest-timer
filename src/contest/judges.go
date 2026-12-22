package contest

import (
	"cmp"
	"slices"
	"time"
)

// Judge sign-ins. The log keeps only a hash of each token: the data folder may be copied, and a token is valid for
// the whole contest.

// JudgePinSet gives the judge PIN for new sign-ins; the latest by laptop time wins and signs no one out.
type JudgePinSet struct {
	Pin string `json:"pin"`
}

func (JudgePinSet) Kind() string { return "judge_pin_set" }

func (JudgePinSet) Facts() Facts {
	return Facts{Author: Organizer}
}

func (p JudgePinSet) apply(state *State, _ time.Time) {
	state.JudgePin = p.Pin
}

// The routes a phone reaches the laptop by. They are separate origins, so a judge who switches signs in again: the
// route of the sign-in is the judge's route.
const (
	RouteInternet = "internet"
	RouteLocal    = "local"
)

// JudgeSignedIn's Route is empty in logs written before it existed.
type JudgeSignedIn struct {
	JudgeID   string `json:"judge_id"`
	Name      string `json:"name"`
	TokenHash string `json:"token_hash"`
	Route     string `json:"route,omitempty"`
}

func (JudgeSignedIn) Kind() string { return "judge_signed_in" }

func (p JudgeSignedIn) Facts() Facts {
	return Facts{Author: p.JudgeID}
}

func (p JudgeSignedIn) apply(state *State, at time.Time) {
	if state.Judges == nil {
		state.Judges = map[string]Judge{}
	}
	state.Judges[p.JudgeID] = Judge{ID: p.JudgeID, Name: p.Name, TokenHash: p.TokenHash, Route: p.Route, SignedInAt: at}
}

type JudgeSignedOut struct {
	JudgeID string `json:"judge_id"`
}

func (JudgeSignedOut) Kind() string { return "judge_signed_out" }

func (p JudgeSignedOut) Facts() Facts {
	return Facts{Author: p.JudgeID}
}

func (p JudgeSignedOut) apply(state *State, _ time.Time) {
	judge, ok := state.Judges[p.JudgeID]
	if !ok {
		return
	}
	judge.SignedOut = true
	state.Judges[p.JudgeID] = judge
}

type Judge struct {
	ID         string
	Name       string
	TokenHash  string
	Route      string
	SignedInAt time.Time
	SignedOut  bool
}

func JudgeByTokenHash(state State, tokenHash string) (Judge, bool) {
	for _, judge := range state.Judges {
		if judge.TokenHash == tokenHash {
			return judge, true
		}
	}
	return Judge{}, false
}

// SignedInJudges are the judges not signed out, by sign-in time, ties by ID.
func SignedInJudges(state State) []Judge {
	var judges []Judge
	for _, judge := range state.Judges {
		if !judge.SignedOut {
			judges = append(judges, judge)
		}
	}
	slices.SortFunc(judges, func(a, b Judge) int {
		return cmp.Or(a.SignedInAt.Compare(b.SignedInAt), cmp.Compare(a.ID, b.ID))
	})
	return judges
}

// storeMessage keeps a judge message by its own ID, so a resent message is found whatever it is; the first by laptop
// time stays.
func storeMessage(state *State, id string, message Payload) {
	if state.Messages == nil {
		state.Messages = map[string]Payload{}
	}
	if _, known := state.Messages[id]; !known {
		state.Messages[id] = message
	}
}
