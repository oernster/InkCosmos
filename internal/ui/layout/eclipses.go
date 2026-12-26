package layout

import "image"

// Eclipses is the list of eclipses: the buttons that choose what is eclipsed over
// the rows, over the arrows with a note between them.
type Eclipses struct {
	Choices []image.Rectangle
	Rows    []image.Rectangle
	// DateX, KindX and TimeX are where a row's words go from its left edge, the
	// last being where they end; Px is their size.
	DateX, KindX, TimeX, Px int
	Arrows                  [2]image.Rectangle
	Note                    image.Point
}

// Eclipse is the page of one: the drawing with its caption under it, then what is
// told of it.
type Eclipse struct {
	Box     image.Rectangle
	Caption Said
	// Moon is half the width the Moon is drawn at in the Earth's shadow.
	Moon float64
	Date Said
	// Kind goes under the date, else at the end of its line.
	Kind   Said
	Beside bool
	FactsY int
	// What is told goes in the first of Sizes that leaves room for all of it, each
	// part Down from the one before it.
	Down, WarningDown int
	Sizes             []Size
	Read              image.Rectangle
	Arrows            [2]image.Rectangle
	Count             image.Point
}

const chosenBodies = 3 // both, the Sun and the Moon

// EclipseStep is from one of an eclipse's figures to the next.
const EclipseStep = 74

func (g *Geometry) eclipses(x, room, rows int) Eclipses {
	const (
		choicesY, choiceTall = 146, 92
		top, foot            = 256, 190 // of the rows, the second from the rule under them
		arrowW, arrowDown    = 200, 14
		noteDown             = 76
	)
	bottom := g.NavRule - foot
	e := Eclipses{
		Choices: across(chosenBodies, chosenBodies, x, choicesY, room, choiceTall, gap, 0),
		Arrows:  [2]image.Rectangle{rect(x, bottom+arrowDown, arrowW, choiceTall), rect(x+room-arrowW, bottom+arrowDown, arrowW, choiceTall)},
		Note:    image.Pt(g.Width/2, bottom+noteDown),
	}
	for i := range rows {
		from, to := top+i*(bottom-top)/rows, top+(i+1)*(bottom-top)/rows
		e.Rows = append(e.Rows, image.Rect(x, from, x+room, to))
	}
	return e
}

func (g *Geometry) wideEclipses(side Column) {
	const rows, atEnd = 8, 20
	g.Eclipses = g.eclipses(Margin, g.Room(), rows)
	g.Eclipses.DateX, g.Eclipses.KindX, g.Eclipses.TimeX, g.Eclipses.Px = 230, 860, g.Room()-atEnd, ReadPx
	e := Eclipse{
		Box: rect(40, 150, 1290, 1140), Caption: Said{image.Pt(40, 1346), 1290, Size{LabelPx, 0, 1}}, Moon: 150,
		Date: Said{image.Pt(side.X, 206), side.Room, Size{NamePx, 0, 1}}, Kind: Said{image.Pt(side.X, 276), side.Room, Size{48, 0, 1}}, FactsY: 366,
		Down: 16, WarningDown: 22, Sizes: []Size{{ChoicePx, 54, 10}, {AxisPx, 46, 10}, {LeastPx, 38, 10}},
	}
	e.Read, e.Arrows, e.Count = wideTurning(side)
	g.Eclipse = e
}

func (g *Geometry) tallEclipses(side Column) {
	const rows, atEnd = 10, 20
	g.Eclipses = g.eclipses(side.X, side.Room, rows)
	g.Eclipses.DateX, g.Eclipses.KindX, g.Eclipses.TimeX, g.Eclipses.Px = 230, 760, side.Room-atEnd, 46
	e := Eclipse{
		Box: rect(60, 150, 1500, 900), Caption: Said{image.Pt(60, 1098), 1500, Size{38, 0, 1}}, Moon: 116,
		Date: Said{image.Pt(side.X, 1184), 800, Size{58, 0, 1}}, Kind: Said{image.Pt(side.X+side.Room, 1184), 700, Size{LongPx, 0, 1}}, Beside: true, FactsY: 1274,
		Down: 16, WarningDown: 22, Sizes: []Size{{LongPx, LongStep, 6}, {AxisPx, 46, 6}, {LeastPx, 38, 6}},
	}
	e.Read, e.Arrows, e.Count = tallTurning(side)
	g.Eclipse = e
}
