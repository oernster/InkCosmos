// Package galaxies is where the galaxies that were measured lie in thin strips of
// the sky, with how large the greatest black holes are.
package galaxies

import "math"

// Sort is what a survey measured.
type Sort int

const (
	Galaxy Sort = iota
	Red         // a bright red galaxy, seen further off
	Quasar
	Sorts
)

// The strips of the sky run along its equator: From and Wide are where they start
// and how far they go, in degrees of right ascension; each lies from the equator
// north.
const (
	From = 309
	Wide = 102
)

// Strip is one of them: it goes Out so many light years as they are today and is
// Thick degrees from south to north. Rings are the distances marked on it.
type Strip struct {
	Out, Thick float64
	Rings      []float64
}

const billion = 1e9

// Strips are those there are, the near one first.
var Strips = []Strip{
	{Out: 3 * billion, Thick: 1.5, Rings: []float64{1 * billion, 2 * billion, 3 * billion}},
	{Out: 18 * billion, Thick: 0.4, Rings: []float64{6 * billion, 12 * billion, 18 * billion}},
}

const halves = 2

// Half is how far a strip goes either side of its middle, in radians.
const Half = Wide * math.Pi / 180 / halves

// Dot is something measured: Turn is how far right of the strip's middle it is
// seen, in radians. East is on the left, as it is in the sky.
type Dot struct {
	Turn, Redshift float64
	Sort
}

// Survey is what was measured: how many things in all and those in each strip.
// Thanks is the acknowledgement those who measured them ask for.
type Survey struct {
	Measured int
	Strips   [][]Dot
	Thanks   string
}

// Turned is Dot's Turn for a right ascension in degrees; false when that is
// outside the strips.
func Turned(right float64) (float64, bool) {
	const whole = 360
	along := math.Mod(right-From+whole, whole)
	return Half - along*math.Pi/180, along < Wide
}

// Giant is a black hole at the middle of a galaxy by its mass in Suns.
type Giant struct {
	Name string
	Suns float64
}

// The giants shown (FR-126) with the masses their articles give: the heaviest of
// them, that of the galaxy Messier 87 and our own Galaxy's.
var (
	Greatest = Giant{"TON 618", 40.7e9}
	OfM87    = Giant{"M87*", 6.5e9}
	Ours     = Giant{"Sagittarius A*", 4.297e6}
)

// Neptune is how far that planet is from the Sun, in AU.
const Neptune = 30.07

// Radius is how far the event horizon is from the middle, in AU, of a black hole
// that does not spin.
func (g Giant) Radius() float64 {
	const (
		gravity = 6.6743e-11
		sun     = 1.98847e30    // kilograms
		light   = 299792458     // metres a second
		au      = 149597870700. // metres
	)
	return 2 * gravity * g.Suns * sun / (light * light) / au
}
