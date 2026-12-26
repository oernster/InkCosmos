package paint

import (
	"image"
	"math"
	"math/rand/v2"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// marks are how large the Sun and the planets are drawn in a view, in pixels on
// the largest map: small enough that no two that pass each other touch (FR-041).
// Dots is how many the asteroid belt is drawn with.
type marks struct {
	sun  float64
	of   [planets.Bodies]float64
	dots int
}

var marksIn = [planets.Views]marks{
	planets.Inner: {26, [planets.Bodies]float64{planets.Mercury: 14, planets.Venus: 18, planets.Earth: 18, planets.Mars: 20}, 900},
	planets.Outer: {20, [planets.Bodies]float64{planets.Jupiter: 22, planets.Saturn: 18, planets.Uranus: 26, planets.Neptune: 26, planets.Pluto: 14}, 120},
	planets.Orrery: {36, [planets.Bodies]float64{
		planets.Mercury: 14, planets.Venus: 20, planets.Earth: 22, planets.Mars: 18, planets.Jupiter: 26, planets.Saturn: 17, planets.Uranus: 21, planets.Neptune: 20, planets.Pluto: 14,
	}, 260},
}

const markEdge, orbitWide = 4, 4

// chart is a map being drawn: its middle on the frame, how many pixels half of
// it is and how large marks are beside those of the largest map.
type chart struct {
	*sheet
	x, y, scale, size float64
	names             labels
}

func (c *chart) on(at [2]float64) [2]float64 {
	return [2]float64{c.x + at[0]*c.scale, c.y - at[1]*c.scale}
}

// planets draws a view on a date in box (FR-040).
func (s *sheet) planets(box image.Rectangle, m application.Map) {
	const noteW, noteH = 340, 100
	s.Panel(box, 0, markEdge, theme.White, theme.Black)
	room, largest := layout.MapRoom(box), layout.MapRoom(layout.Landscape.Solar.Map)
	c := &chart{
		sheet: s, x: float64(room.Min.X + room.Dx()/2), y: float64(room.Min.Y + room.Dy()/2), scale: float64(room.Dx()) / 2,
		size: float64(room.Dx()) / float64(largest.Dx()), names: labels{s: s, within: box, px: layout.LabelPx},
	}
	for i := range planets.AllViews {
		c.names.take(layout.MapButton(box, i))
	}
	c.names.take(rectAt(box.Max.X-noteW, box.Max.Y-noteH, noteW, noteH))
	if m.View == planets.Pair {
		c.pluto(m)
	} else {
		c.system(m)
	}
	s.scales(box, m.View)
}

// scales says in the corner what a view keeps to scale (FR-041).
func (s *sheet) scales(box image.Rectangle, v planets.View) {
	const in, up, step = 20, 22, 36
	lines := application.Scales[v]
	for i, words := range lines {
		s.edged(words, box.Max.X-in, box.Max.Y-up-step*(len(lines)-1-i), layout.LeastPx, canvas.Sans, canvas.End)
	}
}

// system draws the Sun with its planets, their orbits and the asteroid belt. A
// planet answers a tap on its mark.
func (c *chart) system(m application.Map) {
	const ringOut, ringW, arm = 14, 5, 8
	in, sun := marksIn[m.View], c.on(m.Sun)
	c.belt(m, sun, in.dots)
	at, about := make([][2]float64, len(m.Planets)), make([]image.Rectangle, len(m.Planets))
	for i, p := range m.Planets {
		at[i] = c.on(p.At)
		way := circle(sun, p.Ring*c.scale)
		if len(p.Orbit) > 0 {
			way = nil
			for _, o := range p.Orbit {
				way = append(way, c.on(o))
			}
		}
		way = append(way, way[0])
		if p.Body == planets.Pluto { // no planet, so its orbit is told apart
			screens.Strokes(c.Canvas, theme.Orbit, orbitWide, dashes(way)...)
		} else {
			screens.Strokes(c.Canvas, theme.Orbit, orbitWide, way)
		}
	}
	if m.View == planets.Orrery {
		for _, a := range at {
			c.Line(sun[0], sun[1], a[0], a[1], arm, theme.Arm)
		}
	}
	r := in.sun * c.size
	c.dot(sun[0], sun[1], r, markEdge, theme.Sun)
	theSun := squareAt(sun[0], sun[1], r)
	c.names.take(theSun)
	for i, p := range m.Planets {
		x, y, r := at[i][0], at[i][1], in.of[p.Body]*c.size
		about[i] = squareAt(x, y, r)
		if p.Chosen {
			c.Ring(x, y, r+ringOut, ringW, theme.Black)
			about[i] = squareAt(x, y, r+ringOut)
		}
		if p.Body == planets.Saturn {
			c.saturn(x, y, r)
			about[i] = about[i].Union(squareAt(x, y, ringAcross*r))
		}
		c.names.take(about[i])
		c.dot(x, y, r, markEdge, theme.Body(p.Body))
		c.Spot(around(at, i), Body, int(p.Body))
	}
	if m.View == planets.Inner {
		c.names.name(application.SolName, theSun)
	}
	for i, p := range m.Planets {
		c.names.name(p.Name, about[i])
	}
}

// belt draws where the asteroid belt lies (FR-049): a band of dots, none of them
// an asteroid of its own.
func (c *chart) belt(m application.Map, sun [2]float64, dots int) {
	const smallest, grows, sizes, seed, drop = 2.5, 1, 3, 7, 14
	random := rand.New(rand.NewPCG(seed, seed))
	from, to := m.Belt[0]*c.scale, m.Belt[1]*c.scale
	for range dots {
		far := math.Sqrt(from*from + (to*to-from*from)*random.Float64())
		sin, cos := math.Sincos(2 * math.Pi * random.Float64())
		c.Disc(sun[0]+far*cos, sun[1]+far*sin, (smallest+grows*float64(random.IntN(sizes)))*c.size, theme.Belt)
	}
	if m.View == planets.Inner {
		x, y := int(sun[0]), int(sun[1]+(from+to)/2)
		half := c.StyledWidth(application.BeltName, layout.LabelPx, canvas.SansBold) / 2
		c.names.take(image.Rect(x-half, y-layout.LabelPx/2, x+half, y+layout.LabelPx/2))
		c.edged(application.BeltName, x, y+drop, layout.LabelPx, canvas.SansBold, canvas.Middle)
	}
}

// pluto draws Pluto and Charon with the circles they go round on and the point
// in the middle of them, all to one scale (FR-050).
func (c *chart) pluto(m application.Map) {
	const arm, wide, down, gap = 14, 6, 60, 12
	middle := [2]float64{c.x, c.y}
	clear := 0.0 // of the inner one's mark wherever it stands
	for i, p := range m.Planets {
		screens.Strokes(c.Canvas, theme.Orbit, orbitWide, circle(middle, p.Ring*c.scale))
		if i == 0 {
			clear = (p.Ring + p.Half) * c.scale
		}
	}
	low := c.y + clear + down
	c.Line(c.x, c.y, c.x, low-layout.AxisPx, orbitWide, theme.Black)
	for i, words := range []string{application.WhatTurns, application.Turn} {
		y := int(low) + i*layout.LeastStep
		c.edged(words, int(c.x), y, layout.AxisPx, canvas.Sans, canvas.Middle)
		half := c.StyledWidth(words, layout.AxisPx, canvas.Sans) / 2
		c.names.take(image.Rect(int(c.x)-half, y-layout.AxisPx, int(c.x)+half, y+gap))
	}
	c.Line(c.x-arm, c.y, c.x+arm, c.y, wide, theme.Black)
	c.Line(c.x, c.y-arm, c.x, c.y+arm, wide, theme.Black)
	about := make([]image.Rectangle, len(m.Planets))
	for i, p := range m.Planets {
		at, r := c.on(p.At), p.Half*c.scale
		c.dot(at[0], at[1], r, markEdge, theme.Pair[i])
		about[i] = squareAt(at[0], at[1], r)
		c.names.take(about[i])
	}
	for i, p := range m.Planets {
		c.names.name(p.Name, about[i])
	}
}

// circle is one through as many points as an orbit is drawn with, closed.
func circle(middle [2]float64, r float64) line {
	out := make(line, planets.Points+1)
	for i := range out {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / planets.Points)
		out[i] = [2]float64{middle[0] + r*cos, middle[1] - r*sin}
	}
	return out
}

// dashes cuts a line into dashes.
func dashes(l line) (out []line) {
	const dash, gap = 16, 14
	gone, now := 0.0, line{l[0]}
	drawing := true
	for i := 1; i < len(l); i++ {
		from, to := l[i-1], l[i]
		long := math.Hypot(to[0]-from[0], to[1]-from[1])
		for done := 0.0; done < long; {
			left := map[bool]float64{true: dash, false: gap}[drawing] - gone
			if done+left > long {
				gone += long - done
				break
			}
			done += left
			part := done / long
			at := [2]float64{from[0] + part*(to[0]-from[0]), from[1] + part*(to[1]-from[1])}
			if drawing {
				out = append(out, append(now, at))
			}
			now, gone, drawing = line{at}, 0, !drawing
		}
		if drawing {
			now = append(now, to)
		}
	}
	return out
}

// ringAcross is how far Saturn's ring reaches, by its mark.
const ringAcross = 1.8

// saturn draws the ring behind Saturn's mark.
func (s *sheet) saturn(x, y, r float64) {
	const down, width = 0.5, 6
	screens.Strokes(s.Canvas, theme.Black, width, ellipse(x, y, ringAcross*r, down*r))
}

// around is where a tap counts as on mark i: as large as a finger, though never
// past half way to another mark.
func around(marks [][2]float64, i int) image.Rectangle {
	const finger = 56
	reach := float64(finger)
	for j, o := range marks {
		if j != i {
			reach = min(reach, max(math.Abs(o[0]-marks[i][0]), math.Abs(o[1]-marks[i][1]))/2)
		}
	}
	x, y := marks[i][0], marks[i][1]
	return image.Rect(int(math.Ceil(x-reach)), int(math.Ceil(y-reach)), int(x+reach), int(y+reach))
}
