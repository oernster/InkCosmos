package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// figure is a drawing of a kind of star about x, y: r is half the shorter side
// of its box. Its parts are named where it has a page of its own (FR-135).
type figure struct {
	*sheet
	box     image.Rectangle
	x, y, r float64
	named   bool
}

const figureEdge = 5

// figure draws the kind of a key in a box.
func (s *sheet) figure(key string, box image.Rectangle, named bool) {
	figures[key](figure{
		sheet: s, box: box, named: named,
		x: float64(box.Min.X + box.Dx()/2), y: float64(box.Min.Y + box.Dy()/2), r: float64(min(box.Dx(), box.Dy())) / 2,
	})
}

// plain is a star shown as a disc: its colour and its width beside its box.
func plain(col color.RGBA, wide float64) func(figure) {
	return func(f figure) { f.star(0, 0, wide, col) }
}

// figures draw the kinds and the stages of a star's life by their keys. Those
// lit up on the chart have one for their groups alone.
var figures = map[string]func(figure){
	"subgiant": plain(theme.Warm, 0.4), "red-giant": plain(theme.Cool, 0.72), "blue-giant": plain(theme.Hot, 0.56),
	"red-supergiant": plain(theme.Cool, 0.96), "yellow-supergiant": plain(theme.Shell, 0.84), "blue-supergiant": plain(theme.Hot, 0.7),
	"main": plain(theme.Sun, 0.34), "be-star": figure.be, "white-dwarf": plain(theme.White, 0.34),
	"asymptotic-giant": figure.layers, "carbon-star": figure.sooty, "hypergiant": figure.windy,
	"blue-straggler": figure.merging, "subdwarf": figure.below,
	"cepheid": figure.cepheid, "rr-lyrae": figure.lyrae, "mira": figure.mira, "flare-star": figure.flaring,
	"binary": figure.binary, "nova": figure.nova, "cataclysmic": figure.cataclysmic, "symbiotic": figure.symbiotic, "x-ray-binary": figure.xrays,
	"protostar": figure.protostar, "brown-dwarf": figure.brown, "sub-brown-dwarf": figure.planetary,
	"neutron-star": figure.neutron, "pulsar": figure.pulsar, "magnetar": figure.magnetar, "black-hole": figure.dark, "black-dwarf": figure.cold,
	"end": figure.end,
}

// at is a place by its parts of r from the middle, down being more.
func (f figure) at(right, down float64) [2]float64 {
	return [2]float64{f.x + right*f.r, f.y + down*f.r}
}

func (f figure) star(right, down, wide float64, col color.Color) {
	at := f.at(right, down)
	f.dot(at[0], at[1], wide*f.r, figureEdge, col)
}

// says writes words in their middle at a place, where parts are named.
func (f figure) says(words string, right, down float64) {
	if at := f.at(right, down); f.named {
		f.edged(words, int(at[0]), int(at[1]), layout.LabelPx, canvas.SansBold, canvas.Middle)
	}
}

// tag names what is at a place, with a note under the name, from the left side
// of the box or its right one and so far down it.
func (f figure) tag(words, note string, onRight bool, down float64, right, below float64) {
	const in, inside = 28, 40
	if !f.named {
		return
	}
	x, a := f.box.Min.X+in, canvas.Start
	if onRight {
		x, a = f.box.Max.X-in, canvas.End
	}
	half := float64(f.box.Dy()/2 - inside)
	f.tagged(words, note, image.Pt(x, int(f.y+down*half)), a, f.at(right, below))
}

// tagged writes a name at a place, with a note under it and a line from the name
// to what it is of.
func (s *sheet) tagged(words, note string, at image.Point, a canvas.Anchor, to [2]float64) {
	const px, st = layout.LabelPx, canvas.SansBold
	from := s.leader(words, note, at, a)
	s.Line(from[0], from[1], to[0], to[1], leaderWide, theme.Black)
	s.Disc(to[0], to[1], leaderDot, theme.Black)
	s.edged(words, at.X, at.Y, px, st, a)
	if note != "" {
		s.edged(note, at.X, at.Y+layout.LeastStep, layout.LeastPx, canvas.Sans, a)
	}
}

const leaderWide, leaderDot = 4, 8

// leader is where the line from a name starts: by the longer of it and its note.
func (s *sheet) leader(words, note string, at image.Point, a canvas.Anchor) [2]float64 {
	const gap, up = 14, 13
	long, y := s.StyledWidth(words, layout.LabelPx, canvas.SansBold), at.Y-up
	if under := s.StyledWidth(note, layout.LeastPx, canvas.Sans); under > long {
		long, y = under, y+layout.LeastStep
	}
	if a == canvas.End {
		return [2]float64{float64(at.X - long - gap), float64(y)}
	}
	return [2]float64{float64(at.X + long + gap), float64(y)}
}

// arrow draws one from a place to another.
func (f figure) arrow(from, to [2]float64, col color.Color) {
	const wide, head, half = 10, 34, 20
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	along := [2]float64{(to[0] - from[0]) / long, (to[1] - from[1]) / long}
	neck := [2]float64{to[0] - along[0]*head, to[1] - along[1]*head}
	f.Line(from[0], from[1], neck[0], neck[1], wide+figureEdge, theme.Black)
	tip := line{{neck[0] - along[1]*half, neck[1] + along[0]*half}, to, {neck[0] + along[1]*half, neck[1] - along[0]*half}}
	f.Polygon(tip, col)
	screens.Strokes(f.Canvas, theme.Black, figureEdge, append(tip, tip[0]))
	f.Line(from[0], from[1], neck[0], neck[1], wide, col)
}

// spokes draws arrows all round between two distances, outwards when to is the
// further.
func (f figure) spokes(count int, from, to float64, col color.Color) {
	for i := range count {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + 0.5) / float64(count))
		f.arrow(f.at(from*cos, from*sin), f.at(to*cos, to*sin), col)
	}
}

// ellipse is one about x, y through as many points as an orbit is drawn with.
func ellipse(x, y, across, down float64) line {
	out := circle([2]float64{}, 1)
	for i, p := range out {
		out[i] = [2]float64{x + across*p[0], y + down*p[1]}
	}
	return out
}

// plate draws a disc seen from its side.
func (f figure) plate(right, down, across float64, col color.Color) {
	const flat = 0.28
	at := f.at(right, down)
	rim := ellipse(at[0], at[1], across*f.r, across*flat*f.r)
	f.Polygon(rim, col)
	screens.Strokes(f.Canvas, theme.Black, figureEdge, rim)
}
