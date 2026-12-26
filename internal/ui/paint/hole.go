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

// How far the parts of a black hole that does not spin are from its middle, by
// its Schwarzschild radius (FR-136).
const (
	horizon = 1.0
	photons = 1.5
	steady  = 3.0
)

// hole draws the page of the black hole: its parts named on the drawing and told
// one by one (FR-136).
func (p *Painter) hole(of application.KindPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Kinds.Hole
	s.head(application.Kinds)
	s.cut(at.Box)
	s.label(application.WhatIsKnown, at.Box.Min.X, at.KnownY, at.Box.Dx(), layout.CreditPx, canvas.SansBold, canvas.Start)
	s.label(of.Note, at.Box.Min.X, at.NoteY, at.Box.Dx(), layout.CreditPx, canvas.Sans, canvas.Start)
	s.choices(at.Parts, of.Parts, layout.AxisPx, Part)
	low := s.told(at.Told, of.Name, of.Words, nil, says)
	s.stepped(at.Arrows, at.Count, of.Turning)
	s.clear(of.Name, low, at.Told, at.Count)
	return s.footed(kindControls, of.Name, credit, at.Arrows[0].Max.Y)
}

// cut draws a black hole cut through the middle with its parts named.
func (s *sheet) cut(box image.Rectangle) {
	const (
		radius                = 136.0
		edge                  = 4
		in                    = 34
		jetFrom, jetIn, jetTo = 1.62, 26, 74
		discIn, discTo        = 16, 62
		steadyWide            = 7
		photonRim, photonWide = 15, 9
		middle                = 9
	)
	s.Panel(box, 0, edge, theme.White, theme.Black)
	x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2)
	high, wide := float64(box.Dy()/2-in), float64(box.Dx()/2-in)
	shape := func(col color.Color, l line) {
		s.Polygon(l, col)
		screens.Strokes(s.Canvas, theme.Black, edge, append(l, l[0]))
	}
	for _, way := range []float64{-1, 1} {
		shape(theme.Jet, line{{x - jetIn, y + way*radius*jetFrom}, {x - jetTo, y + way*high}, {x + jetTo, y + way*high}, {x + jetIn, y + way*radius*jetFrom}})
		shape(theme.Disc, line{{x + way*radius*steady, y - discIn}, {x + way*wide, y - discTo}, {x + way*wide, y + discTo}, {x + way*radius*steady, y + discIn}})
	}
	screens.Strokes(s.Canvas, theme.Steady, steadyWide, dashes(circle([2]float64{x, y}, radius*steady))...)
	s.Disc(x, y, radius*photons+photonRim/2, theme.White)
	s.Ring(x, y, radius*photons+photonRim/2, photonRim, theme.Black)
	s.Ring(x, y, radius*photons+photonWide/2, photonWide, theme.Photons)
	s.Disc(x, y, radius*horizon, theme.Black)
	s.Disc(x, y, middle, theme.White)
	s.leaking(x, y, radius)
	s.parts(box, x, y, radius)
}

// leaking draws Hawking radiation as wavy arrows clear of the jets.
func (s *sheet) leaking(x, y, radius float64) {
	const wide, rim, sway, half, neck, tip = 10, 17, 13, 20, 2.03, 2.36
	reach := []struct{ far, side float64 }{{1.06, 0}, {1.25, 1}, {1.45, -1}, {1.65, 1}, {1.85, -1}, {2.05, 0}}
	for _, way := range []float64{24, 54, 126, 156, 204, 234, 306, 336} {
		sin, cos := math.Sincos(way * math.Pi / 180)
		at := func(far, side float64) [2]float64 {
			return [2]float64{x + radius*far*cos - side*sin, y + radius*far*sin + side*cos}
		}
		var wave line
		for _, r := range reach {
			wave = append(wave, at(r.far, sway*r.side))
		}
		head := line{at(neck, -half), at(neck, half), at(tip, 0)}
		screens.Strokes(s.Canvas, theme.Black, rim, wave)
		s.Polygon(head, theme.Leaking)
		screens.Strokes(s.Canvas, theme.Black, figureEdge, append(head, head[0]))
		screens.Strokes(s.Canvas, theme.Leaking, wide, wave)
	}
}

// parts names what is drawn, each from its side of the box.
func (s *sheet) parts(box image.Rectangle, x, y, radius float64) {
	const (
		in, topIn, up      = 28, 60, 58
		second             = 110
		overDisc, under    = 130, 194
		overHole           = 150
		alongDisc, jetSide = 190, 50
		jetUp              = 13
		onLine             = 0.55
	)
	left, right := box.Min.X+in, box.Max.X-in
	top, bottom, mid := box.Min.Y+topIn, box.Max.Y-up, int(y)
	on := func(far, way float64) [2]float64 {
		sin, cos := math.Sincos(way * math.Pi / 180)
		return [2]float64{x + radius*far*cos, y - radius*far*sin}
	}
	s.measured([2]float64{x, y}, radius)
	for _, t := range []struct {
		name, note string
		at         image.Point
		side       canvas.Anchor
		to         [2]float64
	}{
		{"Hawking radiation", "predicted; too faint to see", image.Pt(left, top), canvas.Start, on(2.2, 126)},
		{"Jet", "", image.Pt(right, top), canvas.End, [2]float64{x + jetSide, float64(top - jetUp)}},
		{"Photon sphere", "1.5 radii out", image.Pt(right, top+second), canvas.End, on(photons, 58)},
		{"Disc", "falling gas", image.Pt(left, mid-overDisc), canvas.Start, [2]float64{float64(box.Min.X + alongDisc), y - in}},
		{"Nearest steady orbit", "3 radii out: the disc starts here", image.Pt(left, bottom), canvas.Start, on(steady, 232)},
		{"Event horizon", "1 radius out: no way back", image.Pt(right, bottom), canvas.End, on(horizon, 305)},
		{"Schwarzschild radius", "30 km for ten Suns", image.Pt(left, mid+under), canvas.Start, [2]float64{x - radius*onLine, y}},
		{"Singularity", "", image.Pt(right, mid-overHole), canvas.End, [2]float64{x, y}},
	} {
		s.tagged(t.name, t.note, t.at, t.side, t.to)
		s.lighten(s.leader(t.name, t.note, t.at, t.side), t.to, [2]float64{x, y}, radius)
	}
}

// lighten draws the part of a name's line that lies on the black in white.
func (s *sheet) lighten(from, to, middle [2]float64, radius float64) {
	const steps, rim = 200, 2
	inside := func(p [2]float64) bool { return math.Hypot(p[0]-middle[0], p[1]-middle[1]) < radius-rim }
	if !inside(to) {
		return
	}
	last := to
	for i := range steps {
		part := float64(i) / steps
		p := [2]float64{to[0] + part*(from[0]-to[0]), to[1] + part*(from[1]-to[1])}
		if !inside(p) {
			break
		}
		last = p
	}
	s.Line(to[0], to[1], last[0], last[1], leaderWide, theme.White)
	s.Disc(to[0], to[1], leaderDot, theme.White)
}
