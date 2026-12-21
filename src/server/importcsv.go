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
	store := h.Contests.Current()
	var body bytes.Buffer
	body.WriteString("\xef\xbb\xbf")
	writer := csv.NewWriter(&body)
	writer.Comma = ';'
	writer.UseCRLF = true
	writer.Write(csvHeader)
	writer.WriteAll(store.Setup().ExportRows())
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="teams.csv"`)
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
	rows, err := parseImportRows(data)
	if err != nil {
		return contest.ImportPlan{}, err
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

// parseImportRows reads the file's syntax only: the delimiter is the more frequent of comma and semicolon in the
// header, the columns are found by their titles.
func parseImportRows(data []byte) ([]contest.ImportRow, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	header, _, _ := bytes.Cut(data, []byte("\n"))
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = ','
	if bytes.Count(header, []byte(";")) > bytes.Count(header, []byte(",")) {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	record, err := reader.Read()
	if err != nil {
		return nil, refuse("csv_header")
	}
	columns := make([]int, len(csvHeader))
	for i, title := range csvHeader {
		columns[i] = -1
		for j, name := range record {
			if strings.EqualFold(strings.TrimSpace(name), title) {
				columns[i] = j
			}
		}
		if columns[i] < 0 {
			return nil, refuse("csv_header")
		}
	}
	var rows []contest.ImportRow
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			var parseErr *csv.ParseError
			if errors.As(err, &parseErr) {
				return nil, refuse("csv_format", "line", strconv.Itoa(parseErr.StartLine))
			}
			return nil, refuse("csv_unreadable")
		}
		line, _ := reader.FieldPos(0)
		field := func(i int) string {
			if columns[i] < len(record) {
				return strings.TrimSpace(record[columns[i]])
			}
			return ""
		}
		row := contest.ImportRow{Line: line, Number: field(0), Round: field(1), TeamName: field(2), Participant: field(3)}
		if row.Number+row.Round+row.TeamName+row.Participant != "" {
			rows = append(rows, row)
		}
	}
}

// importPreview is the Import and export tab after a file was chosen.
type importPreview struct {
	CSV             string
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
