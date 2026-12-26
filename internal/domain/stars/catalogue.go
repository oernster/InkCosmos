package stars

import (
	"regexp"
	"strconv"
	"strings"

	folding "remarkablepro-common/domain/letters"
)

// Which stars the catalogue holds: those within Near light years and those that
// seem at least as bright as Eye, the faintest the eye sees.
const (
	Near = 80
	Eye  = 6.5
)

// Star is one of the catalogue: its spectral type as listed, how far away it is
// in light years and how much light it gives beside the Sun's. Seen is its
// magnitude from here, the less the brighter; both mean nothing where Light is 0,
// which is for one whose light to the eye is not listed. Also is another name it
// goes by and Familiar the one readers know it by, each empty for none. Main is
// the star it goes round with, empty for a main star. Motion is given for those
// within Near light years.
type Star struct {
	Name, Also, Familiar, Main, Type string
	Away, Light, Seen                float64
	Motion
}

// Dot is where a star stands on the chart: At along the classes from 0 to the
// number of them. A white dwarf's Class is that of its heat.
type Dot struct {
	At, Light float64
	Class     Class
	Dwarf     bool
	families  uint
}

// In reports whether the star is one of a family.
func (d Dot) In(f Family) bool { return d.families&(1<<f) != 0 }

// Catalogue is the stars, those that seem brightest first. Dots are of those
// whose type says where they stand; Neighbours are the places in All of those
// within Near light years, the nearest first.
type Catalogue struct {
	All        []Star
	Dots       []Dot
	Neighbours []int
	folded     []string
}

// New is a catalogue of stars given those that seem brightest first.
func New(all []Star) *Catalogue {
	c := &Catalogue{All: all, Neighbours: neighbours(all)}
	for _, i := range c.Neighbours {
		c.folded = append(c.folded, folding.Fold(all[i].Name+" "+all[i].Also+" "+all[i].Familiar))
	}
	for _, s := range all {
		if d, ok := s.dot(); ok {
			c.Dots = append(c.Dots, d)
		}
	}
	return c
}

// Find are the places in All of the neighbours with a word of a name starting with
// typed (FR-105).
func (c *Catalogue) Find(typed string) []int {
	found := folding.Find(c.folded, typed)
	for i, n := range found {
		found[i] = c.Neighbours[n]
	}
	return found
}

// Named is the place in All of the neighbour of a name; false for none.
func (c *Catalogue) Named(name string) (int, bool) {
	for _, i := range c.Neighbours {
		if c.All[i].Name == name {
			return i, true
		}
	}
	return 0, false
}

// Of are the stars of a family, those that seem brightest first.
func (c *Catalogue) Of(f Family) (out []Star) {
	for _, s := range c.All {
		if s.in(f) {
			out = append(out, s)
		}
	}
	return out
}

// Nearest is the nearest of some stars.
func Nearest(of []Star) (near Star) {
	for i, s := range of {
		if i == 0 || s.Away < near.Away {
			near = s
		}
	}
	return near
}

// The marks before a class that older lists give: subdwarfs, dwarfs and giants.
var (
	before = regexp.MustCompile(`^(?:esd|sd|d|g)([A-Z])`)
	// classed is the class, its tenth and whatever follows; sized is the first
	// luminosity class in that.
	classed = regexp.MustCompile(`^([OBAFGKMobafgkm])(\d(?:\.\d)?)?(.*)$`)
	sized   = regexp.MustCompile(`[IV]+`)
	// white is a white dwarf with the number its heat is told by.
	white = regexp.MustCompile(`^D[A-Z]*(\d+(?:\.\d)?)`)
	// emitting is the mark of bright lines, which is no part of iron or helium.
	emitting = regexp.MustCompile(`(?:^|[^FH])e`)
)

// dwarfHeat over the number of a white dwarf's type is its surface in kelvin.
const dwarfHeat = 50400

// brightestDwarf is more light than a white dwarf gives: one listed with more is
// listed wrongly.
const brightestDwarf = 1

func (s Star) dwarf() bool { return strings.HasPrefix(s.Type, "D") && s.Light < brightestDwarf }

// parts are the class of an ordinary star, how far into it the star is and what
// its type says after that.
func (s Star) parts() (c Class, into float64, after string, ok bool) {
	m := s.split()
	if m == nil {
		return 0, 0, "", false
	}
	const tenths, middle = 10, 5
	digit, err := strconv.ParseFloat(m[2], 64)
	if err != nil { // the type names the class alone
		digit = middle
	}
	return Class(strings.Index(letters, strings.ToUpper(m[1]))), digit / tenths, m[3], true
}

func (s Star) split() []string {
	return classed.FindStringSubmatch(before.ReplaceAllString(s.Type, "$1"))
}

// tenth reports whether the type says how far into its class the star is.
func (s Star) tenth() bool { return s.split()[2] != "" }

func (s Star) dot() (d Dot, ok bool) {
	d.Light, d.Dwarf = s.Light, s.dwarf()
	if d.Dwarf {
		if m := white.FindStringSubmatch(s.Type); m != nil {
			number, _ := strconv.ParseFloat(m[1], 64) // the pattern lets only numbers through
			d.At, d.Class, ok = at(dwarfHeat / number)
		}
	} else if c, into, _, found := s.parts(); found {
		d.At, d.Class, ok = float64(c)+into, c, true
	}
	for f := range Families {
		if s.in(f) {
			d.families |= 1 << f
		}
	}
	return d, ok
}
