package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Quasar draws the parts of a quasar over the photographs of two (FR-125). says
// is what came of asking for its article, empty for nothing.
func (p *Painter) Quasar(of application.QuasarPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Galaxies.Quasar
	s.galaxiesHead(application.QuasarParts, of.Views)
	s.quasar(at.Box, of.Parts)
	return s.centre(at, centre{note: of.Note, title: of.Title, words: of.Words, first: of.First, facts: of.Facts, photographs: of.Photographs}, credit, says)
}

// Holes draws the great black holes to one scale over the photographs of two
// (FR-126).
func (p *Painter) Holes(of application.HolesPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Galaxies.Holes
	s.galaxiesHead(application.GreatHoles, of.Views)
	s.giants(at.Box, of)
	return s.centre(at, centre{note: of.Note, title: of.Title, words: of.Words, facts: of.Facts, photographs: of.Photographs, whole: true}, credit, says)
}

// centre is what is told on the page of what is at the centre of galaxies: first
// names what the facts are of; whole says that the photographs are not cut.
type centre struct {
	note, title, words, first string
	facts                     []application.Fact
	photographs               []application.Cell
	whole                     bool
}

const photographed = ", photographed" // after the names of black holes

func (s *sheet) centre(at layout.Centre, of centre, credit, says string) Drawn {
	if says != "" {
		s.noted(says, at.Caption)
	} else {
		s.label(of.note, at.Caption.X, at.Caption.Y, at.Caption.Room, at.Caption.Px, canvas.Sans, canvas.Start)
	}
	keys, boxes := make([]string, len(of.photographs)), make([]image.Rectangle, len(of.photographs))
	for i, c := range of.photographs {
		keys[i], boxes[i] = c.Key, at.Pictures[i].Picture
	}
	s.photographs(s.p.whole, keys, boxes, !of.whole)
	for i, c := range of.photographs {
		cell, name := at.Pictures[i], c.Name
		if of.whole {
			name += photographed
		}
		s.shrunk(name, cell.Name, cell.Box.Dx(), canvas.SansBold, canvas.Middle, layout.ComingPx, layout.LeastPx)
		s.Spot(cell.Box, Look, c.At)
	}

	title := at.Title
	y := s.Block(of.title, title.Point, title.Room, title.Step, title.Most, title.Px, canvas.SansBold)
	told := func(words string, room int, how layout.Next, st canvas.Style) {
		y = s.Block(words, image.Pt(title.X, y+how.Down), room, how.Step, how.Most, how.Px, st)
	}
	told(of.words, at.Room, at.Words, canvas.Sans)
	if of.first != "" {
		told(of.first, at.FactsRoom, at.First, canvas.SansBold)
	}
	low := s.measures(of.facts, title.X, y+at.Facts.Down, at)
	if at.Read.Min.Y > title.Y {
		if at.FactsRoom == at.Room {
			s.above(of.title, low, at.Read)
		}
		low = max(low, at.Read.Max.Y)
	}
	s.Button(at.Read, readLabel, false, Read, 0)
	return s.footed(controls[application.Galaxies], of.title, credit, low)
}

// measures draws the facts from the baseline y, all that is said of each on one
// line where they are abreast; it answers where the rule under the last is.
func (s *sheet) measures(facts []application.Fact, x, y int, at layout.Centre) int {
	const aside, ruleDown, apart = 330, 18, 20 // aside is from a fact's name to what is under it
	if !at.Abreast {
		return s.figures(facts, x, y, at.FactsRoom, at.Facts.Step, at.Facts.Px) - at.Facts.Step + ruleDown
	}
	for _, f := range facts {
		s.StyledText(f.Name, x, y, at.Facts.Px, canvas.Sans, theme.Black, canvas.Start)
		s.StyledText(f.Value, x+at.FactsRoom, y, at.Facts.Px, canvas.SansBold, theme.Black, canvas.End)
		s.label(f.Under, x+aside, y, at.FactsRoom-aside-apart-s.StyledWidth(f.Value, at.Facts.Px, canvas.SansBold), layout.LeastPx, canvas.Sans, canvas.Start)
		s.thin(x, x+at.FactsRoom, y+ruleDown)
		y += at.Facts.Step
	}
	return y - at.Facts.Step + ruleDown
}

// clouds are where a quasar's clouds of gas are drawn, in degrees round its
// middle.
var clouds = []float64{25, 40, 55, 125, 140, 155, 205, 220, 235, 305, 320, 335, 48, 228}

// quasar draws the parts of a quasar cut through the middle; it is not to scale.
func (s *sheet) quasar(box image.Rectangle, parts [application.QuasarNames]application.Fact) {
	const (
		down, edge, thin     = 10, 5, 3
		hole                 = 52
		jetFrom, jetIn       = 60, 12
		jetTo, jetWide       = 30, 62
		dustOut              = 0.33 // of the box's width
		dustWide, dustTall   = 0.105, 0.19
		discIn, discRim      = 62, 8
		discOut, discEnd     = 0.19, 30
		nearest, further     = 0.13, 0.035
		rows, flat, cloud    = 3, 0.95, 13
		inside, top, bottom  = 28, 62, 64
		toJetX, toJetY       = 40, 90
		toCloud              = 125
		toDust, toDisc, disc = 0.12, 0.15, 12
	)
	s.Panel(box, 0, ruleWidth, theme.White, theme.Black)
	w, h := float64(box.Dx()), float64(box.Dy())
	x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2+down)
	for _, way := range []float64{-1, 1} {
		end := y + way*(h/2-jetTo)
		s.outlined(line{{x - jetIn, y + way*jetFrom}, {x - jetWide, end}, {x + jetWide, end}, {x + jetIn, y + way*jetFrom}}, thin, theme.Jet)
		s.outlined(ellipse(x+way*w*dustOut, y, w*dustWide, h*dustTall), edge, theme.Dust)
		s.outlined(line{{x + way*discIn, y - discRim}, {x + way*w*discOut, y - discEnd}, {x + way*w*discOut, y + discEnd}, {x + way*discIn, y + discRim}}, thin, theme.HotDisc)
	}
	at := func(far, degrees float64) [2]float64 {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		return [2]float64{x + far*w*cos, y - far*w*sin*flat}
	}
	for i, way := range clouds {
		c := at(nearest+further*float64(i%rows), way)
		s.dot(c[0], c[1], cloud, thin, theme.Cloud)
	}
	s.Disc(x, y, hole, theme.Black)

	left, right, high, low := box.Min.X+inside, box.Max.X-inside, box.Min.Y+top, box.Max.Y-bottom
	for i, p := range [application.QuasarNames]struct {
		at   image.Point
		side canvas.Anchor
		to   [2]float64
	}{
		application.QuasarJet:    {image.Pt(right, high), canvas.End, [2]float64{x + toJetX, float64(box.Min.Y + toJetY)}},
		application.QuasarClouds: {image.Pt(left, high), canvas.Start, at(nearest, toCloud)},
		application.QuasarDust:   {image.Pt(right, low), canvas.End, [2]float64{x + w*dustOut, y + h*toDust}},
		application.QuasarDisc:   {image.Pt(left, low), canvas.Start, [2]float64{x - w*toDisc, y + disc}},
	} {
		s.tagged(parts[i].Name, "", p.at, p.side, p.to)
		s.edged(parts[i].Under, p.at.X, p.at.Y+layout.LeastStep, layout.LeastPx, canvas.Sans, p.side)
	}
}

// outlined fills a shape and draws its edge.
func (s *sheet) outlined(shape line, edge float64, col color.Color) {
	s.Polygon(shape, col)
	screens.Strokes(s.Canvas, theme.Black, edge, append(shape, shape[0]))
}

// giants draws the event horizons to one scale: the greatest with the orbit of
// Neptune on it, then the others beside it.
func (s *sheet) giants(box image.Rectangle, of application.HolesPage) {
	const (
		edge, aside        = 40, 60 // round the greatest
		orbit              = 5
		nameUp, namePx     = 0.5, 54
		orbitDown, scaleBy = 74, 42
		notePx             = 34
		up, over           = 90, 24 // the second's middle and its name
		secondPx           = 48
		oursDown, oursPx   = 120, 44
		smallDown          = 168
		least              = 1 // of a radius drawn, in pixels
	)
	s.Panel(box, 0, ruleWidth, theme.White, theme.Black)
	greatest, second, ours := of.Sizes[0], of.Sizes[1], of.Sizes[2]
	r := float64(box.Dy())/2 - edge
	x, y := float64(box.Min.X)+r+aside, float64(box.Min.Y+box.Dy()/2)
	middle := func(words string, x, y float64, px int, st canvas.Style, ink color.Color) {
		s.StyledText(words, int(x), int(y), px, st, ink, canvas.Middle)
	}
	s.Disc(x, y, r*greatest.Part, theme.Black)
	s.Ring(x, y, r*of.Orbit, orbit, theme.Path)
	middle(greatest.Name, x, y-r*nameUp, namePx, canvas.SansBold, theme.White)
	middle(application.OrbitName, x, y+orbitDown, notePx, canvas.Sans, theme.White)
	middle(application.OrbitScale, x, y+orbitDown+scaleBy, notePx, canvas.Sans, theme.White)

	rest := (x + r + float64(box.Max.X)) / 2
	s.Disc(rest, y-up, r*second.Part, theme.Black)
	middle(second.Name, rest, y-up-r*second.Part-over, secondPx, canvas.SansBold, theme.Black)
	middle(ours.Name, rest, y+oursDown, oursPx, canvas.SansBold, theme.Black)
	if r*ours.Part < least {
		middle(application.HoleTooSmall, rest, y+smallDown, layout.LeastPx, canvas.Sans, theme.Black)
		middle(application.HoleWithin, rest, y+smallDown+layout.LeastStep, layout.LeastPx, canvas.Sans, theme.Black)
	}
}
