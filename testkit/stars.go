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

// Suns are the made-up stars, those that seem brightest first. Of the last the
// type says nothing.
func Suns() []stars.Star {
	return []stars.Star{
		{Name: Ember, Type: "K2III", Away: 36, Light: 170},
		{Name: "Forge", Type: "B2IVe", Away: 500, Light: 4000},
		{Name: "Coal", Type: "M3III", Away: 70, Light: 300},
		{Name: "Sand", Type: "G2V", Away: 30, Light: 1.1},
		{Name: "Hail", Type: "DA8", Away: 40, Light: 0.0002},
		{Name: Frost, Type: "DA2", Away: 9, Light: 0.002},
		{Name: "Fog", Type: "", Away: 60, Light: 0.01},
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
