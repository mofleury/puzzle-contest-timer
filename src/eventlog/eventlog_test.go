package eventlog_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/eventlog"
)

func open(t *testing.T, dir string) (*eventlog.Log, []json.RawMessage) {
	t.Helper()
	log, lines, err := eventlog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { log.Close() })
	return log, lines
}

func appendAll(t *testing.T, log *eventlog.Log, events ...string) {
	t.Helper()
	for _, event := range events {
		if err := log.Append(json.RawMessage(event)); err != nil {
			t.Fatal(err)
		}
	}
}

func assertLines(t *testing.T, got []json.RawMessage, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d lines %q, want %q", len(got), got, want)
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Errorf("line %d: got %s, want %s", i, got[i], want[i])
		}
	}
}

func TestReopenReadsBackEveryEventInOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	log, lines := open(t, dir)
	assertLines(t, lines)
	appendAll(t, log, `{"n":1}`, "{\n \"n\": 2\n}")
	log.Close()

	_, lines = open(t, dir)
	assertLines(t, lines, `{"n":1}`, `{"n":2}`)
}

func TestAppendRefusesInvalidJSON(t *testing.T) {
	log, _ := open(t, t.TempDir())
	if err := log.Append(json.RawMessage(`{"n":`)); err == nil {
		t.Fatal("invalid JSON was appended")
	}
}

func TestLineCutShortByACrashIsDropped(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "events.jsonl"), []byte("{\"n\":1}\n{\"n\":"), 0o644); err != nil {
		t.Fatal(err)
	}
	log, lines := open(t, dir)
	assertLines(t, lines, `{"n":1}`)
	appendAll(t, log, `{"n":2}`)
	log.Close()

	_, lines = open(t, dir)
	assertLines(t, lines, `{"n":1}`, `{"n":2}`)
}

func TestAppendAllWritesEveryLineInOrder(t *testing.T) {
	dir := t.TempDir()
	log, _ := open(t, dir)
	if err := log.AppendAll([]json.RawMessage{json.RawMessage(`{"a": 1}`), json.RawMessage(`{"b":2}`)}); err != nil {
		t.Fatal(err)
	}
	_, lines := open(t, dir)
	assertLines(t, lines, `{"a":1}`, `{"b":2}`)
}

func TestAppendAllWritesNothingWhenOneEventIsNotJSON(t *testing.T) {
	dir := t.TempDir()
	log, _ := open(t, dir)
	if err := log.AppendAll([]json.RawMessage{json.RawMessage(`{"a":1}`), json.RawMessage(`{nope`)}); err == nil {
		t.Fatal("invalid event accepted")
	}
	_, lines := open(t, dir)
	assertLines(t, lines)
}
