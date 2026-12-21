package contest

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Setup is the contest as the organizer prepares and edits it, saved whole on each edit. Teams refer to their round
// and members by ID, so names change freely.
type Setup struct {
	// ContestID is made at random when the setup is first saved and never changes after; phones keep it with what
	// they hold, so nothing of one contest reaches another.
	ContestID    string        `json:"contest_id"`
	Contest      Contest       `json:"contest"`
	Rounds       []RoundSetup  `json:"rounds"`
	Participants []Participant `json:"participants"`
	Teams        []TeamSetup   `json:"teams"`
}

type RoundSetup struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	PieceTotal       int    `json:"piece_total"`
	TimeLimitSeconds int    `json:"time_limit_seconds"`
}

type Participant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TeamSetup struct {
	Number  int    `json:"number"`
	RoundID string `json:"round_id"`
	// Name is the team name the organizer gave, empty for none.
	Name      string   `json:"name,omitempty"`
	MemberIDs []string `json:"member_ids"`
}

// Refusal is a setup the rules refuse; Code names its message, "error.<Code>", and Args its placeholders.
type Refusal struct {
	Code string
	Args map[string]string
}

func (r Refusal) Error() string { return r.Code }

func refuse(code string, args ...string) Refusal {
	r := Refusal{Code: code, Args: map[string]string{}}
	for i := 0; i+1 < len(args); i += 2 {
		r.Args[args[i]] = args[i+1]
	}
	return r
}

func EncodeSetup(setup Setup) (json.RawMessage, error) {
	return json.Marshal(setup)
}

// DecodeSetup reads a saved setup; no document yet is the empty setup.
func DecodeSetup(doc json.RawMessage) (Setup, error) {
	var setup Setup
	if doc == nil {
		return setup, nil
	}
	if err := json.Unmarshal(doc, &setup); err != nil {
		return Setup{}, fmt.Errorf("setup: %w", err)
	}
	return setup, nil
}

// SameName tells whether two participant names are the same person's: case and extra spaces do not count.
func SameName(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

func (s Setup) clone() Setup {
	c := Setup{
		ContestID:    s.ContestID,
		Contest:      s.Contest,
		Rounds:       slices.Clone(s.Rounds),
		Participants: slices.Clone(s.Participants),
		Teams:        slices.Clone(s.Teams),
	}
	for i := range c.Teams {
		c.Teams[i].MemberIDs = slices.Clone(c.Teams[i].MemberIDs)
	}
	return c
}

func (s Setup) round(id string) (RoundSetup, bool) {
	i := slices.IndexFunc(s.Rounds, func(r RoundSetup) bool { return r.ID == id })
	if i < 0 {
		return RoundSetup{}, false
	}
	return s.Rounds[i], true
}

func (s Setup) participantByName(name string) (Participant, bool) {
	i := slices.IndexFunc(s.Participants, func(p Participant) bool { return SameName(p.Name, name) })
	if i < 0 {
		return Participant{}, false
	}
	return s.Participants[i], true
}

// NewRoundID is an ID no round of the setup has.
func (s Setup) NewRoundID() string {
	return newID("r", len(s.Rounds), func(id string) bool { _, used := s.round(id); return used })
}

func (s Setup) NewParticipantID() string {
	return newID("p", len(s.Participants), func(id string) bool {
		return slices.ContainsFunc(s.Participants, func(p Participant) bool { return p.ID == id })
	})
}

func newID(prefix string, count int, used func(string) bool) string {
	for n := count + 1; ; n++ {
		if id := prefix + strconv.Itoa(n); !used(id) {
			return id
		}
	}
}

// WithTeam adds a team whose members are found by name, adding the participants no one has yet. A team of one has no
// team name; a team of several, which must have one, is named after its members.
func (s Setup) WithTeam(number int, roundID string, memberNames ...string) Setup {
	next := s.clone()
	team := TeamSetup{Number: number, RoundID: roundID}
	if len(memberNames) > 1 {
		team.Name = strings.Join(memberNames, ", ")
	}
	for _, name := range memberNames {
		participant, found := next.participantByName(name)
		if !found {
			participant = Participant{ID: next.NewParticipantID(), Name: strings.TrimSpace(name)}
			next.Participants = append(next.Participants, participant)
		}
		team.MemberIDs = append(team.MemberIDs, participant.ID)
	}
	next.Teams = append(next.Teams, team)
	return next
}

// check is what any setup must respect, whatever the log says. A broken reference is the code's mistake, not the
// organizer's, so it is a plain error.
func (s Setup) check() error {
	if strings.TrimSpace(s.Contest.Name) == "" {
		return refuse("contest_name")
	}
	for i, round := range s.Rounds {
		switch {
		case round.ID == "" || slices.ContainsFunc(s.Rounds[:i], func(r RoundSetup) bool { return r.ID == round.ID }):
			return fmt.Errorf("round ID %q missing or used twice", round.ID)
		case strings.TrimSpace(round.Name) == "":
			return refuse("round_name")
		case slices.ContainsFunc(s.Rounds[:i], func(r RoundSetup) bool { return strings.EqualFold(r.Name, round.Name) }):
			return refuse("round_name_used")
		case round.PieceTotal <= 0:
			return refuse("round_pieces")
		case round.TimeLimitSeconds <= 0:
			return refuse("round_time_limit")
		}
	}
	names := map[string]string{}
	for i, participant := range s.Participants {
		switch {
		case participant.ID == "" || slices.ContainsFunc(s.Participants[:i], func(p Participant) bool { return p.ID == participant.ID }):
			return fmt.Errorf("participant ID %q missing or used twice", participant.ID)
		case strings.TrimSpace(participant.Name) == "":
			return refuse("participant_name")
		case slices.ContainsFunc(s.Participants[:i], func(p Participant) bool { return SameName(p.Name, participant.Name) }):
			return refuse("participant_name_used", "name", participant.Name)
		}
		names[participant.ID] = participant.Name
	}
	numbers := map[int]bool{}
	inRound := map[string]bool{}
	teamNames := map[string]bool{}
	for _, team := range s.Teams {
		round, found := s.round(team.RoundID)
		nameKey := round.ID + "\x00" + canonicalName(team.Name)
		switch {
		case team.Number <= 0:
			return refuse("team_number")
		case numbers[team.Number]:
			return refuse("team_number_used")
		case !found:
			return refuse("team_round")
		case len(team.MemberIDs) == 0:
			return refuse("team_names")
		case len(team.MemberIDs) > 1 && strings.TrimSpace(team.Name) == "":
			return refuse("team_name_required")
		case strings.TrimSpace(team.Name) != "" && teamNames[nameKey]:
			return refuse("team_name_used", "name", team.Name, "round", round.Name)
		}
		numbers[team.Number] = true
		teamNames[nameKey] = true
		for _, id := range team.MemberIDs {
			name, known := names[id]
			if !known {
				return fmt.Errorf("team %d: unknown participant ID %q", team.Number, id)
			}
			key := round.ID + "\x00" + id
			if inRound[key] {
				return refuse("participant_twice", "name", name, "round", round.Name)
			}
			inRound[key] = true
		}
	}
	return nil
}

// checkEdit refuses what may no longer change once a round has started: anything of the round but its name, and a
// team's number, round or removal. Everything else may change, even when it contradicts the log.
func checkEdit(before, after Setup, state State) error {
	started := map[string]bool{}
	for _, round := range state.Rounds {
		started[round.ID] = round.Started()
	}
	for _, old := range before.Rounds {
		if !started[old.ID] {
			continue
		}
		now, kept := after.round(old.ID)
		if !kept || now.PieceTotal != old.PieceTotal || now.TimeLimitSeconds != old.TimeLimitSeconds {
			return refuse("round_locked", "round", old.Name)
		}
	}
	for _, old := range before.Teams {
		if !started[old.RoundID] {
			continue
		}
		if !slices.ContainsFunc(after.Teams, func(t TeamSetup) bool { return t.Number == old.Number && t.RoundID == old.RoundID }) {
			return refuse("team_locked", "number", strconv.Itoa(old.Number))
		}
	}
	return nil
}

// stateOf is the setup as the state shows it, before any event.
func stateOf(setup Setup) State {
	state := State{ContestID: setup.ContestID, Contest: setup.Contest}
	for _, round := range setup.Rounds {
		state.Rounds = append(state.Rounds, Round{
			ID:         round.ID,
			Name:       round.Name,
			PieceTotal: round.PieceTotal,
			TimeLimit:  time.Duration(round.TimeLimitSeconds) * time.Second,
		})
	}
	names := map[string]string{}
	for _, participant := range setup.Participants {
		names[participant.ID] = participant.Name
	}
	for _, team := range setup.Teams {
		shown := Team{Number: team.Number, RoundID: team.RoundID, Name: team.Name}
		for _, id := range team.MemberIDs {
			shown.Members = append(shown.Members, names[id])
		}
		if shown.Name == "" {
			shown.Name = strings.Join(shown.Members, ", ")
		}
		state.Teams = append(state.Teams, shown)
	}
	return state
}
