package testkit

import (
	"strings"

	"inkcosmos/internal/domain/stars"
)

// The made-up stars that tests look at by name.
const (
	Ember = "Ember" // a red giant, the one that seems brightest
	Frost = "Frost" // the nearest white dwarf
)

// Suns are the made-up stars, those that seem brightest first. Of Fog and Drift
// the type says nothing; nor has either a speed listed. Spark is beside Frost.
func Suns() []stars.Star {
	at := func(toMiddle, onward float64) stars.Motion {
		return stars.Motion{At: stars.Vec{toMiddle, onward}, Known: true}
	}
	still := func(toMiddle, onward float64) stars.Motion {
		m := at(toMiddle, onward)
		m.Known = false
		return m
	}
	frost := at(9, 0)
	frost.Way = stars.Vec{0, 0.003} // light years a year
	return []stars.Star{
		{Name: Ember, Type: "K2III", Away: 36, Light: 170, Seen: -2, Motion: at(36, 0)},
		{Name: "Forge", Type: "B2IVe", Away: 500, Light: 4000, Seen: -1.5},
		{Name: "Coal", Type: "M3III", Away: 70, Light: 300, Seen: -1, Motion: at(0, 70)},
		{Name: "Sand", Type: "G2V", Away: 30, Light: 1.1, Seen: -0.9, Motion: at(-18, 24)},
		{Name: "Hail", Type: "DA8", Away: 40, Light: 0.0002, Seen: -0.8, Motion: at(0, -40)},
		{Name: Frost, Also: "Other Frost", Type: "DA2", Away: 9, Light: 0.002, Seen: -0.5, Motion: frost},
		{Name: "Fog", Type: "", Away: 60, Light: 0.01, Seen: 1, Motion: still(-60, 0)},
		{Name: "Spark", Type: "M5V", Away: 9, Light: 0.003, Seen: 2, Motion: at(9, 0.5)},
		{Name: "Drift", Type: "", Away: 12, Light: 0.2, Seen: 3, Motion: still(0, -12)},
	}
}

// Guide is a made-up guide with one kind shown each way there is.
func Guide() (g stars.Guide) {
	kind := func(key, name string) stars.Kind { return stars.Kind{Key: key, Name: name, Passage: text(name)} }
	lit := func(key, name string, by stars.Family) stars.Kind {
		k := kind(key, name)
		k.Lit = by
		return k
	}
	for _, c := range stars.AllClasses() {
		g.Main = append(g.Main, kind(strings.ToLower(c.String()), c.String()+" stars"))
	}
	photographed := kind("wolf-rayet", "Windy star")
	photographed.Picture, photographed.Caption = Kettle, "A star in its cloud."
	g.Groups = []stars.Group{
		{Name: "Large ones", Kinds: []stars.Kind{lit("red-giant", "Red giant", stars.RedGiants), lit("blue-supergiant", "Blue supergiant", stars.BlueSupergiants)}},
		{Name: "Last ones", Kinds: []stars.Kind{
			lit("white-dwarf", "White dwarf", stars.WhiteDwarfs), photographed, kind("pulsar", "Pulsar"), kind(stars.BlackHole, "Black hole"),
		}},
	}
	g.Hole = []stars.Part{{Name: "Horizon", Passage: text("Horizon")}, {Name: "Disc", Passage: text("Disc")}}
	stage := func(key, name, picture, see string) {
		g.Story = append(g.Story, stars.Stage{Key: key, Name: name, Picture: picture, See: see, Passage: text(name + " stage")})
	}
	stage("cloud", "Cloud", Kettle, "")
	stage("protostar", "Protostar", "", "")
	stage("main", "Main sequence", "", "g")
	stage("red-giant", "Red giant", "", "red-giant")
	stage("planetary", "Shell", Lantern, "")
	stage("white-dwarf", "White dwarf", "", "white-dwarf")
	return g
}
