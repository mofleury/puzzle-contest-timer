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

// The setup's CSV round trip: the export, and the import in two steps, a preview that saves nothing and a
// confirmation that plans the file again against the setup as it then is. The preview carries the file along.

const maxImportBytes = 5 << 20

var csvHeader = []string{"number", "round", "team name", "participant"}

func (h handlers) exportTeams(w http.ResponseWriter, r *http.Request) {
	writeCSV(w, "teams.csv", csvHeader, h.Contests.Current().Setup().ExportRows())
}

// writeCSV answers a file a French Excel opens as is: a UTF-8 byte order mark, semicolons, CRLF.
func writeCSV(w http.ResponseWriter, filename string, header []string, rows [][]string) {
	var body bytes.Buffer
	body.WriteString("\xef\xbb\xbf")
	writer := csv.NewWriter(&body)
	writer.Comma = ';'
	writer.UseCRLF = true
	writer.Write(header)
	writer.WriteAll(rows)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Write(body.Bytes())
}

func (h handlers) previewImport(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	data, err := uploadedCSV(r)
	preview := &importPreview{CSV: string(data)}
	if err == nil {
		var plan contest.ImportPlan
		plan, err = h.planImport(store.Setup(), store.State(), data)
		preview.fill(plan)
	}
	if refusal, ok := err.(formError); ok {
		preview.Refused = append(preview.Refused, refusal)
	}
	h.renderSetupWith(w, r, store, tabImport, nil, nil, http.StatusOK, preview)
}

func (h handlers) confirmImport(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	data := []byte(r.FormValue("csv"))
	state := store.State()
	id, err := h.saveSetup(store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		plan, err := h.planImport(setup, state, data)
		if err == nil && len(plan.Refused) > 0 {
			err = plan.Refused[0]
		}
		if err != nil {
			return setup, setupNotice{}, err
		}
		return plan.Next, notice("import", "added", len(plan.Added), "changed", len(plan.Changed), "removed", len(plan.Removed)), nil
	})
	h.answerSetup(w, r, &url.URL{Path: "/setup/import"}, id, err)
}

func (h handlers) planImport(setup contest.Setup, state contest.State, data []byte) (contest.ImportPlan, error) {
	if setup.Contest.Name == "" {
		return contest.ImportPlan{}, refuse("no_contest")
	}
	records, err := parseCSV(data, csvHeader)
	if err != nil {
		return contest.ImportPlan{}, err
	}
	var rows []contest.ImportRow
	for _, record := range records {
		f := record.Fields
		rows = append(rows, contest.ImportRow{Line: record.Line, Number: f[0], Round: f[1], TeamName: f[2], Participant: f[3]})
	}
	return contest.PlanImport(setup, state, rows), nil
}

func uploadedCSV(r *http.Request) ([]byte, error) {
	if err := r.ParseMultipartForm(maxImportBytes); err != nil {
		return nil, refuse("csv_unreadable")
	}
	file, _, err := r.FormFile("csv")
	if err != nil {
		return nil, refuse("csv_unreadable")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImportBytes))
	if err != nil {
		return nil, refuse("csv_unreadable")
	}
	return data, nil
}

// csvRecord is a line of the file that is not blank, its fields in the order of the titles asked for, trimmed.
type csvRecord struct {
	Line   int
	Fields []string
}

// parseCSV reads the file's syntax only: the delimiter is the more frequent of comma and semicolon in the header, the
// columns are found by their titles, in any order.
func parseCSV(data []byte, titles []string) ([]csvRecord, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	header, _, _ := bytes.Cut(data, []byte("\n"))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = ','
	if bytes.Count(header, []byte(";")) > bytes.Count(header, []byte(",")) {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	headerRefusal := refuse("csv_header", "titles", strings.Join(titles, ", "))
	record, err := reader.Read()
	if err != nil {
		return nil, headerRefusal
	}
	columns := make([]int, len(titles))
	for i, title := range titles {
		columns[i] = -1
		for j, name := range record {
			if strings.EqualFold(strings.TrimSpace(name), title) {
				columns[i] = j
			}
		}
		if columns[i] < 0 {
			return nil, headerRefusal
		}
	}
	var records []csvRecord
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			var parseErr *csv.ParseError
			if errors.As(err, &parseErr) {
				return nil, refuse("csv_format", "line", strconv.Itoa(parseErr.StartLine))
			}
			return nil, refuse("csv_unreadable")
		}
		line, _ := reader.FieldPos(0)
		fields := make([]string, len(columns))
		blank := true
		for i, column := range columns {
			if column < len(record) {
				fields[i] = strings.TrimSpace(record[column])
			}
			blank = blank && fields[i] == ""
		}
		if !blank {
			records = append(records, csvRecord{Line: line, Fields: fields})
		}
	}
}

// importPreview is the Import and export tab after a file was chosen: Rounds is set for a rounds file, the teams'
// lists are used otherwise.
type importPreview struct {
	CSV             string
	Rounds          *roundsChanges
	Refused         []formError
	Added           []importTeam
	Changed         []importChange
	Removed         []importTeam
	NewParticipants []string
	Unchanged       bool
	Problems        []importProblem
}

type importTeam struct {
	Number  int
	Round   string
	Name    string
	Members string
}

type importChange struct{ Before, After importTeam }

type importProblem struct{ Line, Text string }

func (p *importPreview) fill(plan contest.ImportPlan) {
	p.Refused = append(p.Refused, plan.Refused...)
	if len(plan.Refused) > 0 {
		return
	}
	for _, team := range plan.Added {
		p.Added = append(p.Added, importTeamOf(team))
	}
	for _, change := range plan.Changed {
		p.Changed = append(p.Changed, importChange{importTeamOf(change.Before), importTeamOf(change.After)})
	}
	for _, team := range plan.Removed {
		p.Removed = append(p.Removed, importTeamOf(team))
	}
	p.NewParticipants = plan.NewParticipants
	p.Unchanged = plan.Unchanged()
}

func importTeamOf(team contest.TeamView) importTeam {
	return importTeam{Number: team.Number, Round: team.Round, Name: team.Name, Members: strings.Join(team.Members, ", ")}
}

func (h handlers) importProblems(lang string, refused []formError) []importProblem {
	var problems []importProblem
	for _, refusal := range refused {
		problems = append(problems, importProblem{Line: refusal.Args["line"], Text: h.refusalText(lang, refusal)})
	}
	return problems
}
