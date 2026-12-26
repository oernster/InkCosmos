package layout

import (
	"image"

	"inkcosmos/internal/domain/gallery"
)

// Gallery is one of photographs: the kinds' buttons over the pictures, each with its
// name under it, over the arrows with the count between them.
type Gallery struct {
	Kinds  []image.Rectangle
	Cells  []PictureCell
	Arrows [2]image.Rectangle
	Count  image.Point
}

// PictureCell is a picture's place in the gallery with the middle of its name's
// baseline.
type PictureCell struct {
	Box, Picture image.Rectangle
	Name         image.Point
}

// Photograph is one photograph's page. Its picture's credit is under it, the last line
// on the baseline CaptionY: the picture is shorter for each line more. The words
// are WordsPx tall and Step apart; the buttons go under them.
type Photograph struct {
	Column
	Picture              image.Rectangle
	CaptionY             int
	WhatY, WordsPx, Step int
	Fill, Read           image.Rectangle // from the baseline after the words
	NoteDown             int
	Arrows               [2]image.Rectangle
	Count                image.Point
}

const (
	arrowTall = 96
	countDown = 66 // from the arrows' top to the count's baseline
)

// galleryPlan is how a gallery is laid out: its kinds' buttons from x and top,
// tall and step from row to row, gap apart and each to a row, with the pictures
// under them, across to each of so many rows.
type galleryPlan struct {
	x, top, kinds, each, tall, step, gap, under, across, rows int
}

func (g *Geometry) gallery(p galleryPlan) (n Gallery) {
	const (
		barTall           = 196 // the arrows with what is round them
		gapX, gapY        = 24, 14
		nameTall, nameUp  = 62, 18
		arrowW, arrowDown = 200, 14
	)
	room, right := g.Width-p.x-p.x, g.Width-p.x
	n.Kinds = across(p.kinds, p.each, p.x, p.top, room, p.tall, p.gap, p.step-p.tall)
	from, bottom := n.Kinds[p.kinds-1].Max.Y+p.under, g.NavRule-barTall
	tall := (bottom - from - gapY*(p.rows-1)) / p.rows
	for _, box := range across(p.across*p.rows, p.across, p.x, from, room, tall, gapX, gapY) {
		picture := box
		picture.Max.Y -= nameTall
		n.Cells = append(n.Cells, PictureCell{Box: box, Picture: picture, Name: image.Pt(box.Min.X+box.Dx()/2, box.Max.Y-nameUp)})
	}
	n.Arrows = [2]image.Rectangle{rect(p.x, bottom+arrowDown, arrowW, arrowTall), rect(right-arrowW, bottom+arrowDown, arrowW, arrowTall)}
	n.Count = image.Pt(g.Width/2, bottom+arrowDown+countDown)
	return n
}

func (g *Geometry) nebulae() {
	p := galleryPlan{x: Margin, top: 150, kinds: 1 + len(gallery.Nebulae), each: 3, tall: 92, step: 108, gap: gap, under: 32, across: 3, rows: 4}
	if g.Wide() {
		p.each, p.under, p.across, p.rows = p.kinds, 24, 4, 2
	}
	g.Nebulae = g.gallery(p)
}

// turning places a photograph's arrows from y across its column.
func (n *Photograph) turning(y int) { n.Arrows, n.Count = turningIn(n.X, y, n.Room, turnWide) }

func widePhotograph(side Column) Photograph {
	side.TitleY, side.WordsY = 200, 348
	n := Photograph{
		Column: side, Picture: rect(40, 150, 1290, 1200), CaptionY: 1388, WhatY: 268, WordsPx: 48, Step: 62,
		Fill: rect(side.X, 0, side.Room, 100), Read: rect(side.X, 112, side.Room, 100), NoteDown: 46,
	}
	n.turning(1294)
	return n
}

func tallPhotograph(side Column) Photograph {
	side.TitleY, side.WordsY = 1220, 1368
	n := Photograph{
		Column: side, Picture: rect(60, 150, 1500, 952), CaptionY: 1140, WhatY: 1288, WordsPx: 44, Step: 58,
		Fill: rect(side.X, 0, 738, 92), Read: rect(side.X+762, 0, 738, 92), NoteDown: 46,
	}
	n.turning(1836)
	return n
}
