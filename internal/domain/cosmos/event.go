package cosmos

import "math"

// Event is something named that happened at a time.
type Event struct {
	// Key names its words.
	Key, Name string
	Years     float64
	// About says that the time is not known to two figures (FR-021).
	About bool
	// Said is how its time is written where years would mean nothing to a
	// reader; empty for one written in years.
	Said string
	// Plain says in words what a Said in powers of ten means.
	Plain string
}

// Seconds and minutes in years.
const (
	second = 1 / secondsPerYear
	minute = 60 * second
)

// The epochs' ends (FR-021): when light was set free and when the first stars
// shone, as Wikipedia's articles give them.
const (
	lightFree  = 380e3
	firstStars = 200e6
)

// Events are those of the model in order. Their times are those of their
// Wikipedia articles, save the two the model itself gives.
func (m *Model) Events() []Event {
	return []Event{
		{Key: "inflation", Name: "Inflation", Years: 1e-32 * second, About: true, Said: "10⁻³² seconds", Plain: "That is far under a trillionth of a second."},
		{Key: "quarks", Name: "Quark epoch", Years: 1e-12 * second, About: true, Said: "10⁻¹² seconds", Plain: "That is a trillionth of a second."},
		{Key: "neutrinos", Name: "Neutrinos set free", Years: second, About: true, Said: "About 1 second"},
		{Key: "nuclei", Name: "The first nuclei", Years: 3 * minute, About: true, Said: "About 3 minutes"},
		{Key: "matter", Name: "Matter takes over", Years: m.MatterRules()},
		{Key: "recombination", Name: "Recombination", Years: lightFree},
		{Key: "dark-ages", Name: "The Dark Ages", Years: 3e6, About: true},
		{Key: "first-stars", Name: "The first stars", Years: firstStars, About: true},
		{Key: "reionization", Name: "Reionization ends", Years: 1e9, About: true},
		{Key: "milky-way", Name: "The Milky Way's disc", Years: 5e9, About: true},
		{Key: "solar-system", Name: "The Solar System", Years: 9.2e9},
		{Key: "dark-energy", Name: "Dark energy takes over", Years: m.DarkRules()},
		{Key: "today", Name: "Today", Years: m.now, Said: "Today"},
	}
}

// Epoch is a named stretch of the charts (FR-021). About says that its end is
// not known to two figures.
type Epoch struct {
	Name     string
	From, To float64
	About    bool
}

// Epochs are the stretches from the first hour to today, one after another.
func (m *Model) Epochs() []Epoch {
	return []Epoch{
		{Name: "Glowing fog", From: Hour, To: lightFree},
		{Name: "Dark ages", From: lightFree, To: firstStars, About: true},
		{Name: "Stars", From: firstStars, To: m.now},
	}
}

// same is how near two times are to be one and the same: finer than any time a
// reader can enter.
const same = 1e-9

// Is reports whether e happened at a time.
func (e Event) Is(years float64) bool { return math.Abs(years-e.Years) <= same*e.Years }

// Around are the places in events of the last at or before a time, then of the
// nearest before and after it; negative for none.
func Around(events []Event, years float64) (at, before, after int) {
	at, before, after = -1, -1, -1
	for i, e := range events {
		switch {
		case e.Is(years):
			at = i
		case e.Years < years:
			at, before = i, i
		case after < 0:
			after = i
		}
	}
	return at, before, after
}

// Along is where a time stands on the charts' line, 0 at the first hour and 1
// today; TimeAlong is the time there.
func (m *Model) Along(years float64) float64 { return math.Log(years/Hour) / math.Log(m.now/Hour) }

func (m *Model) TimeAlong(along float64) float64 {
	return Hour * math.Pow(m.now/Hour, min(max(0, along), 1))
}
