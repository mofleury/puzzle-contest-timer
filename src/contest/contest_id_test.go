package contest_test

import (
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

func TestTheContestIDIsMadeAtTheFirstSaveAndNeverChanges(t *testing.T) {
	dir := t.TempDir()
	store := openStore(t, dir, func() time.Time { return t0 })
	if id := store.State().ContestID; id != "" {
		t.Fatalf("contest ID %q before any setup", id)
	}
	setSetup(t, store, contest.Setup{Contest: contest.Contest{Name: "Day", Date: "2026-12-20"}})
	id := store.State().ContestID
	if len(id) < 16 {
		t.Fatalf("contest ID %q is not random enough", id)
	}

	assertAccepted(t, store, func(s *contest.Setup) { s.Contest.Name = "Renamed"; s.ContestID = "forged" })
	if got := store.State().ContestID; got != id {
		t.Errorf("an edit changed the contest ID from %q to %q", id, got)
	}

	reopened := openStore(t, dir, func() time.Time { return t0 })
	if got := reopened.State().ContestID; got != id {
		t.Errorf("after a restart the contest ID is %q, want %q", got, id)
	}

	other := openStore(t, t.TempDir(), func() time.Time { return t0 })
	setSetup(t, other, contest.Setup{Contest: contest.Contest{Name: "Day", Date: "2026-12-20"}})
	if other.State().ContestID == id {
		t.Error("two contests got the same ID")
	}
}
