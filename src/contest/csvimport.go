package contest

import (
	"slices"
	"strconv"
	"strings"
)

// The CSV import is a plan: the whole list of teams in the file, checked line by line, and the next Setup it makes.
// The plan only reads; saving goes through Store.ChangeSetup, which stays the judge of every rule.

// ImportRow is a line of the file, its fields as typed (trimmed).
type ImportRow struct {
	Line                                 int
	Number, Round, TeamName, Participant string
}

// TeamView is a team as the preview shows it.
type TeamView struct {
	Number  int
	Round   string
	Name    string
	Members []string
}

type TeamChange struct{ Before, After TeamView }

// ImportPlan is what an import does. With Refused not empty, Next and the lists are not to be used.
type ImportPlan struct {
	Next            Setup
	Added           []TeamView
	Changed         []TeamChange
	Removed         []TeamView
	NewParticipants []string
	Refused         []Refusal
}

// Unchanged tells that the file matches the setup.
func (p ImportPlan) Unchanged() bool {
	return len(p.Added)+len(p.Changed)+len(p.Removed)+len(p.NewParticipants) == 0
}

type importGroup struct {
	line       int
	number     int
	roundID    string
	teamName   string
	members    []string
	memberLine []int
}

type importSeen struct {
	line  int
	group *importGroup
}

func canonicalName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

// PlanImport checks the rows against the setup and the rounds that have started (state), and builds the setup the
// file asks for. Teams are identified by number, participants by name.
func PlanImport(setup Setup, state State, rows []ImportRow) ImportPlan {
	var plan ImportPlan
	started := map[string]bool{}
	for _, round := range state.Rounds {
		started[round.ID] = round.Started()
	}
	if len(rows) == 0 {
		plan.Refused = append(plan.Refused, refuse("csv_empty"))
		return plan
	}

	var groups []*importGroup
	byKey := map[string]*importGroup{}
	for _, row := range rows {
		line := strconv.Itoa(row.Line)
		round, found := setup.roundByName(row.Round)
		number := 0
		bad := false
		switch {
		case !found:
			plan.Refused = append(plan.Refused, refuse("csv_unknown_round", "line", line, "round", row.Round))
			bad = true
		case row.Participant == "":
			plan.Refused = append(plan.Refused, refuse("csv_missing_participant", "line", line))
			bad = true
		}
		if row.Number != "" {
			n, err := strconv.Atoi(row.Number)
			if err != nil || n <= 0 {
				plan.Refused = append(plan.Refused, refuse("csv_bad_number", "line", line))
				bad = true
			}
			number = n
		}
		if bad {
			continue
		}
		key := ""
		switch {
		case number > 0:
			key = "n" + strconv.Itoa(number)
		case row.TeamName != "":
			key = "t" + round.ID + "\x00" + canonicalName(row.TeamName)
		}
		group := byKey[key]
		switch {
		case key == "" || group == nil:
			group = &importGroup{line: row.Line, number: number, roundID: round.ID, teamName: row.TeamName}
			groups = append(groups, group)
			if key != "" {
				byKey[key] = group
			}
		case group.roundID != round.ID || group.teamName != row.TeamName:
			plan.Refused = append(plan.Refused, refuse("csv_conflict", "line", line, "number", row.Number, "other", strconv.Itoa(group.line)))
			continue
		}
		if slices.ContainsFunc(group.members, func(m string) bool { return SameName(m, row.Participant) }) {
			label := row.Number
			if label == "" {
				label = row.TeamName
			}
			plan.Refused = append(plan.Refused, refuse("csv_participant_twice", "line", line, "name", row.Participant, "number", label))
			continue
		}
		group.members = append(group.members, row.Participant)
		group.memberLine = append(group.memberLine, row.Line)
	}

	inRound := map[string]importSeen{}
	for _, group := range groups {
		for i, name := range group.members {
			key := group.roundID + "\x00" + canonicalName(name)
			if first, taken := inRound[key]; taken && first.group != group {
				round, _ := setup.round(group.roundID)
				plan.Refused = append(plan.Refused, refuse("csv_participant_elsewhere",
					"line", strconv.Itoa(group.memberLine[i]), "name", name, "round", round.Name, "other", strconv.Itoa(first.line)))
				continue
			}
			inRound[key] = importSeen{group.memberLine[i], group}
		}
	}

	inFile := map[int]*importGroup{}
	for _, group := range groups {
		if group.number > 0 {
			inFile[group.number] = group
		}
	}
	for _, group := range groups {
		old, exists := setup.teamByNumber(group.number)
		if exists && started[old.RoundID] && old.RoundID != group.roundID {
			plan.Refused = append(plan.Refused, refuse("csv_team_locked", "line", strconv.Itoa(group.line), "number", strconv.Itoa(group.number)))
		}
	}
	if len(plan.Refused) == 0 {
		for _, old := range setup.Teams {
			if _, kept := inFile[old.Number]; !kept && started[old.RoundID] {
				plan.Refused = append(plan.Refused, refuse("csv_team_removed", "number", strconv.Itoa(old.Number)))
			}
		}
	}
	if len(plan.Refused) > 0 {
		return plan
	}

	used := map[int]bool{}
	for _, team := range setup.Teams {
		used[team.Number] = true
	}
	for number := range inFile {
		used[number] = true
	}
	for _, group := range groups {
		if group.number == 0 {
			group.number = AutoNumber(setup.RoundPosition(group.roundID), func(n int) bool { return used[n] })
			used[group.number] = true
		}
	}

	next := setup.clone()
	next.Teams = nil
	teamOf := map[*importGroup]TeamSetup{}
	for _, group := range groups {
		team := TeamSetup{Number: group.number, RoundID: group.roundID, Name: group.teamName}
		for _, name := range group.members {
			participant, found := next.participantByName(name)
			if !found {
				participant = Participant{ID: next.NewParticipantID(), Name: name}
				next.Participants = append(next.Participants, participant)
				plan.NewParticipants = append(plan.NewParticipants, name)
			}
			team.MemberIDs = append(team.MemberIDs, participant.ID)
		}
		teamOf[group] = team
	}
	for _, old := range setup.Teams {
		group, kept := inFile[old.Number]
		if !kept {
			plan.Removed = append(plan.Removed, setup.teamView(old))
			continue
		}
		team := teamOf[group]
		if team.RoundID == old.RoundID && team.Name == old.Name && sameSet(team.MemberIDs, old.MemberIDs) {
			next.Teams = append(next.Teams, old)
			continue
		}
		next.Teams = append(next.Teams, team)
		plan.Changed = append(plan.Changed, TeamChange{Before: setup.teamView(old), After: next.teamView(team)})
	}
	for _, group := range groups {
		if _, existing := setup.teamByNumber(group.number); !existing {
			team := teamOf[group]
			next.Teams = append(next.Teams, team)
			plan.Added = append(plan.Added, next.teamView(team))
		}
	}
	plan.Next = next
	return plan
}

func sameSet(a, b []string) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(id string) bool { return !slices.Contains(b, id) })
}

func (s Setup) roundByName(name string) (RoundSetup, bool) {
	i := slices.IndexFunc(s.Rounds, func(r RoundSetup) bool { return strings.EqualFold(r.Name, name) })
	if i < 0 {
		return RoundSetup{}, false
	}
	return s.Rounds[i], true
}

func (s Setup) teamByNumber(number int) (TeamSetup, bool) {
	i := slices.IndexFunc(s.Teams, func(t TeamSetup) bool { return t.Number == number })
	if i < 0 {
		return TeamSetup{}, false
	}
	return s.Teams[i], true
}

func (s Setup) teamView(team TeamSetup) TeamView {
	view := TeamView{Number: team.Number, Name: team.Name}
	if round, found := s.round(team.RoundID); found {
		view.Round = round.Name
	}
	for _, id := range team.MemberIDs {
		if i := slices.IndexFunc(s.Participants, func(p Participant) bool { return p.ID == id }); i >= 0 {
			view.Members = append(view.Members, s.Participants[i].Name)
		}
	}
	return view
}

// ExportRows is the setup as CSV rows (number, round, team name, participant), one per participant, teams by number.
func (s Setup) ExportRows() [][]string {
	teams := slices.Clone(s.Teams)
	slices.SortFunc(teams, func(a, b TeamSetup) int { return a.Number - b.Number })
	var rows [][]string
	for _, team := range teams {
		view := s.teamView(team)
		for _, member := range view.Members {
			rows = append(rows, []string{strconv.Itoa(team.Number), view.Round, team.Name, member})
		}
	}
	return rows
}
