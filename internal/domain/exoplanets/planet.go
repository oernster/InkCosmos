// Package exoplanets is the catalogue of planets of other stars: what is known
// of each, which were found in a year, which pass a filter and which a reader's
// letters find.
package exoplanets

// Bound says that a figure is only a limit.
type Bound int

const (
	Exact Bound = iota
	AtMost
	AtLeast
	Bounds
)

// Measure is a figure with the range of error its source gives: Up and Down are
// how far over and under it the truth may lie, both 0 when no range is given.
type Measure struct {
	Known    bool
	Value    float64
	Up, Down float64
	Bound    Bound
}

// Exactly reports whether m is a figure rather than a limit or nothing.
func (m Measure) Exactly() bool { return m.Known && m.Bound == Exact }

// Basis is what a mass or a width rests on.
type Basis int

const (
	Measured Basis = iota
	// Least is a mass measured only towards the Earth: the true one is this or
	// more.
	Least
	// Estimated is worked out by the catalogue from the other of the two.
	Estimated
	Bases
)

// Way is how a planet was found, as the charts divide them.
type Way int

const (
	Transit Way = iota
	RadialVelocity
	Microlensing
	Imaging
	Other
	Ways
)

// Planet is a planet of another star. Width and Mass are beside the Earth's,
// Period in days, Orbit its mean distance from its star in AU and Distance from
// the Sun in parsecs.
type Planet struct {
	Name, Star string
	Year       int
	Way        Way
	// Method is the catalogue's own name for how it was found.
	Method   string
	Disputed bool

	Width, Mass, Period, Distance Measure
	WidthFrom, MassFrom           Basis
	Orbit                         float64 // 0 when not known
}

// LightYears is how many a parsec is.
const LightYears = 3.26156

// Sizes the filter divides planets by, in widths of the Earth (FR-067).
const (
	Small  = 1.5
	Middle = 4
)

// Widths and distances to choose from; the first of each lets every planet
// pass.
const (
	AnyWidth = iota
	SmallWidth
	MiddleWidth
	LargeWidth
	WidthChoices
)

const (
	AnyDistance = iota
	Near
	Nearer // within the larger of the two distances
	DistanceChoices
)

// The distances to choose from, in light years.
const (
	NearYears = 50
	FarYears  = 500
)

// Filter is what the reader chose (FR-067). Its zero value lets every planet
// pass. Way is one more than the way chosen.
type Filter struct{ Way, Width, Distance int }

// Usable is f with any choice there is not taken out.
func (f Filter) Usable() Filter {
	held := func(n, most int) int {
		if n < 0 || n >= most {
			return 0
		}
		return n
	}
	return Filter{held(f.Way, int(Ways)+1), held(f.Width, WidthChoices), held(f.Distance, DistanceChoices)}
}

// Passes reports whether p is among those chosen. A planet whose figure is not
// known is in no choice that needs it.
func (f Filter) Passes(p Planet) bool {
	if f.Way > 0 && int(p.Way) != f.Way-1 {
		return false
	}
	if f.Width != AnyWidth {
		w := p.Width.Value
		if !p.Width.Exactly() || [WidthChoices]bool{
			SmallWidth: w >= Small, MiddleWidth: w < Small || w > Middle, LargeWidth: w <= Middle,
		}[f.Width] {
			return false
		}
	}
	if f.Distance != AnyDistance {
		most := [DistanceChoices]float64{Near: NearYears, Nearer: FarYears}[f.Distance]
		return p.Distance.Exactly() && p.Distance.Value*LightYears <= most
	}
	return true
}
