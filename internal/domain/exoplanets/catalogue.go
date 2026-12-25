package exoplanets

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/letters"
)

// Catalogue is every planet, those of a year together and the nearest of them
// first (FR-063). Planets are named by their place in it.
type Catalogue struct {
	Planets []Planet
	// folded are their names and their stars' as a search reads them.
	folded []string
	// Dated is the day the table was taken, in words.
	Dated string
	// First and Last are the years the first and the latest were found.
	First, Last int
}

// New is a catalogue of planets, which hold at least one.
func New(planets []Planet) *Catalogue {
	c := &Catalogue{Planets: slices.Clone(planets)}
	slices.SortStableFunc(c.Planets, func(a, b Planet) int {
		return cmp.Or(cmp.Compare(a.Year, b.Year), cmp.Compare(away(a), away(b)), cmp.Compare(a.Name, b.Name))
	})
	c.First, c.Last = c.Planets[0].Year, c.Planets[len(c.Planets)-1].Year
	for _, p := range c.Planets {
		name := letters.Fold(p.Name)
		if star := letters.Fold(p.Star); !strings.HasPrefix(name, star) {
			name += " " + star
		}
		c.folded = append(c.folded, name)
	}
	return c
}

// away is how far p is for putting it in order: one with no distance is last.
func away(p Planet) float64 {
	if !p.Distance.Known {
		return math.Inf(1)
	}
	return p.Distance.Value
}

// all are the places of the planets that pass f and belong.
func (c *Catalogue) all(f Filter, belongs func(Planet) bool) []int {
	var out []int
	for i, p := range c.Planets {
		if belongs(p) && f.Passes(p) {
			out = append(out, i)
		}
	}
	return out
}

// Found are the planets of a year that pass f; Known those of every year up to
// it.
func (c *Catalogue) Found(year int, f Filter) []int {
	return c.all(f, func(p Planet) bool { return p.Year == year })
}

func (c *Catalogue) Known(year int, f Filter) []int {
	return c.all(f, func(p Planet) bool { return p.Year <= year })
}

// Count is how many planets were found each way in a year.
type Count [Ways]int

// Total is how many that is altogether.
func (n Count) Total() int {
	sum := 0
	for _, k := range n {
		sum += k
	}
	return sum
}

// Years are the counts of each year from the first to the last of those that
// pass f (FR-060).
func (c *Catalogue) Years(f Filter) []Count {
	out := make([]Count, c.Last-c.First+1)
	for _, i := range c.Known(c.Last, f) {
		p := c.Planets[i]
		out[p.Year-c.First][p.Way]++
	}
	return out
}

// Placed parts the planets known by a year into those with both a width and a
// period to draw them by and how many lack one (FR-062).
func (c *Catalogue) Placed(year int, f Filter) (drawn []int, without int) {
	for _, i := range c.Known(year, f) {
		if p := c.Planets[i]; p.Width.Exactly() && p.Period.Exactly() {
			drawn = append(drawn, i)
		} else {
			without++
		}
	}
	return drawn, without
}

// System are the planets of a planet's star, itself too, the innermost first
// and those with no orbit known last (FR-064).
func (c *Catalogue) System(of int) []int {
	star := c.Planets[of].Star
	out := c.all(Filter{}, func(p Planet) bool { return p.Star == star })
	place := func(i int) float64 {
		if c.Planets[i].Orbit == 0 {
			return math.Inf(1)
		}
		return c.Planets[i].Orbit
	}
	slices.SortStableFunc(out, func(a, b int) int {
		return cmp.Or(cmp.Compare(place(a), place(b)), cmp.Compare(c.Planets[a].Name, c.Planets[b].Name))
	})
	return out
}

// Find are the planets whose name or star's name has a word starting with
// typed (FR-066).
func (c *Catalogue) Find(typed string) []int { return letters.Find(c.folded, typed) }

// Named is the place of the planet of a name; false for none.
func (c *Catalogue) Named(name string) (int, bool) {
	i := slices.IndexFunc(c.Planets, func(p Planet) bool { return p.Name == name })
	return i, i >= 0
}

// Holds reports whether a year is one of the catalogue's.
func (c *Catalogue) Holds(year int) bool { return year >= c.First && year <= c.Last }
