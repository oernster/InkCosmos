package layout

import (
	"image"
	"math"

	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/gallery"
)

// Galaxies are the pages of the galaxies, each under the buttons Views.
type Galaxies struct {
	Views   []image.Rectangle
	Map     GalaxyMap
	Gallery Gallery
	Quasar  Centre
	Holes   Centre
}

// GalaxyMap is the map of a strip of the sky: a fan with the Earth at its point,
// over its key and the buttons that choose how far it goes, with what is told of
// the place tapped.
type GalaxyMap struct {
	Map     image.Rectangle
	KeyY    int
	Reaches []image.Rectangle
	Title   Said
	// Room is how wide its figures and its note are, the figures FactsY down and
	// Step apart.
	Room, FactsY, Step int
	// Hint is not said where there is no room for it.
	Hint, Note Next
	Read       image.Rectangle
}

// Centre is a drawing of what is at the centre of a galaxy: Box with its caption
// under it, over the photographs, with what is told.
type Centre struct {
	Box      image.Rectangle
	Caption  Said
	Pictures []PictureCell
	Title    Said
	// Room is how wide the words are and FactsRoom the figures.
	Room, FactsRoom int
	Words           Next
	// First is what the figures are of, where that is named.
	First, Facts Next
	// Abreast puts all that is said of a figure on one line.
	Abreast bool
	Read    image.Rectangle
}

const (
	viewsY, viewsTall, viewsGap = 146, 88, 20
	viewsOffered                = 4
	reachTall, reachDown        = 92, 72
)

// Earth is the point of the map's fan.
func (m GalaxyMap) Earth() (x, y float64) {
	const up, middle = 60, 2.0
	return float64(m.Map.Min.X+m.Map.Max.X) / middle, float64(m.Map.Max.Y - up)
}

// Radius is how many pixels the map's reach is.
func (m GalaxyMap) Radius() float64 {
	const aside, over, middle = 60, 130, 2.0
	return math.Min(float64(m.Map.Dx()-aside)/middle/math.Sin(galaxies.Half), float64(m.Map.Dy()-over))
}

// At is where something is drawn: turn radians right of the middle and part of
// the reach out.
func (m GalaxyMap) At(turn, part float64) (x, y float64) {
	sin, cos := math.Sincos(turn)
	x, y = m.Earth()
	return x + m.Radius()*part*sin, y - m.Radius()*part*cos
}

// Tapped is At the other way round (FR-121).
func (m GalaxyMap) Tapped(at image.Point) (turn, part float64) {
	x, y := m.Earth()
	right, out := float64(at.X)-x, y-float64(at.Y)
	return math.Atan2(right, out), math.Hypot(right, out) / m.Radius()
}

func views(x, room int) []image.Rectangle {
	return across(viewsOffered, viewsOffered, x, viewsY, room, viewsTall, viewsGap, 0)
}

func (m *GalaxyMap) under() {
	const keyDown = 50
	m.KeyY = m.Map.Max.Y + keyDown
	n := len(galaxies.Strips)
	m.Reaches = across(n, n, m.Map.Min.X, m.Map.Max.Y+reachDown, m.Map.Dx(), reachTall, viewsGap, 0)
}

// pictured places the two photographs under the drawing, tall with their names.
func (c *Centre) pictured(tall int) {
	const count, down, apart, nameTall, nameUp = 2, 60, 24, 52, 12
	for _, r := range across(count, count, c.Box.Min.X, c.Box.Max.Y+down, c.Box.Dx(), tall, apart, 0) {
		p := PictureCell{Box: r, Picture: r, Name: image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-nameUp)}
		p.Picture.Max.Y -= nameTall
		c.Pictures = append(c.Pictures, p)
	}
}

func (g *Geometry) wideGalaxies(side Column) {
	const (
		titleY, readY = 310, 1290
		picturesEnd   = 1392 // where the photographs' names end
		under         = 60   // from a drawing to them
	)
	read := rect(side.X, readY, side.Room, 100)
	of := Galaxies{
		Views: views(Margin, g.Room()),
		Map: GalaxyMap{
			Map: rect(40, 252, 1290, 960), Title: Said{image.Pt(side.X, titleY), side.Room, Size{NamePx, 0, 1}}, Room: side.Room, FactsY: 392, Step: 76,
			Hint: Next{26, Size{LabelPx, 52, 3}}, Note: Next{26, Size{LabelPx, 52, 6}}, Read: read,
		},
		Gallery: g.gallery(galleryPlan{x: Margin, top: 250, kinds: 1 + len(gallery.Galaxies), each: 1 + len(gallery.Galaxies), tall: 80, step: 94, gap: 14, under: 18, across: 4, rows: 2}),
		Quasar: Centre{
			Box: rect(40, 252, 1290, 700), Title: Said{image.Pt(side.X, titleY), side.Room, Size{NamePx, 66, 1}},
			Words: Next{10, Size{46, 60, 11}}, First: Next{40, Size{46, 66, 1}}, Facts: Next{0, Size{LongPx, 62, 0}}, Room: side.Room, FactsRoom: side.Room, Read: read,
		},
		Holes: Centre{
			Box: rect(40, 252, 1290, 760), Title: Said{image.Pt(side.X, titleY), side.Room, Size{56, 66, 2}},
			Words: Next{10, Size{ChoicePx, 51, 11}}, Facts: Next{28, Size{ChoicePx, 60, 0}}, Room: side.Room, FactsRoom: side.Room, Read: read,
		},
	}
	of.Map.under()
	for _, c := range []*Centre{&of.Quasar, &of.Holes} {
		c.pictured(picturesEnd - c.Box.Max.Y - under)
	}
	of.Quasar.captioned(LeastPx)
	of.Holes.captioned(nearCaption)
	g.Galaxies = of
}

func (g *Geometry) tallGalaxies(side Column) {
	const button, half = 520, 940 // the article's button and the figures beside it
	at := func(y int) image.Rectangle { return rect(side.X+side.Room-button, y, button, 88) }
	of := Galaxies{
		Views: views(side.X, side.Room),
		Map: GalaxyMap{
			Map: rect(60, 252, 1500, 1030), Title: Said{image.Pt(side.X, 1522), half, Size{56, 0, 1}}, Room: side.Room, FactsY: 1610, Step: 70,
			Note: Next{6, Size{LabelPx, 50, 3}}, Read: at(1460),
		},
		Gallery: g.gallery(galleryPlan{x: side.X, top: 250, kinds: 1 + len(gallery.Galaxies), each: 4, tall: 80, step: 94, gap: 20, under: 18, across: 3, rows: 4}),
		Quasar: Centre{
			Box: rect(60, 252, 1500, 700), Title: Said{image.Pt(side.X, 1414), side.Room, Size{56, 66, 1}},
			Words: Next{0, Size{LongPx, LongStep, 5}}, First: Next{26, Size{LongPx, 58, 1}}, Facts: Next{0, Size{LabelPx, 54, 0}}, Room: side.Room, FactsRoom: half, Read: at(1810),
		},
		Holes: Centre{
			Box: rect(60, 252, 1500, 690), Title: Said{image.Pt(side.X, 1410), half, Size{54, 74, 1}},
			Words: Next{0, Size{LongPx, LongStep, 5}}, Facts: Next{24, Size{LabelPx, 58, 0}}, Room: side.Room, FactsRoom: side.Room, Abreast: true, Read: at(1352),
		},
	}
	of.Map.under()
	const quasars, holes = 340, 340
	of.Quasar.pictured(quasars)
	of.Holes.pictured(holes)
	of.Quasar.captioned(CreditPx)
	of.Holes.captioned(nearCaption)
	g.Galaxies = of
}

const nearCaption = 34 // the size of the black holes' caption

func (c *Centre) captioned(px int) {
	const down = 41
	c.Caption = Said{image.Pt(c.Box.Min.X, c.Box.Max.Y+down), c.Box.Dx(), Size{px, 0, 1}}
}
