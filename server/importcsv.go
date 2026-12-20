package server

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

const maxImportBytes = 5 << 20

func (h handlers) importTeams(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	h.redirectAfter(w, r, h.doImportTeams(r))
}

func (h handlers) doImportTeams(r *http.Request) error {
	if err := r.ParseMultipartForm(maxImportBytes); err != nil {
		return refuse("csv_unreadable")
	}
	file, _, err := r.FormFile("csv")
	if err != nil {
		return refuse("csv_unreadable")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImportBytes))
	if err != nil {
		return refuse("csv_unreadable")
	}
	state := h.Store.State()
	if state.Contest.Name == "" {
		return refuse("no_contest")
	}
	teams, err := parseTeams(data, state)
	if err != nil {
		return err
	}
	payloads := make([]contest.Payload, len(teams))
	for i, team := range teams {
		payloads[i] = team
	}
	_, err = h.Store.RecordAll(payloads...)
	return err
}

type importRow struct {
	line    int
	number  int
	names   string
	roundID string
}

// parseTeams validates the whole file before anything is recorded; empty numbers are assigned after validation, in
// file order, from the smallest numbers used by neither the contest nor the file.
func parseTeams(data []byte, state contest.State) ([]contest.TeamAdded, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	header, _, _ := bytes.Cut(data, []byte("\n"))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = ','
	if bytes.Count(header, []byte(";")) > bytes.Count(header, []byte(",")) {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	columns, err := readHeader(reader)
	if err != nil {
		return nil, err
	}
	used := usedNumbers(state.Teams)
	var rows []importRow
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var parseErr *csv.ParseError
			if errors.As(err, &parseErr) {
				return nil, refuse("csv_format", "line", strconv.Itoa(parseErr.StartLine))
			}
			return nil, refuse("csv_unreadable")
		}
		line, _ := reader.FieldPos(0)
		field := func(column int) string {
			if column < len(record) {
				return strings.TrimSpace(record[column])
			}
			return ""
		}
		lineText := strconv.Itoa(line)
		if field(columns.number) == "" && field(columns.names) == "" && field(columns.round) == "" {
			continue
		}
		row := importRow{line: line, names: field(columns.names)}
		if row.names == "" {
			return nil, refuse("csv_missing_names", "line", lineText)
		}
		round := findRoundByName(state, field(columns.round))
		if round == nil {
			return nil, refuse("csv_unknown_round", "line", lineText, "round", field(columns.round))
		}
		row.roundID = round.ID
		if text := field(columns.number); text != "" {
			number, err := strconv.Atoi(text)
			if err != nil || number <= 0 {
				return nil, refuse("csv_bad_number", "line", lineText)
			}
			if used[number] {
				return nil, refuse("csv_duplicate_number", "line", lineText, "number", text)
			}
			used[number] = true
			row.number = number
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, refuse("csv_empty")
	}
	teams := make([]contest.TeamAdded, len(rows))
	for i, row := range rows {
		if row.number == 0 {
			row.number = smallestUnused(used)
			used[row.number] = true
		}
		teams[i] = contest.TeamAdded{Number: row.number, Names: row.names, RoundID: row.roundID}
	}
	return teams, nil
}

type headerColumns struct{ number, names, round int }

func readHeader(reader *csv.Reader) (headerColumns, error) {
	record, err := reader.Read()
	if err != nil {
		return headerColumns{}, refuse("csv_header")
	}
	columns := headerColumns{-1, -1, -1}
	for i, name := range record {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "number":
			columns.number = i
		case "names":
			columns.names = i
		case "round":
			columns.round = i
		}
	}
	if columns.number < 0 || columns.names < 0 || columns.round < 0 {
		return headerColumns{}, refuse("csv_header")
	}
	return columns, nil
}
