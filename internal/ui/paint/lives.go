package paint

import (
	"fmt"
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	oneLife  = "Brightness and temperature through its life"
	twoLives = "Brightness and temperature through their lives"
	heatAxis = "surface temperature in K"
	massOf   = "Mass: "
)

// Weighed is the star and whether -1 for less or 1 for more that a Weigh is of.
func Weighed(at int) (star, n int) { return at / 2, at%2*2 - 1 }

// Lives draws the life of a star (FR-080 to FR-084), else two side by side
// (FR-085). says is what came of asking for an article, empty for nothing.
func (p *Painter) Lives(of application.LivesPage, credit, says string) Drawn {
	s, at, title := p.sheet(), p.g.Lives.One, oneLife
	if len(of.Tracks) > 1 {
		at, title = p.g.Lives.Two, twoLives
	}
	s.head(application.Lives)
	s.when(of.Heading)
	s.tracks(at.Chart, of, title)
	s.ages(at, of)
	for i, m := range of.Masses {
		s.mass(at.Masses[i], m, i, len(of.Masses) == 1)
	}
	s.twoStars(at.Box, of.Pair)
	note := of.Note
	if says != "" {
		note = says
	}
	s.noted(note, at.Note)
	if len(of.Tracks) > 1 {
		s.table(at, of)
		s.Button(at.Button, aloneLabel, false, Alone, 0)
	} else {
		s.oneStar(at, of)
		s.Button(at.Button, readLabel, false, Read, 0)
	}
	return s.foot(application.Lives, credit, at.Button.Max.Y)
}

// sized is the first of sizes that room holds words in, else the last.
func (s *sheet) sized(words string, room int, sizes []layout.Size) (size layout.Size) {
	for _, size = range sizes {
		if len(s.Wrapped(words, room, size.Most+1, size.Px, canvas.Sans)) <= size.Most {
			break
		}
	}
	return size
}

// noted says something in the colour of notes.
func (s *sheet) noted(words string, at layout.Said) {
	s.warned(words, at.Point, at.Room, at.Step, at.Most, at.Px)
}

// tracks draws brightness against heat, the hotter to the left, with the way
// each star goes over it.
func (s *sheet) tracks(at image.Rectangle, of application.LivesPage, title string) {
	const (
		titleUp, edge, grid   = 20, 4, 2
		tickDown, endsDown    = 50, 94
		axisIn, axisDown      = 16, 40
		under, over           = 16, 8
		mark, markEdge, today = 22, 6, 13
		todayEdge             = 5
		todayDown             = 40 // of its name, off the track of a star like it
	)
	x := func(along float64) float64 { return between(at.Min.X, at.Max.X, along) }
	y := func(down float64) float64 { return between(at.Min.Y, at.Max.Y, down) }
	s.StyledText(title, at.Min.X, at.Min.Y-titleUp, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	s.Fill(at, theme.White)
	for _, t := range of.Heats {
		s.Fill(rectAt(int(x(t.At)), at.Min.Y, grid, at.Dy()), theme.Line)
		s.StyledText(t.Name, int(x(t.At)), at.Max.Y+tickDown, layout.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, t := range of.Lights {
		s.Fill(rectAt(at.Min.X, int(y(1-t.At)), at.Dx(), grid), theme.Line)
		s.label(t.Name, at.Min.X-tickAway, int(y(1-t.At))+screensDrop, at.Min.X-tickAway, layout.LeastPx, canvas.Sans, canvas.End)
	}
	s.Panel(at, 0, edge, nil, theme.Black)
	s.StyledText(hotter, at.Min.X, at.Max.Y+endsDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start)
	s.StyledText(heatAxis, at.Min.X+at.Dx()/2, at.Max.Y+endsDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	s.StyledText(cooler, at.Max.X, at.Max.Y+endsDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.End)

	place := func(p application.Spot) [2]float64 { return [2]float64{x(p.Across), y(p.Down)} }
	for _, t := range of.Tracks {
		var way line
		for _, p := range t.Way {
			way = append(way, place(p))
		}
		screens.Strokes(s.Canvas, theme.Black, under, way)
		for from := 0; from < len(way)-1; {
			to := from + 1
			for to < len(way)-1 && t.Way[to].Class == t.Way[from].Class {
				to++
			}
			screens.Strokes(s.Canvas, theme.Class(t.Way[from].Class), over, way[from:to+1])
			from = to
		}
	}
	// The axis is named in its upper corner, else in its lower where a track is.
	named := rectAt(at.Min.X, at.Min.Y, s.StyledWidth(lightAxis, layout.LeastPx, canvas.Sans)+2*axisIn, axisDown+under)
	down := axisDown
	for _, t := range of.Tracks {
		for _, p := range t.Way {
			if q := place(p); image.Pt(int(q[0]), int(q[1])).In(named) {
				down = at.Dy() - axisIn
			}
		}
	}
	s.edged(lightAxis, at.Min.X+axisIn, at.Min.Y+down, layout.LeastPx, canvas.Sans, canvas.Start)
	var names []name
	for _, t := range of.Tracks {
		if t.At != nil {
			p := place(*t.At)
			s.dot(p[0], p[1], mark, markEdge, theme.Class(t.At.Class))
			names = append(names, name{t.Name, p, *t.At})
		}
	}
	if of.Today != nil {
		p := place(*of.Today)
		s.dot(p[0], p[1], today, todayEdge, theme.Sun)
		p[1] += todayDown
		names = append(names, name{application.TodayName, p, *of.Today})
	}
	s.names(names)
}

// name is what a mark on the chart is called.
type name struct {
	said string
	at   [2]float64
	spot application.Spot
}

// names writes each mark's name on the side with more room; two that would lie
// on each other move apart, the upper up.
func (s *sheet) names(all []name) {
	const away, drop, tall, half, half2 = 36, 14, 48, 0.5, 2
	kept := all[:0]
	for _, n := range all {
		if n.said != "" {
			kept = append(kept, n)
		}
	}
	down := make([]int, len(kept))
	if len(kept) == 2 {
		if off := kept[1].at[1] - kept[0].at[1]; math.Abs(off) < tall {
			move := int(tall-math.Abs(off)) / half2
			down = []int{-move, move}
			if off < 0 {
				down = []int{move, -move}
			}
		}
	}
	for i, n := range kept {
		x, anchor := int(n.at[0])+away, canvas.Start
		if n.spot.Across > half {
			x, anchor = int(n.at[0])-away, canvas.End
		}
		s.edged(n.said, x, int(n.at[1])+drop+down[i], layout.LabelPx, canvas.SansBold, anchor)
	}
}

// ages draws the line of ages with the stages of the one star and the age shown.
func (s *sheet) ages(at layout.Life, of application.LivesPage) {
	const (
		width, tickEdge, half = 6, 4, 12
		down, px              = 48, 34
		stage, stageEdge, tip = 11, 5, 8
	)
	from, to := at.Chart.Min.X, at.Chart.Max.X
	y := float64(at.AgesY)
	s.Line(float64(from), y, float64(to), y, width, theme.Black)
	for _, t := range of.Ages {
		x := between(from, to, t.At)
		s.Line(x, y-half, x, y+half, tickEdge, theme.Black)
		wide := s.StyledWidth(t.Name, px, canvas.Sans) / 2
		s.StyledText(t.Name, min(max(int(x), from+wide), to-wide), at.AgesY+down, px, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, a := range of.Stages {
		s.dot(between(from, to, a), y, stage, stageEdge, theme.White)
	}
	s.marker(between(from, to, of.Now), y-tip)
	s.Spot(at.LifeAges(), Age, 0)
}

// mass draws what chooses a star's mass: a button for less and one for more with
// the mass between (FR-082).
func (s *sheet) mass(r image.Rectangle, m application.MassChoice, star int, alone bool) {
	const edge, stroke, arm, nameUp, ofUp, inside = 4, 9, 22, 48, 14, 8
	less, more := layout.MassEnds(r)
	for n, b := range []image.Rectangle{less, more} {
		col, leads := theme.Black, m.Less
		if n == 1 {
			leads = m.More
		}
		if !leads {
			col = theme.Line
		}
		s.Panel(b, 0, edge, theme.White, col)
		x, y := float64(b.Min.X+b.Dx()/2), float64(b.Min.Y+b.Dy()/2)
		s.Line(x-arm, y, x+arm, y, stroke, col)
		if n == 1 {
			s.Line(x, y-arm, x, y+arm, stroke, col)
		}
		if leads {
			s.Spot(b, Weigh, star*2+n)
		}
	}
	name := m.Name
	if alone {
		name = massOf + name
	}
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-less.Dx()-more.Dx()-inside-inside
	s.shrunk(name, image.Pt(mid, r.Max.Y-nameUp), room, canvas.SansBold, canvas.Middle, layout.ReadPx, layout.LabelPx)
	s.label(m.Of, mid, r.Max.Y-ofUp, room, layout.LeastPx, canvas.Sans, canvas.Middle)
}

// twoStars draws the two at one scale over their names; one that is not there
// has its name alone.
func (s *sheet) twoStars(box image.Rectangle, of [2]application.StarDrawn) {
	const (
		edge, dotEdge  = 4, 5
		nameUp, noteAt = 24, 40
		over, foot     = 54, 76
		side, slot     = 20, 200 // slot is what a name needs
		smallest       = 3
	)
	s.Panel(box, 0, edge, theme.White, theme.Black)
	wide := float64(box.Dx() - 3*side)
	widest, both := max(of[0].Width, of[1].Width), of[0].Width+of[1].Width
	if both == 0 {
		widest, both = 1, 1
	}
	r := min(float64(box.Dy()-over-foot)/2, (wide-slot)/2, wide*widest/both/2)
	var radii, slots [2]float64
	for i, one := range of {
		radii[i] = r * one.Width / widest
		slots[i] = max(2*radii[i], slot)
	}
	x, y := float64(box.Min.X), float64(box.Min.Y+over)+float64(box.Dy()-over-foot)/2
	apart := (float64(box.Dx()) - slots[0] - slots[1]) / 3
	for i, one := range of {
		x += apart + slots[i]/2
		if one.Width > 0 {
			rim := float64(dotEdge)
			if radii[i] < smallest {
				s.label(application.TooSmall, box.Min.X+box.Dx()/2, box.Min.Y+noteAt, box.Dx()-side-side, layout.LeastPx, canvas.Sans, canvas.Middle)
				radii[i] = smallest
			}
			if radii[i] <= rim+smallest {
				rim = 1
			}
			s.dot(x, y, radii[i], rim, theme.Class(one.Class))
		}
		s.StyledText(one.Name, int(x), box.Max.Y-nameUp, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Middle)
		x += slots[i] / 2
	}
}

// oneStar draws what is said of one star with its figures.
func (s *sheet) oneStar(at layout.Life, of application.LivesPage) {
	const factGap, apart = 24, 14
	s.shrunk(of.Title, image.Pt(at.FactsX, at.TitleY), at.FactsRoom, canvas.SansBold, canvas.Start, layout.ReadPx, layout.LabelPx)
	size := s.sized(of.Words, at.Room, at.Sizes)
	y := s.Block(of.Words, image.Pt(at.X, at.WordsY), at.Room, size.Step, size.Most, size.Px, canvas.Sans) + factGap
	if at.FactsY > 0 {
		y = at.FactsY
	}
	low := s.figures(of.Facts, at.FactsX, y, at.FactsRoom, at.FactStep, layout.LongPx) - at.FactStep + apart
	if at.FactsY == 0 && low > at.Button.Min.Y {
		s.Cut = append(s.Cut, fmt.Sprintf("what is said of a star by %d px", low-at.Button.Min.Y))
	}
}

// table draws two stars' figures side by side.
func (s *sheet) table(at layout.Life, of application.LivesPage) {
	const first, headDown, ruleDown, unitsUp, unitsPx, apart = 0.64, 74, 20, 12, 34, 20
	ends := [2]int{at.FactsX + int(first*float64(at.FactsRoom)), at.FactsX + at.FactsRoom}
	y := at.FactsY
	for i, one := range of.Pair {
		s.StyledText(one.Name, ends[i], y, layout.LabelPx, canvas.SansBold, theme.Black, canvas.End)
	}
	y += headDown
	for _, row := range of.Compared {
		s.StyledText(row.Name, at.FactsX, y, layout.LongPx, canvas.Sans, theme.Black, canvas.Start)
		from := at.FactsX + s.StyledWidth(row.Name, layout.LongPx, canvas.Sans)
		for i, v := range row.Of {
			s.shrunk(v, image.Pt(ends[i], y), ends[i]-from-apart, canvas.SansBold, canvas.End, layout.LongPx, layout.LeastPx)
			from = ends[i]
		}
		s.thin(at.FactsX, ends[1], y+ruleDown)
		y += at.FactStep
	}
	s.label(of.Units, at.FactsX, y-unitsUp, at.FactsRoom, unitsPx, canvas.Sans, canvas.Start)
}

// swelling draws a star like the Sun with the red giant it becomes, on the front
// page's tile.
func (s *sheet) swelling(r image.Rectangle) {
	const edge, apart = 5, 0.07 // of the drawing's width
	of := []struct {
		size  float64 // beside the drawing's height
		class stars.Class
	}{{0.14, stars.G}, {0.24, stars.K}, {0.48, stars.K}, {0.96, stars.M}}
	gap, wide := apart*float64(r.Dx()), 0.0
	for _, o := range of {
		wide += o.size
	}
	scale := min(float64(r.Dy()), (float64(r.Dx())-gap*float64(len(of)-1))/wide)
	x := float64(r.Min.X) + (float64(r.Dx())-gap*float64(len(of)-1)-scale*wide)/2
	for _, o := range of {
		half := o.size * scale / 2
		s.dot(x+half, float64(r.Min.Y+r.Dy()/2), half, edge, theme.Class(o.class))
		x += 2*half + gap
	}
}
