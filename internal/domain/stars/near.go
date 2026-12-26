package stars

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
)

// Vec is a place in light years from the Sun or a speed in light years a year:
// towards the middle of the Galaxy, the way the Galaxy turns and north of its
// plane.
type Vec [3]float64

// Long is how long v is.
func (v Vec) Long() float64 { return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]) }

// Motion is where a star is today and how it moves. Known is false for one whose
// speed towards or away from the Sun nobody has listed.
type Motion struct {
	At, Way Vec
	Known   bool
}

// After is where the star is once years have passed, before today when they are
// less than 0, with how far away that is; false where it is not known (FR-103).
func (s Star) After(years float64) (at Vec, away float64, ok bool) {
	if years == 0 {
		return s.At, s.Away, true
	}
	at = s.At
	for i, v := range s.Way {
		at[i] += v * years
	}
	return at, at.Long(), s.Known
}

// Dimmed is a star's magnitude once it is so many light years away.
func (s Star) Dimmed(away float64) float64 {
	const steps = 5 // magnitudes to a hundred times the light
	return s.Seen + steps*math.Log10(away/s.Away)
}

// Sort is what a star of the neighbourhood is coloured by: its class, else White
// for a white dwarf, Cool for one cooler than M (most of them are brown dwarfs) and
// Unlisted for one whose type says none of these.
type Sort int

// The sorts after those of the classes.
const (
	White = Sort(Classes) + iota
	Cool
	Unlisted
	Sorts
)

// Letter stands for a sort in the key.
func (s Sort) Letter() string {
	switch s {
	case White:
		return "D"
	case Cool:
		return "LTY"
	case Unlisted:
		return "?"
	}
	return Class(s).String()
}

// pale is a white dwarf's type up to the number its heat is told by.
var pale = regexp.MustCompile(`^D[A-Z]*(?:\d+(?:\.\d)?)?`)

// cooler is a type of those cooler than M: L, then T, then Y.
var cooler = regexp.MustCompile(`^[LTY]\d(?:\.\d)?`)

// Sort is the star's own with its type in short, empty where none is listed.
func (s Star) Sort() (Sort, string) {
	if s.dwarf() {
		return White, pale.FindString(s.Type)
	}
	if short := cooler.FindString(s.Type); short != "" {
		return Cool, short
	}
	c, into, _, ok := s.parts()
	if !ok {
		return Unlisted, ""
	}
	short := c.String()
	if s.tenth() {
		const tenths, figures = 10, 3
		short += strconv.FormatFloat(into*tenths, 'g', figures, 64)
	}
	return Sort(c), short
}

// Landmarks are neighbours whose names help a reader find their way, those first
// that a map must name before any other.
var Landmarks = []string{"Proxima Centauri", "Sirius", "Procyon", "Vega", "Altair", "Fomalhaut", "Tau Ceti", "Ran", "Barnard's Star", "Wolf 359"}

// Sorts are those the neighbours are of.
func (c *Catalogue) Sorts() (out []Sort) {
	has := [Sorts]bool{}
	for _, i := range c.Neighbours {
		s, _ := c.All[i].Sort()
		has[s] = true
	}
	for s := range Sorts {
		if has[s] {
			out = append(out, s)
		}
	}
	return out
}

// neighbours are the places of the stars within Near light years, the nearest
// first.
func neighbours(all []Star) (out []int) {
	for i, s := range all {
		if s.Away <= Near {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return cmp.Compare(all[a].Away, all[b].Away) })
	return out
}
