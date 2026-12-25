package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	readLabel  = "Read about it"
	aloneLabel = "Show one only"
	sizeChart  = "How big it was"
	madeChart  = "What it was made of"
)

// History draws the cosmic history's page (FR-020 to FR-029). says is what came
// of asking for an article, empty for nothing.
func (p *Painter) History(h application.HistoryPage, c application.Charts, credit, says string) Drawn {
	s, at := p.sheet(), p.g.History
	s.head(application.History)
	s.when(h.Heading)
	s.charts(at, c, h.Marks)
	if len(h.Both) > 0 {
		return s.foot(application.History, credit, s.both(at, h.Both))
	}
	y := s.words(at.Column, h.Title, h.Words) + layout.Step + at.RowGap
	if h.Note != "" {
		y = s.said(h.Note, at.X, y, at.Room)
	}
	y = s.facts(h.Facts, at.X, y, at.Room, at.RowStep)
	return s.foot(application.History, credit, s.reading(at.Read, y, application.TapCharts, says))
}

// reading draws the button that opens an article under the baseline before y,
// with what is said of it beneath, else hint; it answers how far down that goes.
func (s *sheet) reading(button image.Rectangle, y int, hint, says string) int {
	const up, down, hintLines = 30, 46, 2
	r := button.Add(image.Pt(0, y-up))
	s.Button(r, readLabel, false, Read, 0)
	under := image.Pt(r.Min.X, r.Max.Y+down)
	switch {
	case says != "":
		return s.warn(says, under, s.g.Width-layout.Margin-r.Min.X, 2) - layout.LabelStep
	case hint == "" || under.Y+(hintLines-1)*layout.LabelStep > s.g.Foot():
		return r.Max.Y
	}
	return s.Block(hint, under, button.Dx(), layout.LabelStep, hintLines, layout.AxisPx, canvas.Sans) - layout.LabelStep
}

// both draws two times' figures side by side (FR-029).
func (s *sheet) both(at layout.History, of []application.Moment) int {
	const apart, nameUp, ruleUp, over = 30, 56, 104, 14
	room := (at.Room - apart) / len(of)
	x := func(i int) int { return at.X + i*(room+apart) }
	y := 0
	for i, m := range of {
		y = max(y, s.Block(m.When, image.Pt(x(i), at.TitleY), room, layout.Step, 4, layout.ReadPx, canvas.SansBold))
	}
	for f, fact := range of[0].Facts {
		y += layout.AxisPx
		s.thin(at.X, at.X+at.Room, y+nameUp-ruleUp)
		s.StyledText(fact.Name, at.X, y, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start)
		next := 0
		for i, m := range of {
			next = max(next, s.Block(m.Facts[f].Value, image.Pt(x(i), y+nameUp), room, layout.Step, 3, layout.ReadPx, canvas.SansBold))
		}
		y = next
	}
	r := at.Read.Add(image.Pt(0, y-layout.LabelPx+over))
	s.Button(r, aloneLabel, false, Alone, 0)
	return r.Max.Y
}

// charts draws the universe's size, its epochs and what it was made of along
// one line of time, with a marker at each of marks (FR-020, FR-021).
func (s *sheet) charts(at layout.History, c application.Charts, marks []float64) {
	const (
		captionUp         = 19
		inside, top       = 14, 20 // from the box to the curve
		curveWidth, edge  = 10, 4
		tickTall          = 14
		tickDown          = 48
		lastTickIn        = 40 // so that today's label stays on the page
		markWidth         = 6
		markDown          = 44 // the marker is in the box, under the caption
		epochDown         = 40
		radiationX, madeY = 0.32, 0.55
		matterX           = 0.79
		darkIn, darkUp    = 16, 18
	)
	x := func(along float64) float64 { return between(at.Size.Min.X, at.Size.Max.X, along) }

	s.Panel(at.Size, 0, edge, theme.White, theme.Black)
	height := func(h float64) float64 { return between(at.Size.Max.Y-inside, at.Size.Min.Y+top, h) }
	var curve line
	for _, p := range c.Curve {
		curve = append(curve, [2]float64{x(p.Along), height(p.Height)})
	}
	screens.Strokes(s.Canvas, theme.Size, curveWidth, curve)
	for _, t := range c.Sizes {
		s.StyledText(t.Name, at.Size.Min.X-inside, int(height(t.At))+inside, layout.LeastPx, canvas.Sans, theme.Black, canvas.End)
	}

	for i, e := range c.Epochs {
		r := image.Rect(int(x(e.From)), at.Epochs.Min.Y, int(x(e.To)), at.Epochs.Max.Y)
		s.Panel(r, 0, edge, theme.Epochs[i], theme.Black)
		s.label(e.Name, r.Min.X+r.Dx()/2, r.Min.Y+epochDown, r.Dx()-edge, layout.LeastPx, canvas.SansBold, canvas.Middle)
	}

	made := at.Made
	s.Fill(made, theme.Radiation)
	under := func(share func(application.Sample) float64) (area, over line) {
		for _, p := range c.Curve {
			over = append(over, [2]float64{x(p.Along), between(made.Min.Y, made.Max.Y, share(p))})
		}
		foot := float64(made.Max.Y)
		return append(append(line{}, over...), [2]float64{x(1), foot}, [2]float64{x(0), foot}), over
	}
	matter, matterTop := under(func(p application.Sample) float64 { return p.Radiation })
	dark, darkTop := under(func(p application.Sample) float64 { return p.Radiation + p.Matter })
	s.Polygon(matter, theme.Matter)
	s.Polygon(dark, theme.Dark)
	screens.Strokes(s.Canvas, theme.Black, edge, matterTop, darkTop)
	s.Panel(made, 0, edge, nil, theme.Black)

	for i, t := range c.Ticks {
		px := x(t.At)
		s.Line(px, float64(made.Max.Y), px, float64(made.Max.Y+tickTall), edge, theme.Black)
		if i == len(c.Ticks)-1 {
			px -= lastTickIn
		}
		s.StyledText(t.Name, int(px), made.Max.Y+tickDown, layout.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range marks {
		s.Line(x(m), float64(at.Size.Min.Y), x(m), float64(made.Max.Y), markWidth, theme.Black)
		s.marker(x(m), float64(at.Size.Min.Y+markDown))
	}
	// The names go over the markers, which would cross them out.
	mid := int(between(made.Min.Y, made.Max.Y, madeY))
	s.edged(sizeChart, at.Size.Min.X, at.Size.Min.Y-captionUp, layout.LabelPx, canvas.SansBold, canvas.Start)
	s.edged(madeChart, made.Min.X, made.Min.Y-captionUp, layout.LabelPx, canvas.SansBold, canvas.Start)
	s.edged("Radiation", int(x(radiationX)), mid, layout.LabelPx, canvas.SansBold, canvas.Middle)
	s.edged("Matter", int(x(matterX)), mid, layout.LabelPx, canvas.SansBold, canvas.Middle)
	s.edged("Dark energy", made.Max.X-darkIn, made.Max.Y-darkUp, layout.LeastPx, canvas.SansBold, canvas.End)
	s.Spot(image.Rect(at.Size.Min.X, at.Size.Min.Y, at.Size.Max.X+1, made.Max.Y), Chart, 0)
}
