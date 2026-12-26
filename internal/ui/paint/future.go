package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Future draws the far future: the bands of the time ahead, the list of what
// comes and what is told of one (FR-140, FR-141). says is what came of asking for
// its article, empty for nothing.
func (p *Painter) Future(of application.FuturePage, credit, says string) Drawn {
	const inDown, gap = 6, 20
	s, at := p.sheet(), p.g.Future
	s.titled(application.Future.String(), of.Kind)
	for i, b := range of.Bands {
		s.band(at.Line.X, at.BandsY[i], at.Line.Room, b, of.Rows)
	}
	s.comings(at, of.Rows)

	title := at.Title
	y := title.Y
	if at.Beside {
		in := s.StyledWidth(of.In, at.In.Px, canvas.Sans)
		s.shrunk(of.Title, title.Point, title.Room-in-gap, canvas.SansBold, canvas.Start, title.Px, layout.LabelPx)
		s.label(of.In, title.X+title.Room, y, title.Room, at.In.Px, canvas.Sans, canvas.End)
	} else {
		y = s.Block(of.Title, title.Point, title.Room, title.Step, title.Most, title.Px, canvas.SansBold)
		s.shrunk(of.In, image.Pt(title.X, y+inDown), title.Room, canvas.Sans, canvas.Start, at.In.Px, layout.LabelPx)
	}
	told := func(words string, how layout.Next, st canvas.Style) {
		y = s.Block(words, image.Pt(title.X, y+how.Down), title.Room, how.Step, how.Most, how.Px, st)
	}
	told(of.Words, at.Words, canvas.Sans)
	if of.Doubt != "" {
		told(of.Doubt, at.Doubt, canvas.Sans)
	}
	if len(of.Facts) > 0 {
		y = s.facts(of.Facts, title.X, y+at.Facts.Down, title.Room, at.Facts.Step)
	}
	if says != "" {
		y = s.warned(says, image.Pt(title.X, y+at.Note.Down), title.Room, at.Note.Step, at.Note.Most, at.Note.Px)
	} else {
		told(of.Note, at.Note, canvas.Sans)
	}
	s.above(of.Title, y-at.Note.Step, at.Read)
	s.Button(at.Read, readLabel, false, Read, 0)
	s.stepped(at.Arrows, at.Count, of.Turning)
	return s.footed(controls[application.Future], of.Title, credit, at.Arrows[0].Max.Y)
}

// above notes as cut a column whose last baseline is y where that is on what is
// under it.
func (s *sheet) above(name string, y int, under image.Rectangle) {
	if over := y - under.Min.Y; over > 0 {
		s.Cut = append(s.Cut, name+" is over its button by "+strconv.Itoa(over)+" px")
	}
}

// ages are the colours of the ages to come and of the words on them.
var ages = []struct{ ground, ink color.Color }{{theme.Shining, theme.Black}, {theme.Embers, theme.Black}, {theme.Holes, theme.White}}

// band draws a part of the time ahead from y down: what comes over the ages and
// the years under them.
func (s *sheet) band(x, y, room int, of application.Band, rows []application.ComingRow) {
	const (
		titleUp                   = 18
		eventsDown, reach, edge   = 34, 26, 5
		apart, stem, numberDown   = 58, 4, 13
		top, tall, nameDown, side = 92, 74, 50, 8
		tick, tickWide, yearDown  = 14, 3, 50
		lastAt                    = 0.976 // so that the last year stays on the page
	)
	s.label(of.Title, x, y-titleUp, room, layout.LabelPx, canvas.SansBold, canvas.Start)
	bar := y + top
	at := func(along float64) float64 { return between(x, x+room, along) }
	for _, a := range of.Ages {
		r := image.Rect(int(at(a.From)), bar, int(at(a.To)), bar+tall)
		s.Panel(r, 0, ruleWidth, ages[a.At].ground, theme.Black)
		if a.Name != "" {
			s.Fit(a.Name, r.Dx()-side, 1, layout.ComingPx, canvas.SansBold)
			s.StyledText(a.Name, r.Min.X+r.Dx()/2, bar+nameDown, layout.ComingPx, canvas.SansBold, ages[a.At].ink, canvas.Middle)
		}
	}
	for _, t := range of.Ticks {
		tx := at(math.Min(t.At, lastAt))
		screens.Strokes(s.Canvas, theme.Black, tickWide, line{{tx, float64(bar + tall)}, {tx, float64(bar + tall + tick)}})
		s.StyledText(t.Name, int(tx), bar+tall+yearDown, layout.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	last := math.Inf(-1)
	for _, m := range of.Marks {
		tx, col := at(m.Along), color.Color(theme.White)
		last = math.Max(tx, last+apart)
		if rows[m.At].On {
			col = theme.Marker
		}
		ey := float64(y + eventsDown)
		screens.Strokes(s.Canvas, theme.Black, stem, line{{last, ey}, {tx, float64(bar)}})
		s.dot(last, ey, reach, edge, col)
		s.shrunk(strconv.Itoa(m.At+1), image.Pt(int(last), y+eventsDown+numberDown), 2*(reach-edge)+1, canvas.SansBold, canvas.Middle, layout.AxisPx, layout.LeastPx)
		s.Spot(squareAt(last, ey, reach), Look, m.At)
	}
}

// comings draws the list of what is ahead, what is told of in white on black.
func (s *sheet) comings(at layout.Future, rows []application.ComingRow) {
	const numberEnd, whenAt, nameAt, inside = 32, 60, 390, 10
	for i, r := range rows {
		box, y, ink := at.Coming(i), at.RowsY+i*layout.ComingStep, theme.Black
		if r.On {
			s.Fill(box, theme.Black)
			ink = theme.White
		}
		s.Fit(r.When, nameAt-whenAt-inside, 1, layout.ComingPx, canvas.Sans)
		s.Fit(r.Name, at.Line.Room-nameAt, 1, layout.ComingPx, canvas.SansBold)
		s.StyledText(strconv.Itoa(i+1), at.Line.X+numberEnd, y, layout.ComingPx, canvas.SansBold, ink, canvas.End)
		s.StyledText(r.When, at.Line.X+whenAt, y, layout.ComingPx, canvas.Sans, ink, canvas.Start)
		s.StyledText(r.Name, at.Line.X+nameAt, y, layout.ComingPx, canvas.SansBold, ink, canvas.Start)
		s.Spot(box, Look, i)
	}
}

// cooling draws a star going out, for the front page.
func (s *sheet) cooling(r image.Rectangle) {
	const first, apart, tall, wide, shrinks, edge = 0.1, 0.2, 0.2, 0.1, 0.12, 4
	largest := math.Min(float64(r.Dy())*tall, float64(r.Dx())*wide)
	for i, col := range theme.Cooling {
		s.dot(between(r.Min.X, r.Max.X, first+apart*float64(i)), float64(r.Min.Y+r.Dy()/2), largest*(1-shrinks*float64(i)), edge, col)
	}
}
