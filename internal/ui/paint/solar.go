package paint

import (
	"fmt"
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	closerLabel  = "+"
	furtherLabel = "\u2212"
	wholeLabel   = "All"
	stepsLabel   = "Arrows move by"
)

var stepLabels = [planets.Steps]string{"Day", "Month", "Year"}

// sizes is how large the planets' marks are in pixels, by the widest orbit in
// the view; the Sun's as well: far out the inner ones are drawn small enough to
// stay apart (FR-041, FR-042).
func sizes(furthest planets.Body) (sun float64, of [planets.Bodies]float64) {
	switch furthest {
	case planets.Mars:
		return 34, [planets.Bodies]float64{planets.Mercury: 13, planets.Venus: 20, planets.Earth: 21, planets.Mars: 17}
	case planets.Saturn:
		return 9, [planets.Bodies]float64{planets.Mercury: 5, planets.Venus: 8, planets.Earth: 9, planets.Mars: 8, planets.Jupiter: 34, planets.Saturn: 28}
	}
	return 4, [planets.Bodies]float64{planets.Mercury: 2, planets.Venus: 3, planets.Earth: 4, planets.Mars: 4, planets.Jupiter: 28, planets.Saturn: 24, planets.Uranus: 18, planets.Neptune: 18}
}

// Solar draws the Solar System's page on one date, else on two (FR-040 to
// FR-047).
func (p *Painter) Solar(of application.SolarPage, credit, says string) Drawn {
	s := p.sheet()
	s.head(application.Solar)
	s.when(of.Heading)
	if len(of.Maps) > 1 {
		return s.foot(application.Solar, credit, s.pair(of))
	}
	at := p.g.Solar
	s.planets(at.Map, at.Map.Dx()/2-at.Left, of.Maps[0])
	s.zooms(at.Map, of)
	s.years(at.Years, of.Years)

	y := s.words(at.Column, of.Title, of.Words) + layout.Step + at.RowGap
	y = s.facts(of.Facts, at.X, y, at.Room, at.RowStep)
	low := s.reading(at.Read, y, "", says)
	if !at.StepsNamed {
		s.steps(at.Steps, y-readingUp, of.Step)
		return s.foot(application.Solar, credit, low)
	}
	const named, under = 150, 30
	y = max(low+layout.LabelPx, y+named)
	s.StyledText(stepsLabel, at.X, y+layout.LabelPx, layout.ReadPx, canvas.Sans, theme.Black, canvas.Start)
	return s.foot(application.Solar, credit, s.steps(at.Steps, y+layout.LabelPx+under, of.Step))
}

// readingUp is how far over the next baseline the article's button starts.
const readingUp = 30

// steps draws how far the arrows move the date, from down; it answers how far
// down that goes.
func (s *sheet) steps(at [planets.Steps]image.Rectangle, down int, on planets.Step) (low int) {
	for i, r := range at {
		r = r.Add(image.Pt(0, down))
		s.Button(r, stepLabels[i], planets.Step(i) == on, Stride, i)
		low = r.Max.Y
	}
	return low
}

// pair draws two dates' planets in one view (FR-047).
func (s *sheet) pair(of application.SolarPage) int {
	at := s.g.Pair
	for i, m := range of.Maps {
		s.planets(at.Maps[i], at.Middle, m)
		c := at.Lines[i]
		if s.g.Wide() {
			s.edged(m.Date, at.Maps[i].Min.X+layout.Margin, at.Maps[i].Min.Y+layout.NamePx, layout.ReadPx, canvas.SansBold, canvas.Start)
			s.Block(m.Line, image.Pt(c.X, c.WordsY), c.Room, layout.LabelStep, 2, layout.LabelPx, canvas.Sans)
			continue
		}
		s.StyledText(m.Date, c.X, c.WordsY, layout.ReadPx, canvas.SansBold, theme.Black, canvas.Start)
		s.Block(m.Line, image.Pt(c.X, c.WordsY+layout.NamePx+layout.Margin), c.Room, layout.Step, 4, layout.ReadPx, canvas.Sans)
	}
	s.zooms(at.Maps[len(at.Maps)-1], of)
	s.years(at.Years, of.Years)
	s.Button(at.One, aloneLabel, false, Alone, 0)
	return s.steps(at.Steps, 0, of.Step)
}

const mapButtons = 3

// zooms draws the buttons that change how far out a map reaches (FR-042).
func (s *sheet) zooms(m image.Rectangle, of application.SolarPage) {
	const px = 76
	for i, b := range []struct {
		label string
		px    int
		leads bool
		act   Act
		at    int
	}{{closerLabel, px, of.Closer, Zoom, -1}, {furtherLabel, px, of.Further, Zoom, 1}, {wholeLabel, layout.LabelPx, of.Further, Whole, 0}} {
		r, ink := layout.MapButton(m, i), screens.InkOf(b.leads)
		s.Panel(r, 0, screens.ButtonEdge, theme.White, ink)
		s.StyledText(b.label, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(b.px), b.px, canvas.SansBold, ink, canvas.Middle)
		if b.leads {
			s.Spot(r, b.act, b.at)
		}
	}
}

// planets draws the Sun, the planets and their orbits in box, the Sun so far
// from its left edge (FR-040). A planet answers a tap on its mark or its name.
func (s *sheet) planets(box image.Rectangle, middle int, m application.Map) {
	const (
		clear          = 60 // left round the widest orbit
		up             = 5
		edge, orbit    = 4, 3
		ringOut, ringW = 14, 5
		noteIn, noteUp = 20, 22
		least          = 12 // a mark smaller than this has no name
		noteRoom       = 700
	)
	s.Panel(box, 0, edge, theme.White, theme.Black)
	cx, cy := float64(box.Min.X+middle), float64(box.Min.Y+box.Dy()/2-up)
	scale := float64(box.Dy()-clear) / 2
	on := func(at [2]float64) [2]float64 { return [2]float64{cx + at[0]*scale, cy - at[1]*scale} }
	for _, p := range m.Planets {
		var round line
		for _, at := range p.Orbit {
			round = append(round, on(at))
		}
		screens.Strokes(s.Canvas, theme.Orbit, orbit, append(round, round[0]))
	}
	sun, of := sizes(m.Planets[len(m.Planets)-1].Body)
	edgeOf := func(r float64) float64 { return min(edge, r/3) }
	s.dot(cx, cy, sun, edgeOf(sun), theme.Sun)
	names := labels{s: s, within: box}
	for i := range mapButtons {
		names.take(layout.MapButton(box, i))
	}
	names.take(rectAt(box.Min.X, box.Max.Y-layout.LabelPx, noteRoom, layout.LabelPx))
	names.take(squareAt(cx, cy, sun))
	marks, about := make([][2]float64, len(m.Planets)), make([]image.Rectangle, len(m.Planets))
	for i, p := range m.Planets {
		marks[i] = on(p.At)
		x, y, r := marks[i][0], marks[i][1], of[p.Body]
		about[i] = squareAt(x, y, r)
		if p.Chosen {
			s.Ring(x, y, r+ringOut, ringW, theme.Black)
			about[i] = squareAt(x, y, r+ringOut)
		}
		if p.Body == planets.Saturn {
			s.saturn(x, y, r)
			about[i] = about[i].Union(squareAt(x, y, ringAcross*r))
		}
		names.take(about[i])
		s.dot(x, y, r, edgeOf(r), theme.Body(p.Body))
	}
	if sun > least {
		names.name("Sun", squareAt(cx, cy, sun))
	}
	for i, p := range m.Planets {
		if of[p.Body] > least || p.Chosen {
			names.name(p.Body.String(), about[i])
		}
		s.Spot(around(marks, i), Body, int(p.Body))
	}
	s.edged(application.ToScale, box.Min.X+noteIn, box.Max.Y-noteUp, layout.LeastPx, canvas.Sans, canvas.Start)
}

// ringAcross is how far Saturn's ring reaches, by its mark.
const ringAcross = 1.8

// saturn draws the ring behind Saturn's mark.
func (s *sheet) saturn(x, y, r float64) {
	const down, width, points = 0.5, 6, 48
	var ring line
	for i := range points + 1 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / points)
		ring = append(ring, [2]float64{x + ringAcross*r*cos, y + down*r*sin})
	}
	screens.Strokes(s.Canvas, theme.Black, width, ring)
}

// around is where a tap counts as on mark i: as large as a finger, though never
// past half way to another mark.
func around(marks [][2]float64, i int) image.Rectangle {
	const finger = 56
	reach := float64(finger)
	for j, o := range marks {
		if j != i {
			reach = min(reach, max(math.Abs(o[0]-marks[i][0]), math.Abs(o[1]-marks[i][1]))/2)
		}
	}
	x, y := marks[i][0], marks[i][1]
	return image.Rect(int(math.Ceil(x-reach)), int(math.Ceil(y-reach)), int(x+reach), int(y+reach))
}

// years draws the line of years with a marker on each of marks (FR-044).
func (s *sheet) years(at layout.Years, marks []float64) {
	const (
		every, named    = 25, 50
		width, tickEdge = 6, 4
		half, down      = 14, 54
		tip             = 4
	)
	y := float64(at.Y)
	s.Line(float64(at.Left), y, float64(at.Right), y, width, theme.Black)
	for year := planets.FirstYear; year <= planets.LastYear; year += every {
		x := between(at.Left, at.Right, float64(year-planets.FirstYear)/float64(planets.LastYear-planets.FirstYear))
		s.Line(x, y-half, x, y+half, tickEdge, theme.Black)
		if year%named == 0 {
			s.StyledText(fmt.Sprint(year), int(x), at.Y+down, layout.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	for _, m := range marks {
		s.marker(between(at.Left, at.Right, m), y-tip)
	}
	s.Spot(at.Box(), Year, 0)
}
