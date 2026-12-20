package setupfile_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/setupfile"
)

func compact(t *testing.T, doc []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, doc); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func open(t *testing.T, dir string) (*setupfile.File, json.RawMessage) {
	t.Helper()
	file, doc, err := setupfile.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return file, doc
}

func save(t *testing.T, file *setupfile.File, doc string) {
	t.Helper()
	if err := file.Save(json.RawMessage(doc)); err != nil {
		t.Fatal(err)
	}
}

func backups(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, "setup_backups"))
	if err != nil {
		t.Fatal(err)
	}
	var docs []string
	for _, entry := range entries {
		body, err := os.ReadFile(filepath.Join(dir, "setup_backups", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, compact(t, body))
	}
	return docs
}

func TestNoSetupYetGivesNoDocument(t *testing.T) {
	_, doc := open(t, filepath.Join(t.TempDir(), "data"))
	if doc != nil {
		t.Errorf("got %s, want none", doc)
	}
}

func TestReopenReadsBackTheLastSavedSetup(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	file, _ := open(t, dir)
	save(t, file, `{"n":1}`)
	save(t, file, `{"n":2}`)

	_, doc := open(t, dir)
	if compact(t, doc) != `{"n":2}` {
		t.Errorf("got %s, want the last save", doc)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(leftovers) != 0 {
		t.Errorf("temporary files left: %v", leftovers)
	}
}

func TestSaveRefusesInvalidJSONAndKeepsTheSetup(t *testing.T) {
	dir := t.TempDir()
	file, _ := open(t, dir)
	save(t, file, `{"n":1}`)
	if err := file.Save(json.RawMessage(`{"n":`)); err == nil {
		t.Fatal("invalid JSON was saved")
	}
	if _, doc := open(t, dir); compact(t, doc) != `{"n":1}` {
		t.Errorf("got %s, want the setup before the refused save", doc)
	}
}

func TestEachSaveIsKeptAsABackupUpToTheLast20(t *testing.T) {
	dir := t.TempDir()
	file, _ := open(t, dir)
	for n := 1; n <= 25; n++ {
		save(t, file, fmt.Sprintf(`{"n":%d}`, n))
	}
	kept := backups(t, dir)
	if len(kept) != 20 || kept[0] != `{"n":6}` || kept[19] != `{"n":25}` {
		t.Errorf("backups %v, want saves 6 to 25 in order", kept)
	}
}

func TestBackupsKeepTheirOrderAcrossARestart(t *testing.T) {
	dir := t.TempDir()
	file, _ := open(t, dir)
	for n := 1; n <= 20; n++ {
		save(t, file, fmt.Sprintf(`{"n":%d}`, n))
	}
	restarted, _ := open(t, dir)
	save(t, restarted, `{"n":21}`)
	kept := backups(t, dir)
	if len(kept) != 20 || kept[0] != `{"n":2}` || kept[19] != `{"n":21}` {
		t.Errorf("backups %v, want saves 2 to 21 in order", kept)
	}
}
