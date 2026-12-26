// Package testkit holds what the atlas's tests share: a made-up Solar System,
// made-up planets of made-up stars and made-up words. Only test files may
// import it; the structural guard refuses it anywhere else.
package testkit

import (
	"fmt"
	"image"
	"math"
	"sync"
	"time"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
)

// Now is the tablet's clock in the tests.
func Now() time.Time { return time.Date(2026, time.December, 25, 9, 0, 0, 0, time.UTC) }

// circles are how far each made-up planet is from the Sun in AU and how many
// days it takes to go round: near enough the real ones to be drawn as they are.
var circles = [planets.Bodies]struct{ far, days float64 }{
	{0.4, 88}, {0.7, 225}, {1, 365.2425}, {1.5, 687}, {5, 4333}, {9.5, 10759}, {19, 30688}, {30, 60182}, {39.5, 90560},
}

// system is the made-up planets, each going round in a circle level with the
// Earth's orbit from the same line on the first day held, as the Moon goes round it.
// The line is where the Earth itself is on a 1 January, so the seasons are the real
// ones.
var system = sync.OnceValue(func() *planets.System {
	const (
		terms = 13
		step  = 20
		parts = 4 // pieces of curve for each turn
		tilt  = 23.4393 * math.Pi / 180

		month   = 27.32  // days the Moon takes to go round
		moonOff = 384400 // km
		first   = 100.4 * math.Pi / 180
	)
	days := planets.Date{Year: planets.LastYear + 1, Month: 1, Day: 2}.Days()
	var series [planets.Bodies]planets.Series
	for b := range series {
		c := circles[b]
		series[b], _ = planets.Fit(days, planets.Series{Days: math.Ceil(c.days / parts), Step: step, Terms: terms}, func(day float64) (planets.Vec, error) {
			sin, cos := math.Sincos(first + 2*math.Pi*day/c.days)
			r := c.far * planets.AU
			return planets.Vec{X: r * cos, Y: r * sin * math.Cos(tilt), Z: r * sin * math.Sin(tilt)}, nil
		})
	}
	moon, _ := planets.Fit(days, planets.Series{Days: math.Ceil(month / parts), Step: step, Terms: terms}, func(day float64) (planets.Vec, error) {
		sin, cos := math.Sincos(first + 2*math.Pi*day/month)
		return planets.Vec{X: moonOff * cos, Y: moonOff * sin * math.Cos(tilt), Z: moonOff * sin * math.Sin(tilt)}, nil
	})
	return planets.NewSystem(series, moon)
})

// The planets of the made-up catalogue that tests look at by name.
const (
	Near     = "Ash b"
	Limited  = "Birch b"
	Disputed = "Cedar c"
	Bare     = "Dogwood b"
	Long     = "ELM-2004-BLG-10203 Lb B"
)

func exactly(v float64) exoplanets.Measure { return exoplanets.Measure{Known: true, Value: v} }

func within(v, up, down float64) exoplanets.Measure {
	return exoplanets.Measure{Known: true, Value: v, Up: up, Down: down}
}

// Planets are the made-up planets of other stars, found from 2001 to 2005 with
// none in 2003.
func Planets() []exoplanets.Planet {
	return []exoplanets.Planet{
		{
			Name: Near, Star: "Ash", Year: 2001, Way: exoplanets.Transit, Method: "Transit", Orbit: 0.02,
			Width: within(1.2, 0.1, 0.2), Mass: exactly(1.5), Period: within(0.5, 0.01, 0.01), Distance: exactly(4),
			MassFrom: exoplanets.Least,
		},
		{
			Name: "Ash c", Star: "Ash", Year: 2001, Way: exoplanets.RadialVelocity, Method: "Radial Velocity", Orbit: 0.1,
			Width: exactly(3), Mass: within(8, 1, 1), Period: exactly(12), Distance: exactly(4),
			WidthFrom: exoplanets.Estimated, MassFrom: exoplanets.Least,
		},
		{Name: "Ash d", Star: "Ash", Year: 2004, Way: exoplanets.Transit, Method: "Transit", Period: exactly(40), Distance: exactly(4)},
		{
			Name: Limited, Star: "Birch", Year: 2002, Way: exoplanets.Imaging, Method: "Imaging", Orbit: 40,
			Width: exoplanets.Measure{Known: true, Value: 13, Bound: exoplanets.AtMost}, Mass: exoplanets.Measure{Known: true, Value: 900, Bound: exoplanets.AtLeast},
			Period: exactly(120000), Distance: exactly(60),
		},
		{
			Name: "Cedar b", Star: "Cedar", Year: 2002, Way: exoplanets.Microlensing, Method: "Microlensing", Orbit: 2,
			Width: exactly(11), Mass: exactly(300), Period: exactly(1500), Distance: exactly(2000), WidthFrom: exoplanets.Estimated,
		},
		{
			Name: Disputed, Star: "Cedar", Year: 2004, Way: exoplanets.RadialVelocity, Method: "Radial Velocity", Disputed: true, Orbit: 0.5,
			Width: exactly(2), Mass: exactly(5), Period: exactly(130), Distance: exactly(2000), MassFrom: exoplanets.Estimated,
		},
		{Name: Bare, Star: "Dogwood", Year: 2005, Way: exoplanets.Other, Method: "Pulsar Timing"},
		{
			Name: Long, Star: "ELM-2004-BLG-10203 L", Year: 2005, Way: exoplanets.Microlensing, Method: "Microlensing", Orbit: 3,
			Width: exactly(14), Mass: exactly(1200), Period: within(2500, 0.001, 0.001), Distance: exactly(7000),
		},
	}
}

// The made-up nebulae that tests look at by name: Kettle is the first of all and
// the first of the dark ones, Lantern the second of those.
const (
	Kettle  = "Kettle Nebula"
	Lantern = "Lantern Nebula"
)

// Clouds are the made-up nebulae: more than a page of the gallery holds.
func Clouds() []gallery.Photograph {
	const more = 14
	all := []gallery.Photograph{pictured(Kettle, "Dark nebula"), pictured("Teapot Nebula", "Planetary nebula"), pictured(Lantern, "Dark nebula")}
	for i := range more {
		all = append(all, pictured(fmt.Sprintf("Cloud %d", i+1), "Glowing cloud"))
	}
	return all
}

func pictured(name, kind string) gallery.Photograph {
	return gallery.Photograph{Key: name, Name: name, Kind: kind, In: "Orion", Passage: text(name), Maker: "Somebody", Licence: "CC BY 4.0"}
}

// The made-up galaxies that tests look at by name: Whorl is the first of all and
// of the spirals, Hoop the one ring; Beacon is the first quasar and Pit the first
// great black hole.
const (
	Whorl  = "Whorl Galaxy"
	Hoop   = "Hoop Galaxy"
	Beacon = "Beacon"
	Pit    = "Pit"
)

// Spirals are the made-up galaxies: more than a page of the gallery holds.
func Spirals() []gallery.Photograph {
	const more = 14
	all := []gallery.Photograph{pictured(Whorl, "Spiral galaxy"), pictured(Hoop, "Ring galaxy")}
	for i := range more {
		all = append(all, pictured(fmt.Sprintf("Swirl %d", i+1), "Spiral galaxy"))
	}
	return all
}

// Middles are the made-up quasars and black holes.
func Middles() []gallery.Photograph {
	const quasar, hole = "Quasar", "Supermassive black hole"
	return []gallery.Photograph{pictured(Beacon, quasar), pictured("Second Beacon", quasar), pictured(Pit, hole), pictured("Second Pit", hole)}
}

// Surveyed is the made-up survey: rows of galaxies across each strip, with bright
// red ones and quasars in the further one alone.
func Surveyed() galaxies.Survey {
	const across, out, nearest, further = 40, 10, 0.02, 0.15
	s := galaxies.Survey{Measured: 12345, Strips: make([][]galaxies.Dot, len(galaxies.Strips)), Thanks: "With thanks to those who measured them."}
	for i := range s.Strips {
		for a := range across {
			for o := range out {
				dot := galaxies.Dot{Turn: galaxies.Half * (2*float64(a)/across - 1), Redshift: nearest * float64(o+1)}
				if i > 0 {
					dot.Redshift, dot.Sort = further*float64(o+1), galaxies.Sort(o%int(galaxies.Sorts))
				}
				s.Strips[i] = append(s.Strips[i], dot)
			}
		}
	}
	return s
}

// atlas is a gallery of photographs that are all of its sorts.
func atlas(sorts []gallery.Sort, all []gallery.Photograph) *gallery.Atlas {
	a, err := gallery.New(sorts, all)
	if err != nil {
		panic(err)
	}
	return a
}

// Picture is a made-up picture for any key.
func Picture(string, bool) (image.Image, error) { return image.NewGray(image.Rect(0, 0, 40, 30)), nil }

// Text is what is said of a thing in the made-up book: two sentences of about
// the length of the real ones.
func text(of string) passage.Passage {
	return passage.Passage{Article: of + " (made up)", Revision: 1, Sentences: []string{
		"This is a sentence about " + of + " that nobody wrote anywhere else, made as long as such sentences are.",
		"A second one follows it, so that the page has as much to hold as it will have with the real words of an article.",
	}}
}

// Sources are the made-up universe. Its model is the real one, which holds no
// one's data.
func Sources() application.Sources {
	s := application.Sources{
		Model: cosmos.New(), System: system(), Catalogue: exoplanets.New(Planets()), Nebulae: atlas(gallery.Nebulae, Clouds()), Galaxies: atlas(gallery.Galaxies, Spirals()),
		Centres: atlas(gallery.Centres, Middles()), Survey: Surveyed(), Stars: stars.New(Suns()), Guide: Guide(), Tracks: Lives(), Shadows: eclipses.New(Shadows()), Cities: cities.New(Towns()), Night: Night(),
	}
	s.Catalogue.Dated = "1 January 2006"
	s.Book.Events, s.Book.Planets = map[string]passage.Passage{}, map[string]passage.Passage{}
	for _, e := range s.Model.Events() {
		s.Book.Events[e.Key] = text(e.Name)
	}
	for b := range planets.Bodies {
		s.Book.Planets[b.String()] = text(b.String())
	}
	s.Book.Planets[application.PairName] = text(application.PairName)
	s.Book.Sky = map[string]passage.Passage{}
	for _, b := range []sky.Body{sky.Sun, sky.Moon} {
		s.Book.Sky[b.String()] = text(b.String())
	}
	s.Book.Ahead = map[string]passage.Passage{}
	for _, e := range cosmos.Comings() {
		s.Book.Ahead[e.Key] = text(e.Name)
	}
	s.Book.Lives = map[string]passage.Passage{}
	for _, key := range application.ToldLives {
		s.Book.Lives[key] = text(key)
	}
	s.Book.Galaxies = map[string]passage.Passage{}
	for _, key := range application.ToldGalaxies {
		s.Book.Galaxies[key] = text(key)
	}
	s.Book.Stars = map[string]passage.Passage{Frost: text(Frost)}
	return s
}

// Kept is a store in memory that can be made to fail.
type Kept struct {
	State application.State
	Err   error
}

func (k *Kept) Read() (application.State, error) { return k.State, k.Err }

func (k *Kept) Write(s application.State) error {
	if k.Err == nil {
		k.State = s
	}
	return k.Err
}
