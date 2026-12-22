package contest

import "time"

// ScreenKeyCreated gives the contest the key that opens the big screen through the tunnel; the first key stays.
type ScreenKeyCreated struct {
	Key string `json:"key"`
}

func (ScreenKeyCreated) Kind() string { return "screen_key_created" }

func (ScreenKeyCreated) Facts() Facts {
	return Facts{}
}

func (p ScreenKeyCreated) apply(state *State, _ time.Time) {
	if state.ScreenKey == "" {
		state.ScreenKey = p.Key
	}
}
