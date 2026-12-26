package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	runLabel   = "Run"
	stopLabel  = "Stop"
	stepsLabel = "Arrows and Run move by"
)

var stepLabels = [planets.Steps]string{"Day", "Month", "Year"}

// Solar draws the Solar System's page on one date, else on two (FR-040 to
// FR-051).
func (p *Painter) Solar(of application.SolarPage, credit, says string) Drawn {
	s := p.sheet()
	s.head(application.Solar)
	s.when(of.Heading)
	if len(of.Maps) > 1 {
		return s.foot(application.Solar, credit, s.pair(of))
	}
	at := p.g.Solar
	s.planets(at.Map, of.Maps[0])
	s.views(at.Map, of.Views)
	s.years(at.Years, of)

	s.title(at.Column, of.Title)
	px, step := layout.ReadPx, layout.Step
	if len(s.Wrapped(of.Words, at.Room, at.Lines+1, px, canvas.Sans)) > at.Lines {
		px, step = layout.LongPx, layout.LongStep
	}
	const most = 9
	y := s.Block(of.Words, image.Pt(at.X, at.WordsY), at.Room, step, most, px, canvas.Sans) + at.RowGap
	y = s.facts(of.Facts, at.X, y, at.Room, at.RowStep)
	low := s.reading(at.Read, y, "", says)
	run := runLabel
	if of.Running {
		run = stopLabel
	}
	s.Button(at.Run.Add(image.Pt(0, y-readingUp)), run, of.Running, Run, 0)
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
		s.planets(at.Maps[i], m)
		c := at.Lines[i]
		if s.g.Wide() {
			s.edged(m.Date, at.Maps[i].Min.X+layout.Margin, at.Maps[i].Min.Y+layout.NamePx, layout.ReadPx, canvas.SansBold, canvas.Start)
			s.Block(m.Line, image.Pt(c.X, c.WordsY), c.Room, layout.LabelStep, 2, layout.LabelPx, canvas.Sans)
			continue
		}
		s.StyledText(m.Date, c.X, c.WordsY, layout.ReadPx, canvas.SansBold, theme.Black, canvas.Start)
		s.Block(m.Line, image.Pt(c.X, c.WordsY+layout.NamePx+layout.Margin), c.Room, layout.Step, 4, layout.ReadPx, canvas.Sans)
	}
	s.views(at.Maps[len(at.Maps)-1], of.Views)
	s.years(at.Years, of)
	s.Button(at.One, aloneLabel, false, Alone, 0)
	return s.steps(at.Steps, 0, of.Step)
}

// views draws the buttons that choose the view on a map (FR-042).
func (s *sheet) views(m image.Rectangle, of []application.Choice) {
	for i, v := range of {
		s.pressed(layout.MapButton(m, i), v, layout.ChoicePx, View, i)
	}
}

// years draws the line of years with a marker on each date shown (FR-044) and
// the first day held and the last at its ends (FR-052).
func (s *sheet) years(at layout.Years, of application.SolarPage) {
	const (
		every, named    = 25, 50
		past            = 46 // an end's words reach this far beyond the line
		width, tickEdge = 6, 4
		half, down      = 14, 54
		tip             = 4
	)
	y := float64(at.Y)
	s.Line(float64(at.Left), y, float64(at.Right), y, width, theme.Black)
	for year := planets.FirstYear; year <= planets.LastYear; year += every {
		x := between(at.Left, at.Right, float64(year-planets.FirstYear)/float64(planets.LastYear-planets.FirstYear))
		s.Line(x, y-half, x, y+half, tickEdge, theme.Black)
		if year%named == 0 && year != planets.FirstYear && year != planets.LastYear {
			s.StyledText(fmt.Sprint(year), int(x), at.Y+down, layout.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	s.StyledText(of.Ends[0], at.Left-past, at.Y+down, layout.AxisPx, canvas.SansBold, theme.Black, canvas.Start)
	s.StyledText(of.Ends[1], at.Right+past, at.Y+down, layout.AxisPx, canvas.SansBold, theme.Black, canvas.End)
	for _, m := range of.Years {
		s.marker(between(at.Left, at.Right, m), y-tip)
	}
	s.Spot(at.Box(), Year, 0)
}
