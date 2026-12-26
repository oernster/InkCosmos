// Package eclipses is every eclipse of the Sun and the Moon the atlas holds: when
// it is greatest, how much is covered and which parts of the world see it.
package eclipses

import (
	"math"
	"slices"
	"sort"
	"time"

	"inkcosmos/internal/domain/planets"
)

// Body is what is eclipsed.
type Body int

const (
	Sun Body = iota
	Moon
	Bodies
)

func (b Body) String() string { return [Bodies]string{"Sol", "Moon"}[b] }

// Kind is how an eclipse is at its greatest.
type Kind int

const (
	Partial Kind = iota
	Total
	// Annular is one where a ring of the Sun is left and Hybrid one that is
	// annular from some places and total from others.
	Annular
	Hybrid
	// Penumbral is one where the Moon meets the part shadow alone.
	Penumbral
	Kinds
)

func (k Kind) String() string {
	return [Kinds]string{"Partial", "Total", "Annular", "Hybrid", "Penumbral"}[k]
}

// Eclipse is one eclipse.
type Eclipse struct {
	Body Body
	Kind Kind
	// Date and Second are when it is greatest, the seconds from midnight in
	// universal time.
	Date   planets.Date
	Second int
	// Gamma is how far the shadow's middle passes the Earth's, in the Earth's
	// radii; for an eclipse of the Moon how far north of the shadow's middle the
	// Moon is.
	Gamma float64
	// Size is how much is covered. For the Sun it is the Moon's width beside
	// the Sun's; where the eclipse is partial it is the part of the Sun's width
	// covered. For the Moon it is the part of its width in the full shadow, below
	// 0 when it misses that. Outer is the same for the part shadow.
	Size, Outer float64
	// Longest is how many seconds the Sun is covered or a ring for, where that is
	// greatest; 0 where it is not known.
	Longest int
	// Outside, Inside and Whole are how many seconds the Moon is at all in the
	// part shadow, at all in the full one and wholly in that.
	Outside, Inside, Whole int
	// Seen are the parts of the world that see any of it and Best those that see
	// the Sun covered or a ring; empty for none.
	Seen, Best string
	// Told says that there is an article on it.
	Told bool
}

// Day is an eclipse's day: those from the first the atlas holds.
func (e Eclipse) Day() int { return int(e.Date.Days()) }

// MoonWidth is half the Moon's width in the Earth's radii.
const MoonWidth = 0.2725

// Shadows are half the widths of the Earth's full shadow and its part shadow
// where the Moon crosses them, in the Earth's radii.
func (e Eclipse) Shadows() (full, part float64) {
	reach := func(size float64) float64 { return 2*MoonWidth*size + math.Abs(e.Gamma) - MoonWidth }
	return reach(e.Size), reach(e.Outer)
}

// Catalogue is every eclipse in order of time.
type Catalogue struct{ All []Eclipse }

// New puts eclipses in order.
func New(all []Eclipse) *Catalogue {
	all = slices.Clone(all)
	slices.SortFunc(all, func(a, b Eclipse) int { return a.Day() - b.Day() })
	return &Catalogue{all}
}

// Of are the places of the eclipses of a body; of both when it is none.
func (c *Catalogue) Of(b Body) (out []int) {
	for i, e := range c.All {
		if b == Bodies || e.Body == b {
			out = append(out, i)
		}
	}
	return out
}

// On is the place of the eclipse on a day; false when there is none.
func (c *Catalogue) On(day int) (int, bool) {
	i := sort.Search(len(c.All), func(i int) bool { return c.All[i].Day() >= day })
	return i, i < len(c.All) && c.All[i].Day() == day
}

// Next is the place of the first eclipse greatest at or after a time; the last
// when there is none.
func (c *Catalogue) Next(at time.Time) int {
	const wholeDay = 24 * time.Hour
	at = at.UTC()
	day, passed := int(planets.DateOf(at).Days()), int(at.Sub(at.Truncate(wholeDay))/time.Second)
	i := sort.Search(len(c.All), func(i int) bool {
		e := c.All[i]
		return e.Day() > day || e.Day() == day && e.Second >= passed
	})
	return min(i, len(c.All)-1)
}
