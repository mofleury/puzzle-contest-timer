// Package contests is the storage of the contests layout, the only code touching data/contests/ and data/contests.json:
// one folder per contest, and the name of the open one. Exactly one contest is open at any time.
package contests

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/eventlog"
	"github.com/mofleury/puzzle-contest-timer/setupfile"
)

const (
	contestsDir   = "contests"
	openFile      = "contests.json"
	maxSlugBytes  = 30
	suffixLetters = 4
	defaultSlug   = "contest"
	// DefaultName is the first contest's, made before any page tells the organizer's language.
	DefaultName = "Puzzle contest"
)

var folderAccents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i",
	"ô", "o", "ö", "o",
	"ù", "u", "û", "u", "ü", "u",
	"ç", "c",
)

type Contests struct {
	mu      sync.RWMutex
	dataDir string
	now     func() time.Time
	open    string
	stores  map[string]*opened
}

type opened struct {
	store *contest.Store
	log   *eventlog.Log
}

type Entry struct {
	Folder string
	Store  *contest.Store
}

type openDoc struct {
	Open string `json:"open"`
}

// Open opens the contest contests.json names, or makes and opens a first one when there is none, so a named contest
// is always open.
func Open(dataDir string, now func() time.Time) (*Contests, error) {
	if err := os.MkdirAll(filepath.Join(dataDir, contestsDir), 0o755); err != nil {
		return nil, err
	}
	c := &Contests{dataDir: dataDir, now: now, stores: map[string]*opened{}}
	folder, err := c.readOpen()
	if err != nil {
		return nil, err
	}
	if folder == "" {
		if folder, err = c.Create(DefaultName); err != nil {
			return nil, err
		}
	}
	if err := c.Switch(folder); err != nil {
		c.Close()
		return nil, err
	}
	if err := c.Current().Found(DefaultName); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Contests) Current() *contest.Store {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.stores[c.open].store
}

func (c *Contests) CurrentFolder() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.open
}

func (c *Contests) List() ([]Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	dirs, err := os.ReadDir(filepath.Join(c.dataDir, contestsDir))
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		o, err := c.opened(dir.Name())
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{Folder: dir.Name(), Store: o.store})
	}
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Folder, b.Folder) })
	return entries, nil
}

// Create makes the folder of a new contest, named, with its big screen key and judges' PIN, and leaves the open
// contest as it is.
func (c *Contests) Create(name string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.TrimSpace(name) == "" {
		return "", errors.New("a contest needs a name")
	}
	folder, err := c.newFolder(Slug(name))
	if err != nil {
		return "", err
	}
	o, err := c.opened(folder)
	if err != nil {
		return "", err
	}
	if err := o.store.Found(name); err != nil {
		return "", err
	}
	return folder, nil
}

func (c *Contests) Switch(folder string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.checkFolder(folder); err != nil {
		return err
	}
	if _, err := c.opened(folder); err != nil {
		return err
	}
	if err := c.writeOpen(folder); err != nil {
		return err
	}
	c.open = folder
	return nil
}

func (c *Contests) Delete(folder string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.checkFolder(folder); err != nil {
		return err
	}
	if folder == c.open {
		return errors.New("the open contest cannot be deleted")
	}
	if o, ok := c.stores[folder]; ok {
		if err := o.log.Close(); err != nil {
			return err
		}
		delete(c.stores, folder)
	}
	return os.RemoveAll(filepath.Join(c.dataDir, contestsDir, folder))
}

func (c *Contests) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var errs []error
	for folder, o := range c.stores {
		errs = append(errs, o.log.Close())
		delete(c.stores, folder)
	}
	return errors.Join(errs...)
}

// opened gives the store of the folder, opening it the first time. A store stays open after a switch away from it: a
// request in flight during the switch still writes to its own contest's log. The caller holds the lock.
func (c *Contests) opened(folder string) (*opened, error) {
	if o, ok := c.stores[folder]; ok {
		return o, nil
	}
	dir := filepath.Join(c.dataDir, contestsDir, folder)
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		return nil, err
	}
	setup, setupDoc, err := setupfile.Open(dir)
	if err != nil {
		log.Close()
		return nil, err
	}
	store, err := contest.Open(log, lines, setup, setupDoc, c.now)
	if err != nil {
		log.Close()
		return nil, fmt.Errorf("contest %s: %w", folder, err)
	}
	o := &opened{store: store, log: log}
	c.stores[folder] = o
	return o, nil
}

func (c *Contests) checkFolder(folder string) error {
	if folder == "" || folder == "." || folder == ".." || strings.ContainsAny(folder, `/\`) {
		return fmt.Errorf("%q is not a contest folder", folder)
	}
	info, err := os.Stat(filepath.Join(c.dataDir, contestsDir, folder))
	if err != nil || !info.IsDir() {
		return fmt.Errorf("no contest folder %q", folder)
	}
	return nil
}

func (c *Contests) newFolder(prefix string) (string, error) {
	for {
		raw := make([]byte, 4)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		suffix := strings.ToLower(base32.StdEncoding.EncodeToString(raw))[:suffixLetters]
		folder := prefix + "-" + suffix
		_, err := os.Stat(filepath.Join(c.dataDir, contestsDir, folder))
		if errors.Is(err, fs.ErrNotExist) {
			return folder, nil
		}
		if err != nil {
			return "", err
		}
	}
}

func (c *Contests) readOpen() (string, error) {
	data, err := os.ReadFile(filepath.Join(c.dataDir, openFile))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var doc openDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return "", fmt.Errorf("%s: %w", openFile, err)
	}
	if c.checkFolder(doc.Open) != nil {
		return "", nil
	}
	return doc.Open, nil
}

// writeOpen writes a temporary file and renames it over contests.json, so a crash mid-write leaves the old one whole.
func (c *Contests) writeOpen(folder string) error {
	data, err := json.MarshalIndent(openDoc{Open: folder}, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(c.dataDir, openFile+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(append(data, '\n'))
	if err == nil {
		err = temp.Sync()
	}
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(c.dataDir, openFile))
}

// Slug is a contest name as a part of a file or folder name: lower case letters without accents, digits and dashes.
func Slug(name string) string {
	var out strings.Builder
	for _, r := range folderAccents.Replace(strings.ToLower(name)) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			out.WriteRune(r)
		} else {
			out.WriteByte('-')
		}
	}
	text := out.String()
	for strings.Contains(text, "--") {
		text = strings.ReplaceAll(text, "--", "-")
	}
	text = strings.Trim(text, "-")
	if len(text) > maxSlugBytes {
		text = strings.TrimRight(text[:maxSlugBytes], "-")
	}
	if text == "" {
		return defaultSlug
	}
	return text
}
