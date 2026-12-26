// Package gallery is the photographs the atlas has, of nebulae and of galaxies:
// what each is of, where that lies and what is said of it.
package gallery

import (
	"errors"
	"slices"

	"remarkablepro-common/domain/letters"

	"inkcosmos/internal/domain/passage"
)

// Sort is a kind of thing photographed: Short is its name on a button.
type Sort struct{ Name, Short string }

// The kinds of each gallery in the order of their buttons.
var (
	Nebulae = []Sort{
		{"Planetary nebula", "Planetary"}, {"Glowing cloud", "Glowing"}, {"Dark nebula", "Dark"}, {"Reflection nebula", "Reflection"}, {"Supernova remnant", "Remnants"},
	}
	Galaxies = []Sort{
		{"Spiral galaxy", "Spiral"}, {"Elliptical galaxy", "Elliptical"}, {"Lenticular galaxy", "Lenticular"}, {"Irregular galaxy", "Irregular"},
		{"Ring galaxy", "Ring"}, {"Colliding galaxies", "Colliding"}, {"Cluster of galaxies", "Clusters"},
	}
	// Centres are what is at the middle of galaxies, which has no gallery.
	Centres = []Sort{{"Quasar", "Quasars"}, {"Supermassive black hole", "Black holes"}}
)

// ErrKind is a word for no kind there is.
var ErrKind = errors.New("no such kind")

// Photograph is one of them. Key names its pictures and Kind is the name of a
// Sort; In is the constellation it lies in, Maker who made the picture and
// Licence what it may be passed on under.
type Photograph struct {
	Key, Name, Kind, In string
	passage.Passage
	Maker, Licence string
}

// Atlas is every photograph of a gallery, the best known first and the rest by
// name. Each is named by its place in it.
type Atlas struct {
	Sorts []Sort
	All   []Photograph
	// folded are their names and their articles' as a search reads them.
	folded []string
}

// New is an atlas of photographs in the order they are shown, each of one of the
// sorts.
func New(sorts []Sort, all []Photograph) (*Atlas, error) {
	a := &Atlas{Sorts: sorts, All: all}
	for _, p := range all {
		if !slices.ContainsFunc(sorts, func(s Sort) bool { return s.Name == p.Kind }) {
			return nil, ErrKind
		}
		a.folded = append(a.folded, letters.Fold(p.Name+" "+p.Article))
	}
	return a, nil
}

// Of are those of one kind, numbered from 1 among the sorts; 0 is all of them.
func (a *Atlas) Of(kind int) []int {
	var out []int
	for i, p := range a.All {
		if kind == 0 || p.Kind == a.Sorts[kind-1].Name {
			out = append(out, i)
		}
	}
	return out
}

// Keyed is the place of the one whose pictures have a key; -1 for none.
func (a *Atlas) Keyed(key string) int {
	return slices.IndexFunc(a.All, func(p Photograph) bool { return p.Key == key })
}

// Find are those with a word starting with typed in their name or their
// article's.
func (a *Atlas) Find(typed string) []int { return letters.Find(a.folded, typed) }

// Named is the place of the photograph of a name; false for none.
func (a *Atlas) Named(name string) (int, bool) {
	i := slices.IndexFunc(a.All, func(p Photograph) bool { return p.Name == name })
	return i, i >= 0
}
