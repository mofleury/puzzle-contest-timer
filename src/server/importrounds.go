package server

import (
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The rounds' CSV round trip, in the same two steps as the teams': a preview that saves nothing, then a confirmation
// that plans the file again against the setup as it then is.

var roundsCSVHeader = []string{"round", "pieces", "time limit (minutes)"}

func (h handlers) exportRounds(w http.ResponseWriter, r *http.Request) {
	writeCSV(w, "rounds.csv", roundsCSVHeader, h.Contests.Current().Setup().ExportRoundRows())
}

func (h handlers) previewRoundsImport(w http.ResponseWriter, r *http.Request) {
	f, ok := h.takeForm(w, r, "/setup/import")
	if !ok {
		return
	}
	data, err := uploadedCSV(r)
	preview := &importPreview{CSV: string(data), Rounds: &roundsChanges{}}
	if err == nil {
		var plan contest.RoundsPlan
		plan, err = h.planRoundsImport(f.Store.Setup(), f.Store.State(), data)
		preview.fillRounds(plan)
	}
	if refusal, ok := err.(formError); ok {
		preview.Refused = append(preview.Refused, refusal)
	}
	h.renderSetupWith(w, r, f.Store, tabImport, nil, nil, http.StatusOK, preview)
}

func (h handlers) confirmRoundsImport(f organizerForm) (outcome, error) {
	data, state := []byte(f.FormValue("csv")), f.Store.State()
	id, err := h.saveSetup(f.Store, func(setup contest.Setup) (contest.Setup, setupNotice, error) {
		plan, err := h.planRoundsImport(setup, state, data)
		if err == nil && len(plan.Refused) > 0 {
			err = plan.Refused[0]
		}
		if err != nil {
			return setup, setupNotice{}, err
		}
		return plan.Next, notice("rounds_import", "added", len(plan.Added), "changed", len(plan.Changed),
			"removed", len(plan.Removed), "teams", plan.TeamsRemoved()), nil
	})
	return outcome{UndoID: id}, err
}

func (h handlers) planRoundsImport(setup contest.Setup, state contest.State, data []byte) (contest.RoundsPlan, error) {
	records, err := parseCSV(data, roundsCSVHeader)
	if err != nil {
		return contest.RoundsPlan{}, err
	}
	var rows []contest.RoundRow
	for _, record := range records {
		f := record.Fields
		rows = append(rows, contest.RoundRow{Line: record.Line, Name: f[0], Pieces: f[1], TimeLimitMinutes: f[2]})
	}
	return contest.PlanRoundsImport(setup, state, rows), nil
}

// roundsChanges is what a rounds file changes, in the import preview.
type roundsChanges struct {
	Added        []contest.RoundView
	Changed      []contest.RoundChange
	Removed      []contest.RoundView
	Reordered    bool
	TeamsRemoved int
}

func (p *importPreview) fillRounds(plan contest.RoundsPlan) {
	p.Refused = append(p.Refused, plan.Refused...)
	if len(plan.Refused) > 0 {
		return
	}
	p.Rounds = &roundsChanges{Added: plan.Added, Changed: plan.Changed, Removed: plan.Removed, Reordered: plan.Reordered,
		TeamsRemoved: plan.TeamsRemoved()}
	p.Unchanged = plan.Unchanged()
}
