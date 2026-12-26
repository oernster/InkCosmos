// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
)

// The page's ground and its ink, what marks the time shown, notes, a button
// that leads nowhere, thin lines and the orbits.
var (
	White  = shared.White
	Black  = shared.Black
	Marker = shared.Red
	Note   = shared.Red
	Idle   = shared.Idle
	Line   = shared.Idle
	Orbit  = shared.Grey
)

// The curve of the universe's size, what it was made of and its three epochs.
var (
	Size      = shared.Red
	Radiation = shared.Yellow
	Matter    = shared.Cyan
	Dark      = shared.Purple

	Epochs = []color.RGBA{shared.Yellow, shared.Idle, shared.Cyan}
)

// Sun is the Sun's colour and Star that of every other.
var (
	Sun  = shared.Yellow
	Star = shared.Yellow
)

// The front page's drawings use these besides.
var (
	Lights = []color.RGBA{shared.Red, shared.Blue, shared.Purple}
	World  = shared.Orange
)

var bodies = [planets.Bodies]color.RGBA{
	planets.Mercury: shared.Idle, planets.Venus: shared.Yellow, planets.Earth: shared.Blue, planets.Mars: shared.Red,
	planets.Jupiter: shared.Orange, planets.Saturn: shared.Yellow, planets.Uranus: shared.Cyan, planets.Neptune: shared.Purple, planets.Pluto: shared.Idle,
}

// Pair are Pluto's colour and Charon's beside each other, Belt the asteroids' and
// Arm that of the orrery's arms.
var (
	Pair = [2]color.RGBA{shared.Orange, shared.Idle}
	Belt = shared.Grey
	Arm  = shared.Idle
)

// The stars' chart is on black, since white and yellow cannot be seen on paper:
// Grid is its lines' and Unlit that of the stars a page is not of.
var (
	Night = shared.Black
	Grid  = shared.Grey
	Unlit = shared.Grey
)

// What the kinds of star are drawn with besides the classes' colours.
var (
	Hot     = shared.Blue   // a hot star
	Warm    = shared.Orange // a disc of falling gas
	Cool    = shared.Red    // a cool star
	Compact = shared.Cyan   // a neutron star
	Shell   = shared.Yellow // gas alight
	Soot    = shared.Grey
	Field   = shared.Purple // magnetic
	Beam    = shared.Yellow
)

// The parts of a black hole.
var (
	Jet      = shared.Cyan
	Disc     = shared.Orange
	Steady   = shared.Red
	Photons  = shared.Yellow
	Leaking  = shared.Green // Hawking radiation
	Measured = shared.Red
)

// The galaxies on the map with the ring round the place tapped, the parts of a
// quasar and the orbit drawn on a black hole.
var (
	RedGalaxy = shared.Red
	Quasar    = shared.Purple
	Tapped    = shared.Blue
	Dust      = shared.Red
	HotDisc   = shared.Yellow
	Cloud     = shared.Green
	Path      = shared.Yellow
)

// The ages to come and a star going out, for the front page.
var (
	Shining = shared.Cyan   // while stars shine
	Embers  = shared.Orange // while only dead stars are left
	Holes   = shared.Black  // while only black holes are

	Cooling = []color.RGBA{shared.Yellow, shared.Orange, shared.Red, shared.Grey, shared.White}
)

// The Earth's shadows and the Moon in the full one.
var (
	PartShadow = color.RGBA{0xdd, 0xdd, 0xdd, 0xff}
	FullShadow = shared.Grey
	Covered    = shared.Red
)

// The hours of the night and the lights of the front page's sky.
var (
	NightHours = shared.Idle
	Overhead   = [4]color.RGBA{shared.Yellow, shared.Red, shared.Cyan, shared.Orange}
)

// wanderers are those that move among the stars, about as they look.
var wanderers = [sky.Bodies]color.RGBA{
	sky.Sun: shared.Yellow, sky.Moon: shared.White, sky.Mercury: shared.Idle, sky.Venus: shared.White, sky.Mars: shared.Red,
	sky.Jupiter: shared.Orange, sky.Saturn: shared.Yellow, sky.Uranus: shared.Cyan, sky.Neptune: shared.Blue,
}

// Wanderer is the colour of the Sun, the Moon or a planet on the sky.
func Wanderer(b sky.Body) color.RGBA { return wanderers[b] }

var classes = [stars.Classes]color.RGBA{
	stars.O: shared.Purple, stars.B: shared.Blue, stars.A: shared.Cyan, stars.F: shared.White, stars.G: shared.Yellow, stars.K: shared.Orange, stars.M: shared.Red,
}

// Class is a class's colour.
func Class(c stars.Class) color.RGBA { return classes[c] }

// Body is a planet's colour.
func Body(b planets.Body) color.RGBA { return bodies[b] }

var ways = [exoplanets.Ways]color.RGBA{
	exoplanets.Transit: shared.Cyan, exoplanets.RadialVelocity: shared.Red, exoplanets.Microlensing: shared.Green,
	exoplanets.Imaging: shared.Yellow, exoplanets.Other: shared.Purple,
}

// Way is the colour of a way of finding planets.
func Way(w exoplanets.Way) color.RGBA { return ways[w] }
