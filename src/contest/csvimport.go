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
	Line                         int
	Round, TeamName, Participant string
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
	Next                Setup
	Added               []TeamView
	Changed             []TeamChange
	Removed             []TeamView
	NewParticipants     []string
	RemovedParticipants []string
	Refused             []Refusal
}

// Unchanged tells that the file matches the setup.
func (p ImportPlan) Unchanged() bool {
	return len(p.Added)+len(p.Changed)+len(p.Removed)+len(p.NewParticipants)+len(p.RemovedParticipants) == 0
}

type importGroup struct {
	line       int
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
	return strings.ToLower(CleanName(name))
}

// teamKey is what finds a team again in the file: its round and team name, or for a team of one with no name, its
// round and participant. A team of several with no name has none.
func teamKey(roundID, teamName string, members []string) string {
	switch {
	case strings.TrimSpace(teamName) != "":
		return roundID + "\x00t" + canonicalName(teamName)
	case len(members) == 1:
		return roundID + "\x00p" + canonicalName(members[0])
	}
	return ""
}

// PlanImport checks the rows against the setup and the rounds that have started (state), and builds the setup the
// file asks for. Teams are found again by teamKey and keep their number; participants are found by name, and those
// the file leaves in no team are removed. Names saved earlier with extra spaces are cleaned, which shows as a change of
// their team.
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
	named := map[string]*importGroup{}
	for _, row := range rows {
		row.TeamName, row.Participant = CleanName(row.TeamName), CleanName(row.Participant)
		line := strconv.Itoa(row.Line)
		round, found := setup.roundByName(row.Round)
		switch {
		case !found:
			plan.Refused = append(plan.Refused, refuse("csv_unknown_round", "line", line, "round", row.Round))
			continue
		case row.Participant == "":
			plan.Refused = append(plan.Refused, refuse("csv_missing_participant", "line", line))
			continue
		}
		var group *importGroup
		if row.TeamName != "" {
			group = named[teamKey(round.ID, row.TeamName, nil)]
		}
		if group == nil {
			group = &importGroup{line: row.Line, roundID: round.ID, teamName: row.TeamName}
			groups = append(groups, group)
			if row.TeamName != "" {
				named[teamKey(round.ID, row.TeamName, nil)] = group
			}
		}
		if slices.ContainsFunc(group.members, func(m string) bool { return SameName(m, row.Participant) }) {
			plan.Refused = append(plan.Refused, refuse("csv_participant_twice", "line", line, "name", row.Participant, "team", group.teamName))
			continue
		}
		group.members = append(group.members, row.Participant)
		group.memberLine = append(group.memberLine, row.Line)
	}

	inRound := map[string]importSeen{}
	inFile := map[string]*importGroup{}
	for _, group := range groups {
		inFile[teamKey(group.roundID, group.teamName, group.members)] = group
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

	groupOf := map[int]*importGroup{}
	numberOf := map[*importGroup]int{}
	for _, old := range setup.Teams {
		view := setup.teamView(old)
		group, kept := inFile[teamKey(old.RoundID, old.Name, view.Members)]
		if _, claimed := numberOf[group]; kept && claimed {
			kept = false
		}
		switch {
		case kept:
			groupOf[old.Number] = group
			numberOf[group] = old.Number
		case started[old.RoundID]:
			plan.Refused = append(plan.Refused, refuse("csv_team_removed", "number", strconv.Itoa(old.Number), "team", shownName(view), "round", view.Round))
		}
	}
	if len(plan.Refused) > 0 {
		return plan
	}

	used := map[int]bool{}
	for _, team := range setup.Teams {
		used[team.Number] = true
	}
	for _, group := range groups {
		if _, kept := numberOf[group]; !kept {
			numberOf[group] = AutoNumber(setup.RoundPosition(group.roundID), func(n int) bool { return used[n] })
			used[numberOf[group]] = true
		}
	}

	next := setup.clone()
	next.Teams = nil
	teamOf := map[*importGroup]TeamSetup{}
	for _, group := range groups {
		team := TeamSetup{Number: numberOf[group], RoundID: group.roundID, Name: group.teamName}
		for _, name := range group.members {
			i := slices.IndexFunc(next.Participants, func(p Participant) bool { return SameName(p.Name, name) })
			if i < 0 {
				i = len(next.Participants)
				next.Participants = append(next.Participants, Participant{ID: next.NewParticipantID(), Name: name})
				plan.NewParticipants = append(plan.NewParticipants, name)
			}
			participant := &next.Participants[i]
			participant.Name = CleanName(participant.Name)
			team.MemberIDs = append(team.MemberIDs, participant.ID)
		}
		teamOf[group] = team
	}
	for _, old := range setup.Teams {
		group, kept := groupOf[old.Number]
		if !kept {
			plan.Removed = append(plan.Removed, setup.teamView(old))
			continue
		}
		team := teamOf[group]
		if team.Name == CleanName(old.Name) && sameSet(team.MemberIDs, old.MemberIDs) {
			team.MemberIDs = old.MemberIDs
		}
		next.Teams = append(next.Teams, team)
		before, after := setup.teamView(old), next.teamView(team)
		if before.Name != after.Name || !slices.Equal(before.Members, after.Members) {
			plan.Changed = append(plan.Changed, TeamChange{Before: before, After: after})
		}
	}
	for _, group := range groups {
		if _, existing := groupOf[numberOf[group]]; !existing {
			team := teamOf[group]
			next.Teams = append(next.Teams, team)
			plan.Added = append(plan.Added, next.teamView(team))
		}
	}
	next.Participants = slices.DeleteFunc(next.Participants, func(p Participant) bool {
		inTeam := slices.ContainsFunc(next.Teams, func(t TeamSetup) bool { return slices.Contains(t.MemberIDs, p.ID) })
		if !inTeam && slices.ContainsFunc(setup.Participants, func(old Participant) bool { return old.ID == p.ID }) {
			plan.RemovedParticipants = append(plan.RemovedParticipants, p.Name)
		}
		return !inTeam
	})
	plan.Next = next
	return plan
}

// shownName is the team name, else its members' names, as the state shows a team.
func shownName(team TeamView) string {
	if team.Name != "" {
		return team.Name
	}
	return strings.Join(team.Members, ", ")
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

// ExportRows is the setup as CSV rows (round, team name, participant), one per participant, teams by number.
func (s Setup) ExportRows() [][]string {
	teams := slices.Clone(s.Teams)
	slices.SortFunc(teams, func(a, b TeamSetup) int { return a.Number - b.Number })
	var rows [][]string
	for _, team := range teams {
		view := s.teamView(team)
		for _, member := range view.Members {
			rows = append(rows, []string{view.Round, team.Name, member})
		}
	}
	return rows
}
