// Package stars is what kinds of star there are: the seven classes of the main
// sequence, a catalogue of stars with the type each is listed under and the
// guide to every kind.
package stars

// Class is one of the seven by the heat of the surface, the hottest first.
type Class int

const (
	O Class = iota
	B
	A
	F
	G
	K
	M
	Classes
)

const letters = "OBAFGKM"

func (c Class) String() string { return letters[c : c+1] }

// Range is from one figure to another; 0 is no limit on that side.
type Range struct{ Least, Most float64 }

// Middle is what stands for the range where one figure must: its middle, else
// its least where it has no other end.
func (r Range) Middle() float64 {
	if r.Most == 0 {
		return r.Least
	}
	return (r.Least + r.Most) / 2
}

// Holds reports whether v is in the range.
func (r Range) Holds(v float64) bool { return v >= r.Least && (r.Most == 0 || v < r.Most) }

// Figures are what the stars of a class on the main sequence are like: Surface
// in kelvin, Mass, Width and Light beside the Sun's and Share, their part of all
// main-sequence stars in hundredths.
type Figures struct {
	Surface, Mass, Width, Light Range
	Share                       float64
}

// Table is the article Stellar classification's of the Harvard classes.
const Table = 1392133880

var figures = [Classes]Figures{
	O: {Range{33000, 0}, Range{16, 0}, Range{6.6, 0}, Range{30000, 0}, 0.00003},
	B: {Range{10000, 33000}, Range{2.1, 16}, Range{1.8, 6.6}, Range{25, 30000}, 0.12},
	A: {Range{7300, 10000}, Range{1.4, 2.1}, Range{1.4, 1.8}, Range{5, 25}, 0.61},
	F: {Range{6000, 7300}, Range{1.04, 1.4}, Range{1.15, 1.4}, Range{1.5, 5}, 3},
	G: {Range{5300, 6000}, Range{0.8, 1.04}, Range{0.96, 1.15}, Range{0.6, 1.5}, 7.6},
	K: {Range{3900, 5300}, Range{0.45, 0.8}, Range{0.7, 0.96}, Range{0.08, 0.6}, 12},
	M: {Range{2300, 3900}, Range{0.08, 0.45}, Range{0, 0.7}, Range{0, 0.08}, 76},
}

// Figures are the class's own.
func (c Class) Figures() Figures { return figures[c] }

// ClassOf is the class of any surface by its kelvin: hotter than the first is the
// first and cooler than the last the last.
func ClassOf(kelvin float64) Class {
	for _, c := range AllClasses() {
		if kelvin >= figures[c].Surface.Least {
			return c
		}
	}
	return M
}

// AllClasses are the seven, the hottest first.
func AllClasses() []Class { return []Class{O, B, A, F, G, K, M} }

// hottest is the surface the first class is drawn up to.
const hottest = 50000

// at is where a surface of so many kelvin stands along the classes: 0 is the
// hottest end of the first and 1 that of the next; false when none has it.
func at(kelvin float64) (float64, Class, bool) {
	for _, c := range AllClasses() {
		r := figures[c].Surface
		if r.Most == 0 {
			r.Most = hottest
		}
		if r.Holds(kelvin) {
			return float64(c) + (r.Most-kelvin)/(r.Most-r.Least), c, true
		}
	}
	return 0, 0, false
}
