package contest

import (
	"strings"
	"time"
)

// Nobody types a date: a typed time of day is the one closest to a reference moment. The judge page has the same rule.

// LongestSureTimeLimit is the time limit beyond which a finish time typed without its date may fall on the wrong day.
const LongestSureTimeLimit = 24 * time.Hour

// closestTimeOfDay reads HH:MM:SS (or HH:MM) as that time on the laptop's clock, on the day that puts it closest to the
// reference; at equal distance, on the reference's own day.
func closestTimeOfDay(reference time.Time, text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	typed, err := time.Parse(time.TimeOnly, text)
	if err != nil {
		if typed, err = time.Parse("15:04", text); err != nil {
			return time.Time{}, false
		}
	}
	year, month, day := reference.Local().Date()
	onDay := func(day int) time.Time {
		return time.Date(year, month, day, typed.Hour(), typed.Minute(), typed.Second(), 0, time.Local)
	}
	closest := onDay(day)
	for _, other := range []time.Time{onDay(day - 1), onDay(day + 1)} {
		if other.Sub(reference).Abs() < closest.Sub(reference).Abs() {
			closest = other
		}
	}
	return closest, true
}

// finishReference is the middle of the number's round. A number of no team, or of a round not started, has none: its
// finish is then close to recordedAt.
func (s State) finishReference(number int, recordedAt time.Time) time.Time {
	round, ok := s.roundOfNumber(number)
	if !ok || !round.Started() {
		return recordedAt
	}
	return round.Start().Add(round.TimeLimit / 2)
}
