// Package eventlog is the only code that touches events.jsonl in the data folder: one JSON event per line,
// each line written and synced before Append returns. It knows nothing about what the events mean.
package eventlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const fileName = "events.jsonl"

type Log struct {
	mu   sync.Mutex
	file *os.File
}

// Open creates the folder and the log if needed and returns every line already logged, in file order.
// A last line without its newline is a write the app never acknowledged, cut short by a crash: it is dropped.
func Open(dir string) (*Log, []json.RawMessage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}
	file, err := os.OpenFile(filepath.Join(dir, fileName), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, nil, err
	}
	lines, completeBytes, err := readLines(file)
	if err == nil {
		err = file.Truncate(completeBytes)
	}
	if err == nil {
		_, err = file.Seek(completeBytes, io.SeekStart)
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return &Log{file: file}, lines, nil
}

func readLines(file *os.File) ([]json.RawMessage, int64, error) {
	var lines []json.RawMessage
	var completeBytes int64
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadBytes('\n')
		if err == io.EOF {
			return lines, completeBytes, nil
		}
		if err != nil {
			return nil, 0, err
		}
		completeBytes += int64(len(line))
		lines = append(lines, json.RawMessage(bytes.TrimSuffix(line, []byte("\n"))))
	}
}

// Append writes one event as one line and syncs it to disk before returning.
func (l *Log) Append(event json.RawMessage) error {
	return l.AppendAll([]json.RawMessage{event})
}

// AppendAll writes the events as lines with one sync: all of them are in the log or, on error, none are.
func (l *Log) AppendAll(events []json.RawMessage) error {
	var lines bytes.Buffer
	for _, event := range events {
		if err := json.Compact(&lines, event); err != nil {
			return fmt.Errorf("event is not valid JSON: %w", err)
		}
		lines.WriteByte('\n')
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	start, err := l.file.Seek(0, io.SeekCurrent)
	if err != nil {
		return err
	}
	if _, err := l.file.Write(lines.Bytes()); err != nil {
		l.undo(start)
		return err
	}
	if err := l.file.Sync(); err != nil {
		l.undo(start)
		return err
	}
	return nil
}

// undo cuts the file back to where a failed write began, so a half-written batch is not left in the log.
func (l *Log) undo(start int64) {
	if l.file.Truncate(start) == nil {
		l.file.Seek(start, io.SeekStart)
	}
}

func (l *Log) Close() error {
	return l.file.Close()
}
