package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	changeLabel = "Change"
	movesLabel  = "Arrows move by"
	skyButtonPx = 46
	skyStepPx   = 48
)

// Sky draws the sky over a place (FR-164), else what rises and sets there on a day
// (FR-165). says is what came of asking for the article, empty for nothing.
func (p *Painter) Sky(of application.SkyPage, credit, says string) Drawn {
	s := p.sheet()
	s.head(application.Sky)
	s.when(of.Heading)
	if of.Rising {
		s.rising(of)
		return s.foot(application.Sky, credit, p.g.Rising.NoteY)
	}
	at := p.g.Sky
	s.dome(at.Box, of)
	s.label(movesLabel, at.Moves.X, at.Moves.Y, at.Moves.Room, at.Moves.Px, canvas.Sans, canvas.Start)
	s.choices(at.Steps, of.Steps, skyStepPx, Stride)
	names := []string{of.Place.Name}
	if at.In.Room == 0 {
		names = []string{of.Place.Short(), of.Place.Name}
	} else {
		s.placeName(at.In, canvas.Sans, of.Place.In)
	}
	s.placed(at.Views, at.Place, at.Change, of.Views, names...)

	s.label(of.Title, at.Title.X, at.Title.Y, at.Title.Room, at.Title.Px, canvas.SansBold, canvas.Start)
	y := at.FactsY
	if len(at.Words) > 0 {
		const down = 26
		size := s.sized(of.Words, at.Room, at.Words)
		y = s.Block(of.Words, image.Pt(at.Title.X, at.WordsY), at.Room, size.Step, size.Most, size.Px, canvas.Sans) + down
	}
	next := y
	apart := at.Room - at.FactsAcross*at.FactsRoom
	for i, f := range of.Facts {
		column := i % at.FactsAcross
		next = s.figures([]application.Fact{f}, at.Title.X+column*(at.FactsRoom+apart), y, at.FactsRoom, at.FactsStep, at.FactsPx)
		if column == at.FactsAcross-1 {
			y = next
		}
	}
	note := layout.Said{Point: image.Pt(at.Title.X, next+at.Note.Down), Room: at.Room, Size: at.Note.Size}
	if says != "" {
		s.noted(says, note)
	} else {
		s.Block(of.Note, note.Point, note.Room, note.Step, note.Most, note.Px, canvas.Sans)
	}
	low := note.Y + (len(s.Wrapped(of.Note, note.Room, note.Most, note.Px, canvas.Sans))-1)*note.Step
	if at.Read.Min.Y > at.Title.Y {
		s.above(of.Title, low, at.Read)
	}
	s.Button(at.Read, readLabel, false, Read, 0)
	return s.foot(application.Sky, credit, max(low, at.Read.Max.Y))
}

// placed draws the buttons of the sky's two pages with the place's name and the one
// that changes it.
func (s *sheet) placed(views []image.Rectangle, at layout.Named, change image.Rectangle, of []application.Choice, names ...string) {
	s.choices(views, of, skyButtonPx, View)
	s.placeName(at, canvas.SansBold, names...)
	s.pressed(change, application.Choice{Name: changeLabel}, skyButtonPx, Place, 0)
}

// placeName writes the first of a place's names that a size of its line holds, about
// the middle of it.
func (s *sheet) placeName(at layout.Named, st canvas.Style, names ...string) {
	const rise, half = 0.36, 2.0 // how far under the middle of a letter its baseline is
	var lines []string
	var size layout.Size
	fits := false
	for _, name := range names {
		for _, size = range at.Sizes {
			lines = s.Wrapped(name, at.Room, size.Most+1, size.Px, st)
			if fits = len(lines) <= size.Most; fits {
				break
			}
		}
		if fits {
			break
		}
	}
	if !fits {
		s.Fit(names[len(names)-1], at.Room, size.Most, size.Px, st)
	}
	y := at.Middle + int(rise*float64(size.Px)-float64((len(lines)-1)*size.Step)/half)
	for i, l := range lines[:min(len(lines), size.Most)] {
		s.label(l, at.X, y+i*size.Step, at.Room, size.Px, st, canvas.Start)
	}
}

// Sizes of what is drawn on the sky, half their widths.
const (
	planetHalf, discHalf = 14.0, 21.0 // discHalf is the Sun's and the Moon's
	chosenHalf           = 26.0
	chosenLarge          = 33.0 // round the Sun or the Moon
)

// dome draws the sky: overhead in the middle, the horizon round it, north at the
// top and the east on the left.
func (s *sheet) dome(box image.Rectangle, of application.SkyPage) {
	const (
		edge, inside, half = 62, 6, 2.0
		horizon, thin      = 6, 2
		windPx, windOut    = 42, 14
		windUnder, windMid = 44, 14
		smallest, grows    = 1.8, 2.3
		bend               = 0.85
		namePx, starNamePx = layout.LabelPx, layout.LeastPx
		ringWide           = 6
	)
	s.Panel(box, 0, markEdge, theme.White, theme.Black)
	x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2)
	r := float64(box.Dy())/half - edge
	on := func(at [2]float64) (float64, float64) { return x + r*at[0], y - r*at[1] }
	names := labels{s: s, within: box.Inset(inside), px: namePx}

	s.Ring(x, y, r, horizon, theme.Black)
	for _, part := range []float64{1.0 / 3, 2.0 / 3} { // 60 and 30 degrees up
		screens.Strokes(s.Canvas, theme.Line, thin, dashes(circle([2]float64{x, y}, part*r))...)
	}
	wind := func(words string, wx, wy float64, a canvas.Anchor) {
		end := s.StyledText(words, int(wx), int(wy), windPx, canvas.SansBold, theme.Black, a)
		names.take(image.Rect(end-s.StyledWidth(words, windPx, canvas.SansBold), int(wy)-windPx, end, int(wy)))
	}
	wind("North", x, y-r-windOut, canvas.Middle)
	wind("South", x, y+r+windUnder, canvas.Middle)
	wind("East", x-r-windOut, y+windMid, canvas.End)
	wind("West", x+r+windOut, y+windMid, canvas.Start)

	dot := func(seen float64) float64 { return smallest + grows*math.Pow(sky.Faintest-seen, bend) }
	for _, star := range of.Stars {
		sx, sy := on(star.At)
		s.Disc(sx, sy, dot(star.Seen), theme.Black)
	}
	marks, about := make([][2]float64, len(of.Bodies)), make([]image.Rectangle, len(of.Bodies))
	for i, b := range of.Bodies {
		bx, by := on(b.At)
		size, ring := planetHalf, chosenHalf
		if b.Body == sky.Sun || b.Body == sky.Moon {
			size, ring = discHalf, chosenLarge
		}
		marks[i], about[i] = [2]float64{bx, by}, squareAt(bx, by, size)
		if b.Chosen {
			s.Ring(bx, by, ring, ringWide, theme.Black)
			about[i] = squareAt(bx, by, ring+ringWide)
		}
		if b.Body == sky.Moon {
			s.moon(bx, by, of.Moon)
		} else {
			s.dot(bx, by, size, markEdge, theme.Wanderer(b.Body))
		}
		names.take(about[i])
	}
	for i, b := range of.Bodies {
		names.name(b.Name, about[i])
		if spot := around(marks, i); !spot.Empty() {
			s.Spot(spot, Orb, int(b.Body))
		}
	}
	names.px, names.plain = starNamePx, true
	for _, star := range of.Stars {
		if star.Name != "" {
			sx, sy := on(star.At)
			names.clear(star.Name, squareAt(sx, sy, dot(star.Seen)))
		}
	}
}

// moon draws the Moon with its lit part white.
func (s *sheet) moon(x, y float64, of application.SkyMoon) {
	right, up := of.Toward[0], of.Toward[1]
	far := math.Hypot(right, up)
	if far == 0 {
		right, far = 1, 1
	}
	right, up = right/far, up/far
	const inside = discHalf - markEdge
	s.Disc(x, y, discHalf, theme.Black)
	s.Paint(squareAt(x, y, discHalf), func(px, py float64) (color.RGBA, bool) {
		dx, dy := px-x, y-py
		along, beside := dx*right+dy*up, dy*right-dx*up
		wide := inside*inside - beside*beside
		return theme.White, wide > 0 && math.Hypot(dx, dy) < inside && along > (1-2*of.Lit)*math.Sqrt(wide)
	})
}

// overground draws a sky over the ground, for the front page.
func (s *sheet) overground(r image.Rectangle) {
	const (
		down, narrowest    = 0.86, 2.7
		across, tall, half = 1.3, 1.5, 2.0
		points             = 40
		arc, ground        = 5, 8
		size, edge         = 14, 3
	)
	base := between(r.Min.Y, r.Max.Y, down)
	x := float64(r.Min.X+r.Max.X) / half
	reach := math.Min(float64(min(r.Dx(), r.Dy()))/half, float64(r.Dx())/narrowest)
	at := func(turn, part float64) (float64, float64) {
		sin, cos := math.Sincos(turn)
		return x - reach*across*part*cos, base - reach*tall*part*sin
	}
	var over line
	for i := range points + 1 {
		px, py := at(math.Pi*float64(i)/points, 1)
		over = append(over, [2]float64{px, py})
	}
	screens.Strokes(s.Canvas, theme.Black, arc, over)
	s.Line(float64(r.Min.X), base, float64(r.Max.X), base, ground, theme.Black)
	for i, light := range [][2]float64{{0.8, 0.75}, {1.4, 0.6}, {2.2, 0.8}, {2.6, 0.5}} {
		px, py := at(light[0], light[1])
		s.dot(px, py, size, edge, theme.Overhead[i])
	}
}
