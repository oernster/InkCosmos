package cosmos

import "math"

// Ahead is how far ahead of today the model is used, in years (FR-141).
const Ahead = 100e9

// After is the universe so many years after today, should dark energy stay as it
// is. Light and neutrinos no longer count, which gives it an exact answer.
func (m *Model) After(years float64) Moment {
	const halves = 3.0 / 2
	pull := math.Sqrt(m.dark)
	turns := math.Asinh(math.Sqrt(m.dark/matterToday)) + halves*pull*years/m.growingToday()
	size := math.Cbrt(matterToday / m.dark * math.Pow(math.Sinh(turns), 2))
	return m.sized(m.now+years, size)
}

// growingToday is growing at today's size for a universe of matter and dark
// energy alone.
func (m *Model) growingToday() float64 {
	return kmPerMegaparsec / hubble / secondsPerYear
}

// Coming is something named that lies ahead (FR-140).
type Coming struct {
	// Key names its words.
	Key, Name string
	// Years are from today and When how those are written.
	Years float64
	When  string
	// Least says that it comes no sooner than that. Listed is how a list writes
	// such a time, where that is not When.
	Least  bool
	Listed string
	// Hypothetical says that it follows from a theory not confirmed rather than
	// from a model of what has been measured.
	Hypothetical bool
}

// Comings are what lies ahead in order, at the times their articles give.
func Comings() []Coming {
	return []Coming{
		{Key: "oceans", Name: "The Earth's oceans boil away", Years: 1e9, When: "1 billion"},
		{Key: "andromeda", Name: "Andromeda may meet the Milky Way", Years: 4.5e9, When: "4.5 billion"},
		{Key: "red-giant", Name: "The Sun swells into a red giant", Years: 5e9, When: "5 billion"},
		{Key: "earth", Name: "The Sun may swallow the Earth", Years: 7.6e9, When: "7.6 billion"},
		{Key: "horizon", Name: "Far galaxies pass out of sight", Years: 150e9, When: "150 billion"},
		{Key: "last-stars", Name: "The last stars form", Years: 1e14, When: "100 trillion"},
		{Key: "black-dwarf", Name: "The Sun is a cold black dwarf", Years: 1e15, When: "1,000 trillion", Least: true, Hypothetical: true},
		{Key: "protons", Name: "Protons may decay", Years: 1e34, When: "10³⁴", Least: true, Listed: "over 10³⁴", Hypothetical: true},
		{Key: "small-holes", Name: "Star-sized black holes are gone", Years: 2e64, When: "2 × 10⁶⁴", Hypothetical: true},
		{Key: "giant-holes", Name: "Giant black holes are gone", Years: 2e93, When: "2 × 10⁹³", Hypothetical: true},
	}
}

// Ages are the stretches of time ahead, one after another: each is named for
// what still shines or is left in it.
func Ages() []Epoch {
	const today, starsEnd, holesRule, holesEnd = 1, 1e14, 1e43, 1e100
	return []Epoch{
		{Name: "Stars shine", From: today, To: starsEnd},
		{Name: "Dead stars", From: starsEnd, To: holesRule},
		{Name: "Black holes", From: holesRule, To: holesEnd},
	}
}
