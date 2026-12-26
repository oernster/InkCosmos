package application

import (
	"fmt"
	"slices"

	"inkcosmos/internal/domain/nebulae"
)

// NebulaeAt is where the nebulae stand: Kind is 0 for all of them, else one more
// than the kind chosen, From is one of those on the gallery's page and Nebula
// the one looked at, empty for none.
type NebulaeAt struct {
	Kind   int
	From   int
	Nebula string
}

// NebulaePage is the gallery (FR-110): the kinds to choose from and the nebulae
// of the one chosen, From being one of those to show.
type NebulaePage struct {
	Kinds []Choice
	Cells []Cell
	From  int
}

// Choice is a button of several of which one is On.
type Choice struct {
	Name string
	On   bool
}

// Cell is a nebula in the gallery: Key names its picture.
type Cell struct {
	At        int
	Key, Name string
}

// NebulaPage is one nebula (FR-111, FR-112): What says its kind and where it
// lies, Credit who made the picture and Turning which of the kind chosen it is.
type NebulaPage struct {
	Key, Name, What, Words, Credit string
	Turning
}

// allNebulae names the gallery with nothing left out and shortKinds the kinds
// on their buttons.
const allNebulae = "All"

var shortKinds = [nebulae.Kinds]string{
	nebulae.Planetary: "Planetary", nebulae.Glowing: "Glowing", nebulae.Dark: "Dark", nebulae.Reflection: "Reflection", nebulae.Remnant: "Remnants",
}

func (d *Desk) usableNebulae(n NebulaeAt) NebulaeAt {
	if n.Kind < 0 || n.Kind > int(nebulae.Kinds) {
		n.Kind = 0
	}
	of := d.ofKind(n.Kind)
	if n.From < 0 || n.From >= len(of) {
		n.From = 0
	}
	if i, ok := d.Atlas.Named(n.Nebula); !ok || !slices.Contains(of, i) {
		n.Nebula = ""
	}
	return n
}

// ofKind are the nebulae that a NebulaeAt's Kind lets through.
func (d *Desk) ofKind(kind int) []int {
	if kind == 0 {
		return d.Atlas.Everything()
	}
	return d.Atlas.Of(nebulae.Kind(kind - 1))
}

// Sort shows the nebulae of one kind alone, 0 for all of them.
func (d *Desk) Sort(kind int) {
	d.page.Nebulae = d.usableNebulae(NebulaeAt{Kind: kind})
}

// Nebulae is the gallery.
func (d *Desk) Nebulae() NebulaePage {
	at := d.page.Nebulae
	p := NebulaePage{From: at.From}
	for kind := range int(nebulae.Kinds) + 1 {
		name := allNebulae
		if kind > 0 {
			name = shortKinds[kind-1]
		}
		p.Kinds = append(p.Kinds, Choice{fmt.Sprintf("%s %d", name, len(d.ofKind(kind))), kind == at.Kind})
	}
	for _, i := range d.ofKind(at.Kind) {
		n := d.Atlas.All[i]
		p.Cells = append(p.Cells, Cell{At: i, Key: n.Key, Name: n.Name})
	}
	return p
}

// lookNebula opens a nebula, among all of them when it is not of the kind
// chosen.
func (d *Desk) lookNebula(i int) {
	at := &d.page.Nebulae
	if !slices.Contains(d.ofKind(at.Kind), i) {
		at.Kind = 0
	}
	at.Nebula, at.From = d.Atlas.All[i].Name, slices.Index(d.ofKind(at.Kind), i)
}

func (d *Desk) moveNebulae(n int) {
	at := d.page.Nebulae
	of := d.ofKind(at.Kind)
	if next := at.From + n; at.Nebula != "" && next >= 0 && next < len(of) {
		d.lookNebula(of[next])
	}
}

// Nebula is the nebula looked at; false when there is none.
func (d *Desk) Nebula() (NebulaPage, bool) {
	at := d.page.Nebulae
	i, ok := d.Atlas.Named(at.Nebula)
	if !ok {
		return NebulaPage{}, false
	}
	n, of := d.Atlas.All[i], len(d.ofKind(at.Kind))
	return NebulaPage{
		Key: n.Key, Name: n.Name, What: whatIs(n), Words: n.Text(), Credit: credited(n),
		Turning: turning(at.From, of),
	}, true
}

// credited is the credit under a nebula's picture.
func credited(n nebulae.Nebula) string { return fmt.Sprintf("Picture: %s, %s.", n.Maker, n.Licence) }

// whatIs says a nebula's kind and where it lies.
func whatIs(n nebulae.Nebula) string { return n.Kind.String() + " in " + n.In }

// findNebulae are the nebulae typed finds, each with its article's name when
// that is another (FR-113).
func (d *Desk) findNebulae(typed string) (rows []Row) {
	for _, i := range d.Atlas.Find(typed) {
		n := d.Atlas.All[i]
		under := whatIs(n)
		if n.Article != n.Name {
			under += ", " + n.Article
		}
		rows = append(rows, Row{At: i, Name: n.Name, Under: under})
	}
	return rows
}

// nameNebulae is what a bookmark of the nebulae shows.
func nameNebulae(at NebulaeAt) string {
	switch {
	case at.Nebula != "":
		return at.Nebula
	case at.Kind > 0:
		return "Only " + nebulae.Kind(at.Kind-1).String()
	}
	return "Every nebula"
}
