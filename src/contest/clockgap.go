package contest

import "time"

// ClockGap is how far a phone's clock was from the laptop's, phone minus laptop: negative means the phone was behind.
// ErrorMS bounds how wrong the measure can be, and is never zero for a gap that was measured.
type ClockGap struct {
	MS      int `json:"ms"`
	ErrorMS int `json:"error_ms"`
}

// maxClockMove is how much a phone's clock may move between two measures before the times stamped between them are in
// doubt.
const maxClockMove = time.Second

func (g ClockGap) Duration() time.Duration { return time.Duration(g.MS) * time.Millisecond }

func (g ClockGap) margin() time.Duration { return time.Duration(g.ErrorMS) * time.Millisecond }

func (g ClockGap) measured() bool { return g.ErrorMS > 0 }

// MovedBy tells whether the clock moved for certain between the two measures: what their errors may explain is no move.
func (g ClockGap) MovedBy(next ClockGap) bool {
	return g.measured() && next.measured() && (next.Duration()-g.Duration()).Abs() > maxClockMove+g.margin()+next.margin()
}

// Latest is the gap to believe after the next measure: that one, unless it is only a less precise view of the same gap.
func (g ClockGap) Latest(next ClockGap) ClockGap {
	switch {
	case !next.measured():
		return g
	case next.ErrorMS <= g.ErrorMS || (next.Duration()-g.Duration()).Abs() > g.margin()+next.margin():
		return next
	}
	return g
}
