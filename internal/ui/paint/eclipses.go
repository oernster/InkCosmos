package paint

import (
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Eclipses draws the list of eclipses (FR-180).
func (p *Painter) Eclipses(of application.EclipsesPage, credit string) Drawn {
	const (
		choicePx            = 48
		signX, signs, large = 100, 0.36, 50 // how much of a row a sign's half takes, at most
		moonPart            = 0.62
		ring                = 0.78 // of the Sun's width: wider than life, to be seen
		half, trim          = 96, 5
		baseDown, apart     = 18, 20
	)
	s, at := p.sheet(), p.g.Eclipses
	s.head(application.Eclipses)
	s.choices(at.Choices, of.Choices, choicePx, Eclipsed)
	last := min(of.From+len(at.Rows), len(of.Rows))
	for i, e := range of.Rows[of.From:last] {
		r := at.Rows[i]
		x, y := float64(r.Min.X+signX), float64(r.Min.Y+r.Dy()/2)
		reach := math.Min(float64(r.Dy())*signs, large)
		if e.Drawn.Moon {
			s.moonIn(image.Rect(int(x)-half, r.Min.Y+trim, int(x)+half, r.Max.Y-trim), x, y, y+e.Drawn.Up*reach*moonPart, reach*moonPart, e.Drawn)
		} else {
			if e.Drawn.Kind != eclipses.Partial && e.Drawn.Size < 1 {
				e.Drawn.Size = ring
			}
			s.sunIn(x, y, reach, e.Drawn)
		}
		base := r.Min.Y + r.Dy()/2 + baseDown
		s.label(e.Date, r.Min.X+at.DateX, base, at.KindX-at.DateX-apart, at.Px, canvas.SansBold, canvas.Start)
		kind := e.Kind + ", " + e.Body
		if s.g.Wide() {
			kind = e.Kind + ", of the " + e.Body
		}
		s.label(kind, r.Min.X+at.KindX, base, at.TimeX-at.KindX-s.StyledWidth(e.Time, at.Px, canvas.Sans)-apart, at.Px, canvas.Sans, canvas.Start)
		s.StyledText(e.Time, r.Min.X+at.TimeX, base, at.Px, canvas.Sans, theme.Black, canvas.End)
		s.thin(r.Min.X, r.Max.X, r.Max.Y)
		s.Spot(r, Look, e.At)
	}
	s.Arrow(at.Arrows[0], -1, of.From > 0, From, of.From-len(at.Rows))
	s.Arrow(at.Arrows[1], 1, last < len(of.Rows), From, of.From+len(at.Rows))
	s.label(of.Note, at.Note.X, at.Note.Y, at.Arrows[1].Min.X-at.Arrows[0].Max.X-apart-apart, layout.LongPx, canvas.Sans, canvas.Middle)
	return s.foot(application.Eclipses, credit, at.Arrows[0].Max.Y)
}

// Eclipse draws one eclipse at its greatest (FR-181). says is what came of asking
// for its article, empty for nothing.
func (p *Painter) Eclipse(of application.EclipsePage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Eclipse
	s.head(application.Eclipses)
	s.Panel(at.Box, 0, ruleWidth, theme.White, theme.Black)
	if of.Drawn.Moon {
		s.moonLarge(at, of.Drawn)
	} else {
		s.sunLarge(at.Box, of.Drawn)
	}
	if says != "" {
		s.noted(says, at.Caption)
	} else {
		s.label(of.Caption, at.Caption.X, at.Caption.Y, at.Caption.Room, at.Caption.Px, canvas.Sans, canvas.Start)
	}
	s.label(of.Date, at.Date.X, at.Date.Y, at.Date.Room, at.Date.Px, canvas.SansBold, canvas.Start)
	anchor := canvas.Start
	if at.Beside {
		anchor = canvas.End
	}
	s.label(of.Kind, at.Kind.X, at.Kind.Y, at.Kind.Room, at.Kind.Px, canvas.Sans, anchor)

	column := layout.Column{X: at.Date.X, Room: at.Arrows[1].Max.X - at.Date.X}
	if at.Beside {
		column.Room = at.Kind.X - at.Date.X
	}
	y := s.facts(of.Facts, column.X, at.FactsY, column.Room, layout.EclipseStep)
	s.above(of.Date, s.toldIn(column, y, at, of), at.Read)
	s.Button(at.Read, of.Read, false, Read, 0)
	s.stepped(at.Arrows, at.Count, of.Turning)
	return s.footed(eclipseControls, of.Date, credit, at.Arrows[0].Max.Y)
}

// toldIn tells where an eclipse is seen from in a column from y down, all of it in
// the first size that leaves the article's button clear; it answers the last
// baseline.
func (s *sheet) toldIn(c layout.Column, y int, at layout.Eclipse, of application.EclipsePage) int {
	const clear = 14
	type told struct {
		words string
		down  int
		st    canvas.Style
	}
	var all []told
	for _, words := range append(slices.Clone(of.Where), of.Here) {
		all = append(all, told{words, at.Down, canvas.Sans})
	}
	all = append(all, told{of.Warning, at.WarningDown, canvas.SansBold})
	all = slices.DeleteFunc(all, func(t told) bool { return t.words == "" })
	var size layout.Size
	for _, size = range at.Sizes {
		end := y - size.Step
		for _, t := range all {
			end += t.down + size.Step*len(s.Wrapped(t.words, c.Room, size.Most, size.Px, t.st))
		}
		if end+clear <= at.Read.Min.Y {
			break
		}
	}
	for _, t := range all {
		y = s.Block(t.words, image.Pt(c.X, y+t.down), c.Room, size.Step, size.Most, size.Px, t.st)
	}
	return y - size.Step
}

// sunIn draws the Sun, r half its width, with the Moon before it.
func (s *sheet) sunIn(x, y, r float64, of application.Shadowed) {
	const edge = 4
	s.dot(x, y, r, edge, theme.Sun)
	if of.Kind != eclipses.Partial {
		s.Disc(x, y, r*of.Size, theme.Black)
		return
	}
	off := 2*r - 2*r*of.Size // so much of the Sun's width is covered
	s.Paint(squareAt(x, y, r), func(px, py float64) (color.RGBA, bool) {
		return theme.Black, math.Hypot(px-x, py-y) < r && math.Hypot(px-x-off, py-y) < r
	})
}

// sunLarge is sunIn on a page of its own, where the ring of a Sun wholly covered
// is dashed over the Moon.
func (s *sheet) sunLarge(box image.Rectangle, of application.Shadowed) {
	const (
		part        = 0.36
		dash, space = 26, 16
		wide        = 6
		points      = 6 // along a dash
		namePx      = 56
		nameUp      = 20
		firstDown   = 50
		secondDown  = 104
	)
	x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2)
	r := part * float64(min(box.Dx(), box.Dy()))
	s.sunIn(x, y, r, of)
	if of.Kind == eclipses.Partial || of.Size < 1 {
		return
	}
	dashes := math.Round(2 * math.Pi * r / (dash + space))
	for i := range int(dashes) {
		var arc line
		for j := range points {
			turn := 2 * math.Pi / dashes * (float64(i) + float64(j)/(points-1)*dash/(dash+space))
			sin, cos := math.Sincos(turn)
			arc = append(arc, [2]float64{x + r*cos, y + r*sin})
		}
		screens.Strokes(s.Canvas, theme.Sun, wide, arc)
	}
	mx, my := int(x), int(y)
	s.StyledText(moonName, mx, my-nameUp, namePx, canvas.SansBold, theme.White, canvas.Middle)
	s.StyledText("the Sun is behind it:", mx, my+firstDown, layout.LabelPx, canvas.Sans, theme.White, canvas.Middle)
	s.StyledText("the yellow ring is its edge", mx, my+secondDown, layout.LabelPx, canvas.Sans, theme.White, canvas.Middle)
}

const moonName = "The Moon"

// moonIn draws the Moon at x, y, r half its width, in the Earth's shadow whose
// middle is at x, shadow; all of it within box.
func (s *sheet) moonIn(box image.Rectangle, x, y, shadow, r float64, of application.Shadowed) {
	const line, edge = 3, 5
	s.Paint(box, func(px, py float64) (color.RGBA, bool) {
		switch far := math.Hypot(px-x, py-shadow); {
		case far > of.Part*r:
			return theme.White, false
		case far > of.Part*r-line, far <= of.Full*r && far > of.Full*r-line:
			return theme.Black, true
		case far > of.Full*r:
			return theme.PartShadow, true
		}
		return theme.FullShadow, true
	})
	s.dot(x, y, r, edge, theme.White)
	inside := r - edge
	s.Paint(squareAt(x, y, inside), func(px, py float64) (color.RGBA, bool) {
		return theme.Covered, math.Hypot(px-x, py-y) < inside && math.Hypot(px-x, py-shadow) < of.Full*r
	})
}

// moonLarge is moonIn on a page of its own with its parts named.
func (s *sheet) moonLarge(at layout.Eclipse, of application.Shadowed) {
	const (
		halves                = 2.0
		edge, clear           = 2, 24
		moonDown              = 14
		namePx, shadowPx, cap = 46, layout.ChoicePx, 31
		fullIn, foot          = 60, 34
		diagonal              = math.Sqrt2 / 2
	)
	box := at.Box.Inset(edge)
	x, y, half := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2), float64(box.Dy())/halves
	up := math.Abs(of.Up)
	r := math.Min(at.Moon, (half-clear)/(up/halves+1))
	shift := of.Up * r / halves
	shadow := y + shift
	s.moonIn(box, x, y-shift, shadow, r, of)
	s.shrunk(moonName, image.Pt(int(x), int(y-shift)+moonDown), int(halves*r)-clear, canvas.SansBold, canvas.Middle, namePx, layout.LeastPx)

	// The shadows' names go on the side away from the Moon while they have room
	// there: far is a baseline so far from the shadow's middle.
	far := func(by float64) int {
		if of.Up < 0 {
			return int(shadow-by) + cap
		}
		return int(shadow + by)
	}
	room := half - math.Abs(shift) // from the shadow's middle to the box's edge
	full, part := of.Full*r, of.Part*r
	name := func(words string, x, y int, ink color.Color) {
		s.StyledText(words, x, y, shadowPx, canvas.SansBold, ink, canvas.Middle)
	}
	if full < room {
		name(fullShadow, int(x), far(full-fullIn), theme.White)
	} else {
		name(fullShadow, int(x), int(shadow)+moonDown, theme.White)
	}
	if by := math.Min((full+part)/halves+moonDown, room-foot); by-cap > full {
		name(partShadow, int(x), far(by), theme.Black)
		return
	}
	off := (full + part) / halves * diagonal
	name(partShadow, int(x-off), int(shadow-math.Copysign(off, of.Up))+moonDown, theme.Black)
}

const (
	fullShadow = "full shadow"
	partShadow = "part shadow"
)

// covering draws the Sun with the Moon over most of it, for the front page.
func (s *sheet) covering(x, y, reach float64) {
	const sun, moon, left, up, edge = 0.82, 0.8, 0.3, 0.12, 4
	s.dot(x, y, reach*sun, edge, theme.Sun)
	s.Disc(x-reach*left, y-reach*up, reach*moon, theme.Black)
}
