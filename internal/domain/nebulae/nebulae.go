// Package nebulae is the nebulae the atlas has photographs of: what each is,
// where it lies and what is said of it.
package nebulae

import (
	"errors"
	"slices"

	"remarkablepro-common/domain/letters"

	"inkcosmos/internal/domain/passage"
)

// Kind is what sort of nebula one is.
type Kind int

const (
	Planetary Kind = iota
	Glowing
	Dark
	Reflection
	Remnant
	Kinds
)

var names = [Kinds]string{
	Planetary: "Planetary nebula", Glowing: "Glowing cloud", Dark: "Dark nebula", Reflection: "Reflection nebula", Remnant: "Supernova remnant",
}

func (k Kind) String() string { return names[k] }

// ErrKind is a word for no kind of nebula.
var ErrKind = errors.New("no such kind of nebula")

// MarshalText and UnmarshalText keep a kind in a file as its word.
func (k Kind) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

func (k *Kind) UnmarshalText(word []byte) error {
	i := slices.Index(names[:], string(word))
	if i < 0 {
		return ErrKind
	}
	*k = Kind(i)
	return nil
}

// Nebula is one of them. Key names its pictures; In is the constellation it lies
// in, Maker who made the picture and Licence what it may be passed on under.
type Nebula struct {
	Key, Name string
	Kind      Kind
	In        string
	passage.Passage
	Maker, Licence string
}

// Atlas is every nebula, the best known first and the rest by name. Each is
// named by its place in it.
type Atlas struct {
	All []Nebula
	// folded are their names and their articles' as a search reads them.
	folded []string
}

// New is an atlas of nebulae in the order they are shown.
func New(all []Nebula) *Atlas {
	a := &Atlas{All: all}
	for _, n := range all {
		a.folded = append(a.folded, letters.Fold(n.Name+" "+n.Article))
	}
	return a
}

// Of are those of one kind.
func (a *Atlas) Of(k Kind) []int {
	var out []int
	for i, n := range a.All {
		if n.Kind == k {
			out = append(out, i)
		}
	}
	return out
}

// Keyed is the place of the one whose pictures have a key; -1 for none.
func (a *Atlas) Keyed(key string) int {
	return slices.IndexFunc(a.All, func(n Nebula) bool { return n.Key == key })
}

// Everything are all of them.
func (a *Atlas) Everything() []int {
	out := make([]int, len(a.All))
	for i := range out {
		out[i] = i
	}
	return out
}

// Find are those with a word starting with typed in their name or their
// article's.
func (a *Atlas) Find(typed string) []int { return letters.Find(a.folded, typed) }

// Named is the place of the nebula of a name; false for none.
func (a *Atlas) Named(name string) (int, bool) {
	i := slices.IndexFunc(a.All, func(n Nebula) bool { return n.Name == name })
	return i, i >= 0
}
