// Package setupfile is the only code that touches setup.json and its backups in the data folder. Each save replaces
// the whole document at once, so a crash leaves either the old setup or the new one. It knows nothing about what the
// setup means.
package setupfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	fileName    = "setup.json"
	backupDir   = "setup_backups"
	backupsKept = 20
)

type File struct {
	mu   sync.Mutex
	dir  string
	last int
}

// Open creates the folders if needed and returns the saved setup, or nil when none has been saved yet.
func Open(dir string) (*File, json.RawMessage, error) {
	if err := os.MkdirAll(filepath.Join(dir, backupDir), 0o755); err != nil {
		return nil, nil, err
	}
	names, err := backupNames(dir)
	if err != nil {
		return nil, nil, err
	}
	file := &File{dir: dir}
	if len(names) > 0 {
		file.last = sequenceOf(names[len(names)-1])
	}
	doc, err := os.ReadFile(filepath.Join(dir, fileName))
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return file, doc, nil
}

// Save writes the backup first, so a save that fails leaves setup.json as it was; a backup of a save that then failed
// is harmless.
func (f *File) Save(doc json.RawMessage) error {
	var body bytes.Buffer
	if err := json.Indent(&body, doc, "", "  "); err != nil {
		return fmt.Errorf("setup is not valid JSON: %w", err)
	}
	body.WriteByte('\n')
	f.mu.Lock()
	defer f.mu.Unlock()
	sequence := f.last + 1
	backup := fmt.Sprintf("setup_%06d_%s.json", sequence, time.Now().Format("2006-01-02_15-04-05"))
	if err := writeSynced(filepath.Join(f.dir, backupDir, backup), body.Bytes()); err != nil {
		return err
	}
	f.last = sequence
	if err := f.prune(); err != nil {
		return err
	}
	temporary := filepath.Join(f.dir, fileName+".tmp")
	if err := writeSynced(temporary, body.Bytes()); err != nil {
		return err
	}
	return os.Rename(temporary, filepath.Join(f.dir, fileName))
}

func (f *File) prune() error {
	names, err := backupNames(f.dir)
	if err != nil {
		return err
	}
	for len(names) > backupsKept {
		if err := os.Remove(filepath.Join(f.dir, backupDir, names[0])); err != nil {
			return err
		}
		names = names[1:]
	}
	return nil
}

// backupNames are in save order: the sequence leads the name, zero padded.
func backupNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(dir, backupDir))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if sequenceOf(entry.Name()) > 0 {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

func sequenceOf(name string) int {
	rest, ok := strings.CutPrefix(name, "setup_")
	if !ok || !strings.HasSuffix(name, ".json") {
		return 0
	}
	digits, _, _ := strings.Cut(rest, "_")
	sequence, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return sequence
}

func writeSynced(path string, body []byte) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := file.Write(body); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
