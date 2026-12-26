package stars

import (
	"errors"
	"slices"

	"inkcosmos/internal/domain/passage"
)

// Family is the stars of the catalogue that one kind is lit up by on the chart.
type Family int

const (
	Nobody Family = iota // the kind is not one a type tells
	Subgiants
	RedGiants
	BlueGiants
	RedSupergiants
	YellowSupergiants
	BlueSupergiants
	BeStars
	WhiteDwarfs
	Families
)

var families = [Families]string{
	Nobody: "", Subgiants: "Subgiants", RedGiants: "Red giants", BlueGiants: "Blue giants", RedSupergiants: "Red supergiants",
	YellowSupergiants: "Yellow supergiants", BlueSupergiants: "Blue supergiants", BeStars: "Be stars", WhiteDwarfs: "White dwarfs",
}

// ErrFamily is a word for no family.
var ErrFamily = errors.New("no such family of stars")

// MarshalText and UnmarshalText keep a family in a file as its words.
func (f Family) MarshalText() ([]byte, error) { return []byte(families[f]), nil }

func (f *Family) UnmarshalText(words []byte) error {
	i := slices.Index(families[:], string(words))
	if i < 0 {
		return ErrFamily
	}
	*f = Family(i)
	return nil
}

// sizes are the classes and the luminosity classes a family's types have.
var sizes = map[Family]struct {
	from, to Class
	of       []string
}{
	Subgiants: {O, M, []string{"IV"}}, RedGiants: {K, M, []string{"III"}}, BlueGiants: {O, B, []string{"II", "III"}},
	RedSupergiants: {K, M, []string{"I"}}, YellowSupergiants: {F, G, []string{"I"}}, BlueSupergiants: {O, B, []string{"I"}},
}

// in reports whether the star's type puts it in a family.
func (s Star) in(f Family) bool {
	switch f {
	case Nobody:
		return false
	case WhiteDwarfs:
		return s.dwarf()
	}
	c, _, after, ok := s.parts()
	if f == BeStars {
		return ok && c == B && emitting.MatchString(after)
	}
	want := sizes[f]
	return ok && c >= want.from && c <= want.to && slices.Contains(want.of, sized.FindString(after))
}

// Kind is one kind of star. Key names its drawing. Lit are those the chart shows
// it by; Picture is the nebula whose photograph shows it, Caption being what that
// is of. A kind with neither is drawn.
type Kind struct {
	Key, Name        string
	Lit              Family `json:",omitempty"`
	Picture, Caption string `json:",omitempty"`
	passage.Passage
}

// Group is kinds told on one page.
type Group struct {
	Name  string
	Kinds []Kind
}

// Part is a part of a black hole.
type Part struct {
	Name string
	passage.Passage
}

// Stage is one of a star's life. Picture is the nebula whose photograph shows
// it; See is the kind it is told as, if any.
type Stage struct {
	Key, Name    string
	Picture, See string `json:",omitempty"`
	passage.Passage
}

// Guide is every kind: the classes of the main sequence, the hottest first, the
// groups of the others, the parts of a black hole and the stages of a star's
// life, in rows of Across.
type Guide struct {
	Main   []Kind
	Groups []Group
	Hole   []Part
	Story  []Stage
}

// Across is how many stages of a star's life follow one another in a row.
const Across = 3

// BlackHole is the key of the kind whose parts are told one by one.
const BlackHole = "black-hole"

// Group is the place of the group of a name; -1 for none.
func (g Guide) Group(name string) int {
	return slices.IndexFunc(g.Groups, func(of Group) bool { return of.Name == name })
}

// Find is the group and the place in it of the kind of a key; false for none.
func (g Guide) Find(key string) (group, place int, ok bool) {
	for i, of := range g.Groups {
		if j := Place(of.Kinds, key); j >= 0 {
			return i, j, true
		}
	}
	return 0, 0, false
}

// Place is that of the kind of a key among some; -1 for none.
func Place(among []Kind, key string) int {
	return slices.IndexFunc(among, func(k Kind) bool { return k.Key == key })
}

// Passages are everything the guide says by what each is of.
func (g Guide) Passages() map[string]passage.Passage {
	out := map[string]passage.Passage{}
	for _, k := range g.Main {
		out[k.Name] = k.Passage
	}
	for _, of := range g.Groups {
		for _, k := range of.Kinds {
			out[k.Name] = k.Passage
		}
	}
	for _, p := range g.Hole {
		out["Black hole: "+p.Name] = p.Passage
	}
	for _, s := range g.Story {
		out["Stage: "+s.Name] = s.Passage
	}
	return out
}
