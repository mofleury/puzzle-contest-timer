package server_test

import (
	"net/http"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/server"
)

func TestSignInAndContestDataCarryTheContestID(t *testing.T) {
	deps := newDeps(t)
	judgeContest(t, deps)
	router := server.NewLocalNetworkRouter(deps)
	id := deps.Contests.Current().State().ContestID
	if id == "" {
		t.Fatal("the contest has no ID")
	}
	reply := signedIn(t, router, "Léa")
	if reply.ContestID != id {
		t.Errorf("sign-in gave contest ID %q, want %q", reply.ContestID, id)
	}
	data := decode[contestReply](t, sendJSON(t, router, http.MethodGet, "/api/judge/contest", reply.Token, nil), http.StatusOK)
	if data.Data.ContestID != id {
		t.Errorf("contest data gave contest ID %q, want %q", data.Data.ContestID, id)
	}
}
