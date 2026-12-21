package contests_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/contests"
)

func open(t *testing.T, dir string) *contests.Contests {
	t.Helper()
	c, err := contests.Open(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func create(t *testing.T, c *contests.Contests, name string) string {
	t.Helper()
	folder, err := c.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestFirstOpenCreatesAndOpensOneNamedContest(t *testing.T) {
	c := open(t, t.TempDir())
	state := c.Current().State()
	if state.ContestID == "" || !strings.HasPrefix(c.CurrentFolder(), "puzzle-contest-") || state.Contest.Name != contests.DefaultName {
		t.Errorf("folder %q, contest ID %q, name %q", c.CurrentFolder(), state.ContestID, state.Contest.Name)
	}
	if state.ScreenKey == "" || state.JudgePin == "" {
		t.Errorf("screen key %q, judge PIN %q", state.ScreenKey, state.JudgePin)
	}
	list, err := c.List()
	if err != nil || len(list) != 1 || list[0].Folder != c.CurrentFolder() {
		t.Errorf("list %v, err %v", list, err)
	}
}

func TestReopeningTheSameFolderReopensTheSameContest(t *testing.T) {
	dir := t.TempDir()
	first := open(t, dir)
	folder, id := first.CurrentFolder(), first.Current().State().ContestID
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := open(t, dir)
	if second.CurrentFolder() != folder || second.Current().State().ContestID != id {
		t.Errorf("reopened %q %q, want %q %q", second.CurrentFolder(), second.Current().State().ContestID, folder, id)
	}
}

func TestCreateDoesNotOpenAndSwitchSurvivesARestart(t *testing.T) {
	dir := t.TempDir()
	c := open(t, dir)
	first := c.CurrentFolder()
	other := create(t, c, "Other")
	if c.CurrentFolder() != first {
		t.Fatalf("Create opened %q", c.CurrentFolder())
	}
	if err := c.Switch(other); err != nil {
		t.Fatal(err)
	}
	if c.CurrentFolder() != other {
		t.Fatalf("open %q, want %q", c.CurrentFolder(), other)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if again := open(t, dir); again.CurrentFolder() != other {
		t.Errorf("after restart %q, want %q", again.CurrentFolder(), other)
	}
}

func TestDeleteRefusesTheOpenContestAndRemovesAnother(t *testing.T) {
	dir := t.TempDir()
	c := open(t, dir)
	other := create(t, c, "Other")
	if err := c.Delete(c.CurrentFolder()); err == nil {
		t.Error("the open contest was deleted")
	}
	if err := c.Delete(other); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "contests", other)); !os.IsNotExist(err) {
		t.Errorf("folder still there: %v", err)
	}
	if list, _ := c.List(); len(list) != 1 {
		t.Errorf("list %v", list)
	}
}

func TestListGivesEveryContestSortedByFolder(t *testing.T) {
	c := open(t, t.TempDir())
	create(t, c, "Bravo")
	create(t, c, "Alpha")
	list, err := c.List()
	if err != nil || len(list) != 3 {
		t.Fatalf("list %v, err %v", list, err)
	}
	if !strings.HasPrefix(list[0].Folder, "alpha-") || !strings.HasPrefix(list[1].Folder, "bravo-") || !strings.HasPrefix(list[2].Folder, "puzzle-contest-") {
		t.Errorf("order %v", list)
	}
}

func TestFolderNamesComeFromTheContestName(t *testing.T) {
	c := open(t, t.TempDir())
	long := strings.Repeat("abcdefghi ", 5)
	for name, prefix := range map[string]string{
		"Entraînement juges": "entrainement-juges-",
		"  !! ":              "contest-",
		long:                 "abcdefghi-abcdefghi-abcdefghi-",
	} {
		folder := create(t, c, name)
		if !strings.HasPrefix(folder, prefix) || len(folder) != len(prefix)+4 {
			t.Errorf("%q gave %q, want prefix %q and 4 letters", name, folder, prefix)
		}
	}
}

func TestACutSlugEndsWithoutADash(t *testing.T) {
	c := open(t, t.TempDir())
	folder := create(t, c, strings.Repeat("a", 29)+" bbb")
	if want := strings.Repeat("a", 29) + "-"; !strings.HasPrefix(folder, want) || len(folder) != 29+1+4 {
		t.Errorf("folder %q", folder)
	}
}

func TestFolderArgumentsMustBePlainExistingNames(t *testing.T) {
	c := open(t, t.TempDir())
	for _, folder := range []string{"../x", "..", "", `a\b`, "a/b", "missing"} {
		if err := c.Switch(folder); err == nil {
			t.Errorf("Switch(%q) accepted", folder)
		}
		if err := c.Delete(folder); err == nil {
			t.Errorf("Delete(%q) accepted", folder)
		}
	}
}

func TestAStoreFromBeforeASwitchStillRecordsInItsOwnFolder(t *testing.T) {
	dir := t.TempDir()
	c := open(t, dir)
	before, folder := c.Current(), c.CurrentFolder()
	other := create(t, c, "Other")
	otherEvents := len(c.Current().Events())
	if err := c.Switch(other); err != nil {
		t.Fatal(err)
	}
	if _, err := before.Record(contest.JudgePinSet{Pin: "1234"}); err != nil {
		t.Fatal(err)
	}
	logged, err := os.ReadFile(filepath.Join(dir, "contests", folder, "events.jsonl"))
	if err != nil || len(logged) == 0 {
		t.Errorf("log %q, err %v", logged, err)
	}
	if len(c.Current().Events()) != otherEvents {
		t.Error("the open contest got the event")
	}
}

func TestCreateNamesTheContestAndGivesItAScreenKeyAndAJudgePin(t *testing.T) {
	c := open(t, t.TempDir())
	if err := c.Switch(create(t, c, "Club night")); err != nil {
		t.Fatal(err)
	}
	if state := c.Current().State(); state.Contest.Name != "Club night" || state.ScreenKey == "" || state.JudgePin == "" {
		t.Errorf("name %q, screen key %q, judge PIN %q", state.Contest.Name, state.ScreenKey, state.JudgePin)
	}
	if _, err := c.Create(""); err == nil {
		t.Error("a contest with no name was created")
	}
}

func TestAnUnnamedContestFoundOpenGetsTheDefaultName(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "contests", "old-abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "contests.json"), []byte(`{"open":"old-abcd"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c := open(t, dir)
	if state := c.Current().State(); c.CurrentFolder() != "old-abcd" || state.Contest.Name != contests.DefaultName || state.ScreenKey == "" || state.JudgePin == "" {
		t.Errorf("folder %q, name %q, screen key %q, judge PIN %q", c.CurrentFolder(), state.Contest.Name, state.ScreenKey, state.JudgePin)
	}
}
