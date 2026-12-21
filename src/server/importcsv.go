package server

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

const maxImportBytes = 5 << 20

func (h handlers) importTeams(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	id, err := h.doImportTeams(r)
	h.answerSetup(w, r, &url.URL{Path: "/setup/import"}, id, err)
}

func (h handlers) doImportTeams(r *http.Request) (int, error) {
	if err := r.ParseMultipartForm(maxImportBytes); err != nil {
		return 0, refuse("csv_unreadable")
	}
	file, _, err := r.FormFile("csv")
	if err != nil {
		return 0, refuse("csv_unreadable")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImportBytes))
	if err != nil {
		return 0, refuse("csv_unreadable")
	}
	return h.saveSetup(func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		if setup.Contest.Name == "" {
			return setup, setupNotice{}, refuse("no_contest")
		}
		teams, err := parseTeams(data, setup)
		if err != nil {
			return setup, setupNotice{}, err
		}
		for _, team := range teams {
			setup = setup.WithTeam(team.number, team.roundID, team.members...)
		}
		return setup, notice("import", "count", len(teams)), nil
	})
}

type importRow struct {
	line    int
	number  int
	members []string
	roundID string
}

// parseTeams validates the whole file before anything is saved; empty numbers are assigned after validation, in
// file order, as automatic numbers of their round among those used by neither the contest nor the file. The names column lists the team's
// participants, separated by commas.
func parseTeams(data []byte, setup contest.Setup) ([]importRow, error) {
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
	used := usedNumbers(setup.Teams)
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
		row := importRow{line: line, members: participantNames(field(columns.names))}
		if len(row.members) == 0 {
			return nil, refuse("csv_missing_names", "line", lineText)
		}
		round, found := roundByName(setup, field(columns.round))
		if !found {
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
	for i := range rows {
		if rows[i].number == 0 {
			rows[i].number = contest.AutoNumber(setup.RoundPosition(rows[i].roundID), func(n int) bool { return used[n] })
			used[rows[i].number] = true
		}
	}
	return rows, nil
}

func usedNumbers(teams []contest.TeamSetup) map[int]bool {
	used := map[int]bool{}
	for _, team := range teams {
		used[team.Number] = true
	}
	return used
}

func participantNames(text string) []string {
	var names []string
	for name := range strings.SplitSeq(text, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func roundByName(setup contest.Setup, name string) (contest.RoundSetup, bool) {
	for _, round := range setup.Rounds {
		if strings.EqualFold(round.Name, name) {
			return round, true
		}
	}
	return contest.RoundSetup{}, false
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
