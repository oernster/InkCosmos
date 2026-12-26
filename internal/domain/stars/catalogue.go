package stars

import (
	"regexp"
	"strconv"
	"strings"
)

// Which stars the catalogue holds: those within Near light years and those that
// seem at least as bright as Eye, the faintest the eye sees.
const (
	Near = 80
	Eye  = 6.5
)

// Star is one of the catalogue: its spectral type as listed, how far away it is
// in light years and how much light it gives beside the Sun's.
type Star struct {
	Name, Type  string
	Away, Light float64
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
// whose type says where they stand.
type Catalogue struct {
	All  []Star
	Dots []Dot
}

// New is a catalogue of stars given those that seem brightest first.
func New(all []Star) *Catalogue {
	c := &Catalogue{All: all}
	for _, s := range all {
		if d, ok := s.dot(); ok {
			c.Dots = append(c.Dots, d)
		}
	}
	return c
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
	m := classed.FindStringSubmatch(before.ReplaceAllString(s.Type, "$1"))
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
