// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/planets"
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
	planets.Jupiter: shared.Orange, planets.Saturn: shared.Yellow, planets.Uranus: shared.Cyan, planets.Neptune: shared.Purple,
}

// Body is a planet's colour.
func Body(b planets.Body) color.RGBA { return bodies[b] }

var ways = [exoplanets.Ways]color.RGBA{
	exoplanets.Transit: shared.Cyan, exoplanets.RadialVelocity: shared.Red, exoplanets.Microlensing: shared.Green,
	exoplanets.Imaging: shared.Yellow, exoplanets.Other: shared.Purple,
}

// Way is the colour of a way of finding planets.
func Way(w exoplanets.Way) color.RGBA { return ways[w] }
