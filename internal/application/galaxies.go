package application

import (
	"fmt"
	"math"

	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/passage"
)

// GalaxiesView is a page of the galaxies.
type GalaxiesView int

const (
	GalaxyMap GalaxiesView = iota
	GalaxyPhotographs
	QuasarParts
	GreatHoles
	galaxiesViews
)

var galaxyPages = [galaxiesViews]string{"Map", "Photographs", "Quasars", "Black holes"}

// galaxyKinds are the words for what kind of figure each shows (FR-002).
var galaxyKinds = [galaxiesViews]string{"Catalogue", "Photographs", "Modelled", "Calculated"}

// Kind is what kind of figure a page of the galaxies shows.
func (v GalaxiesView) Kind() string { return galaxyKinds[v] }

// GalaxiesAt is where the galaxies stand: Far is the strip's place among those
// offered, Away how far off and Turn in which direction the reader tapped it.
// Centres is where the pictures of quasars and black holes stand.
type GalaxiesAt struct {
	View             GalaxiesView
	Far              int
	Away, Turn       float64
	Gallery, Centres GalleryAt
}

// tapped are where each strip is told of before the reader taps it, by redshift
// and direction.
var tapped = []struct{ redshift, turn float64 }{{0.1, -0.2}, {1.5, 0.12}}

// What the pages of the galaxies say.
const (
	mapArticle  = "Galaxy filament"
	tappedTitle = "Where you tapped"
	tapTheMap   = "Tap anywhere on the map to be told how far it is and when its light left."
	mapDrawn    = "%s drawn of %s measured: a strip of the sky %v degrees thick."
	mapIsNot    = "Each distance is seen at its own time. Empty edges were not measured."
	// MapScale says what the map's distances are, EarthName what is at its point.
	MapScale  = "distances in light years, today"
	EarthName = "Earth"

	quasarTitle = "Quasar"
	quasarNote  = "The parts of a quasar: a drawing, not to scale. The black hole is in the middle."
	firstQuasar = "3C 273, the first found"
	holesTitle  = "Supermassive black hole"
	holesNote   = "Event horizons, to scale, for black holes that do not spin."
	// OrbitName is Neptune's path beside the black holes, OrbitScale how it is
	// drawn and HoleTooSmall and HoleWithin what is said of ours.
	OrbitName    = "Neptune's path round the Sun,"
	OrbitScale   = "at the same scale"
	HoleTooSmall = "too small to see here:"
	HoleWithin   = "less than Mercury's path"

	// The pages told in the words of an article (Book.Galaxies).
	QuasarTold = "quasar"
	HolesTold  = "black hole"
)

// ToldGalaxies are the keys of the words the pages of the galaxies need.
var ToldGalaxies = []string{QuasarTold, HolesTold}

// QuasarParts are the parts of a quasar drawn, each with what is said beside it
// (FR-125).
var quasarParts = [QuasarNames]Fact{
	QuasarJet:    {Name: "Jet", Under: "in some quasars"},
	QuasarClouds: {Name: "Clouds of gas", Under: "fast and glowing"},
	QuasarDust:   {Name: "Ring of dust", Under: "hides the middle from the side"},
	QuasarDisc:   {Name: "Hot disc", Under: "gives most of the light"},
}

// The places of a quasar's parts among those named.
const (
	QuasarJet = iota
	QuasarClouds
	QuasarDust
	QuasarDisc
	QuasarNames
)

// 3C 273 as its article gives it: light years away and the mass of its black hole
// in Suns.
const (
	quasarAway = 2.4 * billion
	quasarMass = 900 * million
)

// MapPage is a strip of the sky with everything measured in it (FR-120).
type MapPage struct {
	Views, Reaches []Choice
	Rings          []MapRing
	Dots           []MapDot
	// Sorts are those on the map, for its key.
	Sorts []galaxies.Sort
	// Tapped is where the reader tapped, told of by Facts (FR-121).
	Tapped MapDot
	Title  string
	Facts  []Fact
	// Hint says what a tap does; Note how much is drawn and what is not (FR-122).
	Hint, Note string
}

// MapRing is a distance marked on the map, in parts of its reach.
type MapRing struct {
	Part float64
	Name string
}

// MapDot is something on the map. Turn is how far right of the middle it is, in
// radians; Part is how far out it is, in parts of the map's reach.
type MapDot struct {
	Turn, Part float64
	Sort       galaxies.Sort
}

// QuasarPage is the drawing of a quasar with its photographs (FR-125).
type QuasarPage struct {
	Views       []Choice
	Parts       [QuasarNames]Fact
	Note        string
	Title       string
	Words       string
	First       string
	Facts       []Fact
	Photographs []Cell
}

// HolesPage is the great black holes to one scale (FR-126): Sizes are their radii
// and Orbit Neptune's, in parts of the greatest's.
type HolesPage struct {
	Views       []Choice
	Sizes       []HoleSize
	Orbit       float64
	Note        string
	Title       string
	Words       string
	Facts       []Fact
	Photographs []Cell
}

// HoleSize is a black hole's name with its radius.
type HoleSize struct {
	Name string
	Part float64
}

func (d *Desk) usableGalaxies(g GalaxiesAt) GalaxiesAt {
	if g.View < 0 || g.View >= galaxiesViews {
		g.View = GalaxyMap
	}
	if g.Far < 0 || g.Far >= len(galaxies.Strips) {
		g.Far = 0
	}
	if !on(g.Far, g.Away, g.Turn) {
		at := tapped[g.Far]
		g.Away, g.Turn = d.Model.Away(at.redshift), at.turn
	}
	g.Gallery = usableGallery(g.Gallery, d.Sources.Galaxies)
	g.Centres.Kind = g.View.centres()
	g.Centres = usableGallery(g.Centres, d.Sources.Centres)
	return g
}

// on reports whether a place is on a strip's map.
func on(far int, away, turn float64) bool {
	return away > 0 && away <= galaxies.Strips[far].Out && math.Abs(turn) <= galaxies.Half
}

// centres is the kind of picture a page has among those of the centres; 0 for
// none.
func (v GalaxiesView) centres() int { return max(0, int(v-GalaxyPhotographs)) }

// alone is g with nothing of the pages not showing.
func (g GalaxiesAt) alone() GalaxiesAt {
	one := GalaxiesAt{View: g.View}
	switch g.View {
	case GalaxyMap:
		one.Far, one.Away, one.Turn = g.Far, g.Away, g.Turn
	case GalaxyPhotographs:
		one.Gallery = g.Gallery
	default:
		one.Centres = g.Centres
	}
	return one
}

// viewGalaxies chooses a page of the galaxies.
func (d *Desk) viewGalaxies(v GalaxiesView) {
	g := &d.page.Galaxies
	g.View, g.Centres = v, GalleryAt{Kind: v.centres()}
}

// GalaxiesView is the page of the galaxies showing.
func (d *Desk) GalaxiesView() GalaxiesView { return d.page.Galaxies.View }

func (d *Desk) galaxiesViews() []Choice {
	out := make([]Choice, galaxiesViews)
	for v := range galaxiesViews {
		out[v] = Choice{galaxyPages[v], v == d.page.Galaxies.View}
	}
	return out
}

// Tap tells of a place on the map, so far right of its middle in radians and out
// in parts of its reach; one off the map changes nothing (FR-121).
func (d *Desk) Tap(turn, part float64) {
	g := &d.page.Galaxies
	if away := part * galaxies.Strips[g.Far].Out; on(g.Far, away, turn) {
		g.Away, g.Turn = away, turn
	}
}

// reachGalaxies shows another strip, told of where it is first.
func (d *Desk) reachGalaxies(i int) {
	g := &d.page.Galaxies
	g.Far, g.Away = i, 0
	*g = d.usableGalaxies(*g)
}

// galaxyDots are those of a strip where the map has them, worked out the first time.
func (d *Desk) galaxyDots(far int) []MapDot {
	if d.strips[far] == nil {
		out := galaxies.Strips[far].Out
		for _, dot := range d.Survey.Strips[far] {
			d.strips[far] = append(d.strips[far], MapDot{dot.Turn, d.Model.Away(dot.Redshift) / out, dot.Sort})
		}
	}
	return d.strips[far]
}

// GalaxyMap is the map as it stands.
func (d *Desk) GalaxyMap() MapPage {
	g := d.page.Galaxies
	strip := galaxies.Strips[g.Far]
	p := MapPage{
		Views: d.galaxiesViews(), Dots: d.galaxyDots(g.Far), Tapped: MapDot{Turn: g.Turn, Part: g.Away / strip.Out},
		Title: tappedTitle, Hint: tapTheMap,
	}
	for i, s := range galaxies.Strips {
		p.Reaches = append(p.Reaches, Choice{lightYears(s.Out), i == g.Far})
	}
	for _, r := range strip.Rings {
		p.Rings = append(p.Rings, MapRing{r / strip.Out, large(r, few)})
	}
	var has [galaxies.Sorts]bool
	for _, dot := range p.Dots {
		has[dot.Sort] = true
	}
	for s := range galaxies.Sorts {
		if has[s] {
			p.Sorts = append(p.Sorts, s)
		}
	}
	redshift := d.Model.Seen(g.Away)
	p.Facts = []Fact{
		{Name: redshiftName, Value: figure(redshift, few)}, {Name: "The light left", Value: old(d.Model.Ago(redshift)) + " ago"}, {Name: "Distance today", Value: lightYears(g.Away)},
	}
	p.Note = fmt.Sprintf(mapDrawn, Count(len(p.Dots)), Count(d.Survey.Measured), strip.Thick) + " " + mapIsNot
	return p
}

// Quasar is the page of the quasars.
func (d *Desk) Quasar() QuasarPage {
	return QuasarPage{
		Views: d.galaxiesViews(), Parts: quasarParts, Note: quasarNote, Title: quasarTitle, Words: d.Book.Galaxies[QuasarTold].Text(), First: firstQuasar,
		Facts: []Fact{{Name: distanceName, Value: lightYears(quasarAway)}, {Name: "Black hole", Value: large(quasarMass, few) + " Suns"}}, Photographs: d.Gallery().Cells,
	}
}

// Holes is the page of the great black holes.
func (d *Desk) Holes() HolesPage {
	p := HolesPage{
		Views: d.galaxiesViews(), Orbit: galaxies.Neptune / galaxies.Greatest.Radius(), Note: holesNote, Title: holesTitle, Words: d.Book.Galaxies[HolesTold].Text(), Photographs: d.Gallery().Cells,
	}
	for _, g := range []galaxies.Giant{galaxies.Greatest, galaxies.OfM87, galaxies.Ours} {
		p.Sizes = append(p.Sizes, HoleSize{g.Name, g.Radius() / galaxies.Greatest.Radius()})
		p.Facts = append(p.Facts, Fact{Name: g.Name, Value: large(g.Suns, few) + " Suns", Under: "radius " + figure(g.Radius(), few) + " times the Earth to Sun distance"})
	}
	return p
}

// galaxiesPassage is what is said on the page showing, where no photograph is.
func (d *Desk) galaxiesPassage() passage.Passage {
	switch d.page.Galaxies.View {
	case GalaxyMap:
		return passage.Passage{Article: mapArticle}
	case QuasarParts:
		return d.Book.Galaxies[QuasarTold]
	case GreatHoles:
		return d.Book.Galaxies[HolesTold]
	}
	return passage.Passage{}
}

// galaxiesCredit is the credit of the page showing.
func (d *Desk) galaxiesCredit() string {
	if _, one := d.photograph(); one {
		return creditPicture
	}
	switch d.page.Galaxies.View {
	case GalaxyPhotographs:
		return creditGallery
	case QuasarParts:
		return "Pictures: Hubble ESA, CC BY 2.0; NASA, ESA and STScI. Words: Wikipedia, CC BY-SA 4.0."
	case GreatHoles:
		return "Pictures: EHT Collaboration, CC BY 4.0. Words and masses: Wikipedia, CC BY-SA 4.0."
	}
	return "Galaxies: DESI DR1, CC BY 4.0. Distances: Planck 2018 figures. Words: Wikipedia, CC BY-SA 4.0."
}

// nameGalaxies is what a bookmark of the galaxies shows.
func (d *Desk) nameGalaxies(g GalaxiesAt) string {
	switch {
	case g.View == GalaxyMap:
		return "Map to " + lightYears(galaxies.Strips[g.Far].Out)
	case g.View == GalaxyPhotographs:
		return nameGallery(g.Gallery, d.Sources.Galaxies, "Every galaxy")
	case g.Centres.Photograph != "":
		return g.Centres.Photograph
	}
	return galaxyPages[g.View]
}
