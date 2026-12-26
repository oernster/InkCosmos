package layout

import (
	"image"

	"inkcosmos/internal/domain/nebulae"
)

// Nebulae is the gallery: the kinds' buttons over the pictures, each with its
// name under it, over the arrows with the count between them.
type Nebulae struct {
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

// Nebula is one nebula's page. Its picture's credit is under it, the last line
// on the baseline CaptionY: the picture is shorter for each line more. The words
// are WordsPx tall and Step apart; the buttons go under them.
type Nebula struct {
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

func (g *Geometry) nebulae() {
	const (
		top, kindH, kindStep = 150, 92, 108
		kindsTall            = 116
		barTall              = 196 // the arrows with what is round them
		gapX, gapY           = 24, 14
		nameTall, nameUp     = 62, 18
		arrowW, arrowDown    = 200, 14
	)
	kinds, across, rows := 1+int(nebulae.Kinds), 3, 4
	each := 3 // buttons to a row
	if g.Wide() {
		across, rows, each = 4, 2, kinds
	}
	n := &g.Nebulae
	w := (g.Room() - gap*(each-1)) / each
	for i := range kinds {
		n.Kinds = append(n.Kinds, rect(Margin+i%each*(w+gap), top+i/each*kindStep, w, kindH))
	}
	from, bottom := top+kindsTall*(kinds/each), g.NavRule-barTall
	w = (g.Room() - gapX*(across-1)) / across
	h := (bottom - from - gapY*(rows-1)) / rows
	for i := range across * rows {
		box := rect(Margin+i%across*(w+gapX), from+i/across*(h+gapY), w, h)
		picture := box
		picture.Max.Y -= nameTall
		n.Cells = append(n.Cells, PictureCell{Box: box, Picture: picture, Name: image.Pt(box.Min.X+w/2, box.Max.Y-nameUp)})
	}
	n.Arrows = [2]image.Rectangle{rect(Margin, bottom+arrowDown, arrowW, arrowTall), rect(g.Right()-arrowW, bottom+arrowDown, arrowW, arrowTall)}
	n.Count = image.Pt(g.Width/2, bottom+arrowDown+countDown)
}

// turning places a nebula's arrows from y across its column.
func (n *Nebula) turning(y int) {
	const w = 160
	n.Arrows = [2]image.Rectangle{rect(n.X, y, w, arrowTall), rect(n.X+n.Room-w, y, w, arrowTall)}
	n.Count = image.Pt(n.X+n.Room/2, y+countDown)
}

func wideNebula(side Column) Nebula {
	side.TitleY, side.WordsY = 200, 348
	n := Nebula{
		Column: side, Picture: rect(40, 150, 1290, 1200), CaptionY: 1388, WhatY: 268, WordsPx: 48, Step: 62,
		Fill: rect(side.X, 0, side.Room, 100), Read: rect(side.X, 112, side.Room, 100), NoteDown: 46,
	}
	n.turning(1294)
	return n
}

func tallNebula(side Column) Nebula {
	side.TitleY, side.WordsY = 1220, 1368
	n := Nebula{
		Column: side, Picture: rect(60, 150, 1500, 952), CaptionY: 1140, WhatY: 1288, WordsPx: 44, Step: 58,
		Fill: rect(side.X, 0, 738, 92), Read: rect(side.X+762, 0, 738, 92), NoteDown: 46,
	}
	n.turning(1836)
	return n
}
