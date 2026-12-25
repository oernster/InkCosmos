package paint

import (
	"fmt"
	"image"
	"math"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	yearsLabel  = "Found each year"
	sizesLabel  = "Size and orbit"
	yearsChart  = "Planets found each year"
	widthsChart = "Width beside the Earth's"
	periodsAxis = "Length of its year, in days"
	nearest     = "Nearest first. Tap one for what is known of it."
	backTo      = "Back to %d"
	ofRows      = "%d to %d of %d"
)

// Exoplanets draws the catalogue's page (FR-060 to FR-063).
func (p *Painter) Exoplanets(of application.ExoplanetsPage, credit string) Drawn {
	s, at := p.sheet(), p.g.Exoplanets
	s.head(application.Exoplanets)
	s.when(of.Heading)
	note := application.WhatYears
	if of.BySize {
		s.dots(at.Chart, of.Dots)
		note = of.Dots.Said
	} else {
		s.bars(at.Chart, of.Bars)
	}
	for i, label := range []string{yearsLabel, sizesLabel} {
		s.Button(at.Toggles[i], label, (i == 1) == of.BySize, BySize, i)
	}
	s.label(note, at.Toggles[0].Min.X, at.NoteY, at.Toggles[1].Max.X-at.Toggles[0].Min.X, layout.AxisPx, canvas.Sans, canvas.Start)
	return s.foot(application.Exoplanets, credit, s.found(at, of))
}

// found draws a page of the planets of the year (FR-063); it answers how far
// down it goes.
func (s *sheet) found(at layout.Exoplanets, of application.ExoplanetsPage) int {
	const hintDown, countDown = 46, 80
	c := at.List
	s.shrunk(of.Title, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, layout.BigPx, layout.LabelPx)
	s.label(nearest, c.X, c.TitleY+hintDown, c.Room, layout.LeastPx, canvas.Sans, canvas.Start)
	lines := 0
	if of.Chosen != "" {
		lines = len(s.Wrapped(of.Chosen, c.Room, 3, layout.LeastPx, canvas.SansBold))
		s.Block(of.Chosen, image.Pt(c.X, c.TitleY+hintDown+layout.LeastStep), c.Room, layout.LeastStep, 2, layout.LeastPx, canvas.SansBold)
	}
	if of.None != "" {
		return s.warn(of.None, image.Pt(c.X, at.Row(0, lines).Min.Y+layout.Step), c.Room, 3)
	}
	last := min(of.From+at.Count, len(of.Rows))
	for i, row := range of.Rows[of.From:last] {
		s.planet(at.Row(i, lines), row)
	}
	earlier, later := at.Arrow(0, lines), at.Arrow(1, lines)
	s.Arrow(earlier, -1, of.From > 0, From, max(0, of.From-at.Count))
	s.Arrow(later, 1, last < len(of.Rows), From, of.From+at.Count)
	said := fmt.Sprintf(ofRows, of.From+1, last, len(of.Rows))
	s.StyledText(said, c.X+c.Room/2, earlier.Min.Y+countDown-layout.LeastPx/2, layout.LabelPx, canvas.Sans, theme.Black, canvas.Middle)
	return later.Max.Y
}

// planet draws a planet in a row of a year's: its name over its distance.
func (s *sheet) planet(r image.Rectangle, row application.Row) {
	const nameDown, underUp, namePx = 44, 12, 46
	s.thin(r.Min.X, r.Max.X, r.Min.Y)
	s.shrunk(row.Name, image.Pt(r.Min.X, r.Min.Y+nameDown), r.Dx(), canvas.SansBold, canvas.Start, namePx, layout.LeastPx)
	s.label(row.Under, r.Min.X, r.Max.Y-underUp, r.Dx(), layout.LeastPx, canvas.Sans, canvas.Start)
	s.thin(r.Min.X, r.Max.X, r.Max.Y)
	s.Spot(r, Planet, row.At)
}

const (
	captionUp = 26
	keySide   = 40
	keyStep   = 62
	keyIn     = 30
	keyDown   = 36
	axisEdge  = 4
	tickAway  = 14
)

// key draws the ways of finding by their colours, down from x, y.
func (s *sheet) key(x, y int) {
	const wordX, wordY = 60, 34
	for w, name := range application.WayNames {
		s.Panel(rectAt(x, y+w*keyStep, keySide, keySide), 0, axisEdge, theme.Way(exoplanets.Way(w)), theme.Black)
		s.edged(name, x+wordX, y+w*keyStep+wordY, layout.LabelPx, canvas.Sans, canvas.Start)
	}
}

func rectAt(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

const (
	keyWidth = 430
	keyTall  = keyDown + int(exoplanets.Ways)*keyStep
)

// bars draws how many planets were found in each year, by how they were found,
// with a marker over the year shown (FR-060).
func (s *sheet) bars(at image.Rectangle, b application.Bars) {
	const (
		apart, edge = 3, 2
		every       = 8
		yearDown    = 46
		tip         = 8
		headroom    = 50 // over the tallest bar, for the marker
	)
	s.StyledText(yearsChart, at.Min.X, at.Min.Y-captionUp, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	step := float64(at.Dx()) / float64(len(b.Counts))
	// The bars under the key stay under it, however few are shown.
	top := float64(b.Top) * float64(at.Dy()+headroom) / float64(at.Dy())
	for i := range min(len(b.Counts), int(keyWidth/step)+1) {
		top = max(top, float64(b.Counts[i].Total()*at.Dy())/float64(at.Dy()-keyTall-headroom))
	}
	y := func(n int) float64 { return float64(at.Max.Y) - float64(at.Dy()*n)/top }
	for n := 0; float64(n) <= top; n += b.Each {
		s.thin(at.Min.X, at.Max.X, int(y(n)))
		s.StyledText(application.Count(n), at.Min.X-tickAway, int(y(n))+screensDrop, layout.LeastPx, canvas.Sans, theme.Black, canvas.End)
	}
	for i, ways := range b.Counts {
		x, n := float64(at.Min.X)+float64(i)*step, 0
		for w, found := range ways {
			if found > 0 {
				r := image.Rect(int(x)+apart, int(y(n+found)), int(x+step)-apart, int(y(n)))
				s.Fill(r, theme.Black)
				s.Fill(r.Inset(edge), theme.Way(exoplanets.Way(w)))
				n += found
			}
		}
		year := b.First + i
		if year == b.Year {
			s.marker(x+step/2, y(n)-tip)
		}
		if year%every == 0 {
			s.StyledText(fmt.Sprint(year), int(x+step/2), at.Max.Y+yearDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	s.Line(float64(at.Min.X), float64(at.Max.Y), float64(at.Max.X), float64(at.Max.Y), axisEdge, theme.Black)
	s.key(at.Min.X+keyIn, at.Min.Y+keyDown)
	s.Spot(at, Found, 0)
}

// screensDrop is how far under a tick its small label's baseline sits.
const screensDrop = 11

// dots draws the planets by width and by the length of their years (FR-062).
func (s *sheet) dots(at image.Rectangle, d application.Dots) {
	const (
		radius               = 5
		tickDown, axisDown   = 46, 86
		ringOut, ringW, away = 16, 5, 30
		keyUp                = 24
	)
	x := func(part float64) float64 { return between(at.Min.X, at.Max.X, part) }
	y := func(part float64) float64 { return between(at.Max.Y, at.Min.Y, part) }
	s.StyledText(widthsChart, at.Min.X, at.Min.Y-captionUp, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	s.Panel(at, 0, axisEdge, theme.White, theme.Black)
	for _, t := range d.Scale.Up {
		s.thin(at.Min.X, at.Max.X, int(y(t.At)))
		s.StyledText(t.Name, at.Min.X-tickAway, int(y(t.At))+screensDrop, layout.LeastPx, canvas.Sans, theme.Black, canvas.End)
	}
	for i, t := range d.Scale.Along {
		px, a := int(x(t.At)), canvas.Middle
		s.Fill(image.Rect(px, at.Min.Y, px+ruleWidth, at.Max.Y), theme.Line)
		if i == len(d.Scale.Along)-1 && t.At == 1 {
			a = canvas.End
		}
		s.StyledText(t.Name, px, at.Max.Y+tickDown, layout.LeastPx, canvas.Sans, theme.Black, a)
	}
	s.StyledText(periodsAxis, at.Min.X+at.Dx()/2, at.Max.Y+axisDown, layout.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	for _, dot := range d.Dots {
		s.Disc(x(dot.X), y(dot.Y), radius+1, theme.Black)
	}
	for _, dot := range d.Dots {
		s.Disc(x(dot.X), y(dot.Y), radius, theme.Way(dot.Way))
	}
	for _, m := range d.Marks {
		s.Ring(x(m.X), y(m.Y), ringOut, ringW, theme.Black)
		s.edged(m.Name, int(x(m.X))+away, int(y(m.Y))+tickAway, layout.LabelPx, canvas.SansBold, canvas.Start)
	}
	s.key(at.Max.X-keyWidth, at.Max.Y-keyUp-int(exoplanets.Ways)*keyStep)
}

// Card draws what is known of one planet (FR-064, FR-065).
func (p *Painter) Card(c application.Card, credit string) Drawn {
	s, at := p.sheet(), p.g.Card
	s.head(application.Exoplanets)
	s.orbits(at.Drawing, c)
	s.Block(c.Note, image.Pt(at.Drawing.Min.X, at.NoteY), at.Drawing.Dx(), layout.LabelStep, 3, layout.AxisPx, canvas.Sans)
	s.shrunk(c.Name, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, layout.NamePx, layout.LabelPx)
	y := at.WordsY
	if c.Disputed != "" {
		y = s.warn(c.Disputed, image.Pt(at.X, y), at.Room, 3) + layout.LeastStep
	}
	y = s.facts(c.Facts, at.X, y, at.Room, at.RowStep) - at.RowStep
	if y > at.Back.Min.Y {
		s.Cut = append(s.Cut, "the figures of "+c.Name)
	}
	s.Button(at.Back, fmt.Sprintf(backTo, c.Year), false, ToList, 0)
	return s.foot(application.Exoplanets, credit, at.Back.Max.Y)
}

// orbits draws the circles a star's planets go round it in, the one looked at
// in red, each named on its circle.
func (s *sheet) orbits(box image.Rectangle, c application.Card) {
	const (
		clear              = 130
		star               = 13
		thin, thick        = 4, 10
		first, turn        = -0.6, 2.4 // radians: the names go round so that none lies on another
		nameDown           = 14
		captionIn, capDown = 24, 60
	)
	s.Panel(box, 0, axisEdge, theme.White, theme.Black)
	x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2)
	reach := float64(min(box.Dx(), box.Dy())-clear) / 2
	for _, o := range c.Orbits {
		if o.Chosen {
			s.Ring(x, y, reach*o.Size+thick/2, thick, theme.Marker)
		} else {
			s.Ring(x, y, reach*o.Size+thin/2, thin, theme.Black)
		}
	}
	s.dot(x, y, star, axisEdge, theme.Star)
	for i, o := range c.Orbits {
		sin, cos := math.Sincos(first + float64(i)*turn)
		s.edged(o.Name, int(x+reach*o.Size*cos), int(y+reach*o.Size*sin)+nameDown, layout.LabelPx, canvas.SansBold, canvas.Middle)
	}
	s.edged("Its star: "+c.Star, box.Min.X+captionIn, box.Min.Y+capDown, layout.LabelPx, canvas.Sans, canvas.Start)
}
