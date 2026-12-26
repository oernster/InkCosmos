package application

import (
	"fmt"
	"slices"
	"strings"

	"inkcosmos/internal/domain/gallery"
)

// GalleryAt is where a gallery stands: Kind is 0 for all kinds, else the chosen
// one's number, From is one of those on the gallery's page and Photograph the one
// looked at, empty for none. It is kept under the name it had when the nebulae
// alone had a gallery.
type GalleryAt struct {
	Kind       int
	From       int
	Photograph string `json:"Nebula"`
}

// GalleryPage is a gallery (FR-110, FR-123): the kinds to choose from and the
// photographs of the one chosen, From being one of those to show. Views are the
// other pages of its subject, if it has any.
type GalleryPage struct {
	Subject Subject
	Views   []Choice
	Kinds   []Choice
	Cells   []Cell
	From    int
}

// Choice is a button of several of which one is On.
type Choice struct {
	Name string
	On   bool
}

// Cell is a photograph in the gallery: Key names its picture.
type Cell struct {
	At        int
	Key, Name string
}

// PhotographPage is one photograph (FR-111, FR-112, FR-124): What says the kind
// of thing it is of and where that lies, Credit who made the picture and Turning
// which of the kind chosen it is.
type PhotographPage struct {
	Subject                        Subject
	Key, Name, What, Words, Credit string
	// Whole says that the picture is not to be cut to fill its place; All names
	// where it was opened from.
	Whole bool
	All   string
	Turning
}

// allKinds names the button that leaves nothing out.
const allKinds = "All"

// gallery is the gallery of the page showing and where it stands: that of what is
// at the centre of galaxies beside a quasar's drawing and the black holes'.
func (d *Desk) gallery() (*GalleryAt, *gallery.Atlas) {
	g := &d.page.Galaxies
	switch {
	case d.page.Subject != Galaxies:
		return &d.page.Nebulae, d.Sources.Nebulae
	case g.View.centres() > 0:
		return &g.Centres, d.Sources.Centres
	}
	return &g.Gallery, d.Sources.Galaxies
}

func usableGallery(at GalleryAt, of *gallery.Atlas) GalleryAt {
	if at.Kind < 0 || at.Kind > len(of.Sorts) {
		at.Kind = 0
	}
	among := of.Of(at.Kind)
	if at.From < 0 || at.From >= len(among) {
		at.From = 0
	}
	if i, ok := of.Named(at.Photograph); !ok || !slices.Contains(among, i) {
		at.Photograph = ""
	}
	return at
}

// Sort shows the photographs of one kind alone, 0 for all of them.
func (d *Desk) Sort(kind int) {
	at, of := d.gallery()
	*at = usableGallery(GalleryAt{Kind: kind}, of)
}

// Gallery is the gallery of the subject showing.
func (d *Desk) Gallery() GalleryPage {
	at, of := d.gallery()
	p := GalleryPage{Subject: d.page.Subject, From: at.From}
	if p.Subject == Galaxies {
		p.Views = d.galaxiesViews()
	}
	for kind := range len(of.Sorts) + 1 {
		name := allKinds
		if kind > 0 {
			name = of.Sorts[kind-1].Short
		}
		if len(p.Views) == 0 { // else there is no room for the count, which the foot has
			name = fmt.Sprintf("%s %d", name, len(of.Of(kind)))
		}
		p.Kinds = append(p.Kinds, Choice{name, kind == at.Kind})
	}
	for _, i := range of.Of(at.Kind) {
		p.Cells = append(p.Cells, Cell{At: i, Key: of.All[i].Key, Name: of.All[i].Name})
	}
	return p
}

// lookPhotograph opens a photograph, among all of them when it is not of the kind
// chosen.
func (d *Desk) lookPhotograph(i int) {
	at, of := d.gallery()
	if !slices.Contains(of.Of(at.Kind), i) {
		at.Kind = 0
	}
	at.Photograph, at.From = of.All[i].Name, slices.Index(of.Of(at.Kind), i)
}

func (d *Desk) moveGallery(n int) {
	at, of := d.gallery()
	among := of.Of(at.Kind)
	if next := at.From + n; at.Photograph != "" && next >= 0 && next < len(among) {
		d.lookPhotograph(among[next])
	}
}

// photograph is the one looked at; false when there is none.
func (d *Desk) photograph() (gallery.Photograph, bool) {
	at, of := d.gallery()
	i, ok := of.Named(at.Photograph)
	if !ok {
		return gallery.Photograph{}, false
	}
	return of.All[i], true
}

// Photograph is the page of the photograph looked at; false when there is none.
func (d *Desk) Photograph() (PhotographPage, bool) {
	p, ok := d.photograph()
	if !ok {
		return PhotographPage{}, false
	}
	at, of := d.gallery()
	page := PhotographPage{
		Subject: d.page.Subject, Key: p.Key, Name: p.Name, What: whatIs(p), Words: p.Text(), Credit: credited(p),
		All: "All " + strings.ToLower(d.page.Subject.String()), Turning: turning(at.From, len(of.Of(at.Kind))),
	}
	if of == d.Sources.Centres {
		page.Whole, page.All = true, galaxyPages[d.page.Galaxies.View]
	}
	return page, true
}

// credited is the credit under a picture.
func credited(p gallery.Photograph) string {
	return fmt.Sprintf("Picture: %s, %s.", p.Maker, p.Licence)
}

// whatIs says the kind of thing photographed and where it lies.
func whatIs(p gallery.Photograph) string { return p.Kind + " in " + p.In }

// findPhotographs are the photographs typed finds, each with its article's name
// when that is another (FR-113).
func (d *Desk) findPhotographs(typed string) (rows []Row) {
	_, of := d.gallery()
	for _, i := range of.Find(typed) {
		p := of.All[i]
		under := whatIs(p)
		if p.Article != p.Name {
			under += ", " + p.Article
		}
		rows = append(rows, Row{At: i, Name: p.Name, Under: under})
	}
	return rows
}

// nameGallery is what a bookmark of a gallery shows; every is what it calls all
// of its photographs.
func nameGallery(at GalleryAt, of *gallery.Atlas, every string) string {
	switch {
	case at.Photograph != "":
		return at.Photograph
	case at.Kind > 0:
		return "Only " + of.Sorts[at.Kind-1].Name
	}
	return every
}
