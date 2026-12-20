// Package eventlog is the only code that touches the data folder: one JSON event per line in events.jsonl,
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
	var line bytes.Buffer
	if err := json.Compact(&line, event); err != nil {
		return fmt.Errorf("event is not valid JSON: %w", err)
	}
	line.WriteByte('\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := l.file.Write(line.Bytes()); err != nil {
		return err
	}
	return l.file.Sync()
}

func (l *Log) Close() error {
	return l.file.Close()
}
