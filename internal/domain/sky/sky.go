// Package sky is the sky over a place on the Earth: how high the Sun, the Moon,
// the planets and the stars stand there and in which direction, when they rise
// and when they set.
package sky

import (
	"math"

	"inkcosmos/internal/domain/planets"
)

// Body is one that moves among the stars, in the order they are listed.
type Body int

const (
	Sun Body = iota
	Moon
	Mercury
	Venus
	Mars
	Jupiter
	Saturn
	Uranus
	Neptune
	Bodies
)

// wandering are the planets among them.
var wandering = [Bodies]planets.Body{
	Mercury: planets.Mercury, Venus: planets.Venus, Mars: planets.Mars, Jupiter: planets.Jupiter,
	Saturn: planets.Saturn, Uranus: planets.Uranus, Neptune: planets.Neptune,
}

func (b Body) String() string {
	switch b {
	case Sun:
		return "Sol"
	case Moon:
		return "Moon"
	}
	return wandering[b].String()
}

// Star is one drawn on the sky: Name is empty for one with none of its own, Seen
// its magnitude and Way the direction to it beside the Earth's equator of 2000.
type Star struct {
	Name string
	Seen float64
	Way  planets.Vec
}

// Faintest is the magnitude every star drawn is brighter than (FR-164).
const Faintest = 4.0

// Spot is a place on the Earth in degrees, north and east of 0.
type Spot struct{ Lat, Long float64 }

// At is where on the sky something is, in degrees: Height above the horizon and
// Round from north by way of east.
type At struct{ Height, Round float64 }

const (
	degree = math.Pi / 180
	turn   = 360.0

	// noon is that of 1 January 2000, from which the Earth's turning is counted,
	// in days after the first held; century is its hundred years.
	noon    = 36524.5
	century = 36525.0

	// earthHalf is half the Earth's width at the equator, in kilometres. A spot
	// is taken to be that far from its middle: the difference is under a 200th of
	// a degree for the Moon and none for the rest.
	earthHalf = 6378.137
)

// halves are half the widths of those seen as more than a point, in kilometres.
var halves = [Bodies]float64{Sun: 695700, Moon: 1737.4}

// Dome is the sky over a spot at a moment.
type Dome struct {
	system *planets.System
	days   float64
	// east, north and up are the ways at the spot, beside the equator of 2000.
	east, north, up planets.Vec
}

// Over is the sky so many days after the first held began in universal time.
func Over(system *planets.System, s Spot, days float64) Dome {
	// The Earth's turn as the IAU gave it in 1982, without its small terms.
	const at2000, each = 280.46061837, 360.98564736629
	since := days - noon
	sinLat, cosLat := math.Sincos(s.Lat * degree)
	sin, cos := math.Sincos(math.Mod(at2000+each*since+s.Long, turn) * degree)
	back := precession(since / century)
	return Dome{
		system: system, days: days,
		east:  back(planets.Vec{X: -sin, Y: cos}),
		north: back(planets.Vec{X: -sinLat * cos, Y: -sinLat * sin, Z: cosLat}),
		up:    back(planets.Vec{X: cosLat * cos, Y: cosLat * sin, Z: sinLat}),
	}
}

// precession turns a direction beside the equator so many centuries after 2000 to
// one beside the equator then, by the angles the IAU gave in 1976 without their
// small terms.
func precession(t float64) func(planets.Vec) planets.Vec {
	const second = degree / 3600
	zeta := (2306.2181*t + 0.30188*t*t) * second
	z := (2306.2181*t + 1.09468*t*t) * second
	theta := (2004.3109*t - 0.42665*t*t) * second
	about := func(a, b *float64, angle float64) {
		sin, cos := math.Sincos(angle)
		*a, *b = *a*cos+*b*sin, *b*cos-*a*sin
	}
	return func(v planets.Vec) planets.Vec {
		about(&v.X, &v.Y, z)
		about(&v.X, &v.Z, theta)
		about(&v.X, &v.Y, zeta)
		return v
	}
}

func dot(a, b planets.Vec) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

// long is v so many times as long.
func long(v planets.Vec, times float64) planets.Vec {
	return planets.Vec{X: v.X * times, Y: v.Y * times, Z: v.Z * times}
}

// unit is v's direction and how long v is.
func unit(v planets.Vec) (planets.Vec, float64) {
	far := v.To(planets.Vec{})
	return long(v, 1/far), far
}

// at is where on the sky a direction is.
func (d Dome) at(way planets.Vec) At {
	round := math.Atan2(dot(way, d.east), dot(way, d.north)) / degree
	return At{Height: math.Asin(min(1, max(-1, dot(way, d.up)))) / degree, Round: math.Mod(round+turn, turn)}
}

// Star is where a star is.
func (d Dome) Star(s Star) At { return d.at(s.Way) }

// toward is the direction to a body from the spot itself with how far it is.
func (d Dome) toward(b Body) (planets.Vec, float64) {
	var v planets.Vec
	switch b {
	case Sun:
		v = d.system.Sun(d.days)
	case Moon:
		v = d.system.Moon(d.days)
	default:
		v = d.system.Seen(wandering[b], d.days)
	}
	return unit(v.From(long(d.up, earthHalf)))
}

// Body is where a body's middle is, with no allowance for how the air bends its
// light.
func (d Dome) Body(b Body) At {
	way, _ := d.toward(b)
	return d.at(way)
}

// Lit is the part of the Moon's face in sunlight, 0 to 1; side is a point of the sky a
// little way from the Moon towards the Sun, the side that is lit.
func (d Dome) Lit() (part float64, side At) {
	const little = 0.02
	moon, _ := d.toward(Moon)
	sun, _ := d.toward(Sun)
	near, _ := unit(long(moon, 1-little).From(long(sun, -little)))
	return (1 - dot(moon, sun)) / 2, d.at(near)
}

// Span is a part of a day, each end a part of it from 0 to 1.
type Span struct{ From, To float64 }

// Day is when a body is up on a day: Up are the spans it is, Rises and Sets the
// moments it does, each a part of the day.
type Day struct {
	Up          []Span
	Rises, Sets []float64
}

// DayOf follows a body through a day that starts so many days after the first
// held and is so many days long (FR-165).
func DayOf(system *planets.System, s Spot, b Body, start, length float64) (day Day) {
	const (
		apart = 5.0 / (24 * 60) // days between two looks
		// bent is how far the air lifts what is seen on the horizon, in degrees.
		bent = 34.0 / 60
	)
	// clear is how high a body's upper edge is above the horizon seen.
	clear := func(along float64) float64 {
		d := Over(system, s, start+along*length)
		way, far := d.toward(b)
		return d.at(way).Height + math.Asin(halves[b]/far)/degree + bent
	}
	looks := int(math.Ceil(length / apart))
	last, from := clear(0), 0.0
	for i := 1; i <= looks; i++ {
		here := float64(i) / float64(looks)
		now := clear(here)
		if (now > 0) != (last > 0) {
			at := here - now/(now-last)/float64(looks)
			if now > 0 {
				day.Rises, from = append(day.Rises, at), at
			} else {
				day.Sets, day.Up = append(day.Sets, at), append(day.Up, Span{from, at})
			}
		}
		last = now
	}
	if last > 0 {
		day.Up = append(day.Up, Span{from, 1})
	}
	return day
}
