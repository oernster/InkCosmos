package paint

import (
	"image/color"
	"math"
	"math/rand/v2"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

func (f figure) be() {
	f.plate(0, 0, 0.9, theme.Warm)
	f.star(0, 0, 0.42, theme.Hot)
}

func (f figure) layers() {
	for _, l := range []struct {
		wide float64
		col  color.Color
	}{{0.94, theme.Cool}, {0.42, theme.Shell}, {0.28, theme.Warm}, {0.14, theme.White}} {
		f.star(0, 0, l.wide, l.col)
	}
	f.tag("Very large envelope", "", false, -0.92, -0.5, -0.5)
	f.tag("Hydrogen burning", "a shell", true, -0.92, 0.24, -0.26)
	f.tag("Helium burning", "a shell", true, 0.88, 0.15, 0.15)
	f.tag("Core", "carbon and oxygen", false, 0.88, -0.05, 0.05)
}

func (f figure) sooty() {
	const grains, seed, from, to, small, grows = 420, 5, 0.62, 0.96, 0.006, 0.012
	f.star(0, 0, 0.6, theme.Cool)
	random := rand.New(rand.NewPCG(seed, seed))
	for range grains {
		sin, cos := math.Sincos(2 * math.Pi * random.Float64())
		far := from + (to-from)*random.Float64()
		at := f.at(far*cos, far*sin)
		f.Disc(at[0], at[1], f.r*(small+grows*random.Float64()), theme.Soot)
	}
	f.tag("Red giant", "", false, -0.92, -0.3, -0.3)
	f.tag("Sooty atmosphere", "carbon compounds", true, -0.92, 0.55, -0.58)
}

func (f figure) windy() {
	f.star(0, 0, 0.5, theme.Shell)
	f.spokes(12, 0.56, 0.8, theme.Compact)
	f.says("Hypergiant", 0, 0)
	f.tag("Extreme stellar winds", "", false, -0.92, -0.5, -0.5)
}

func (f figure) merging() {
	f.star(-0.72, -0.3, 0.2, theme.Shell)
	f.star(-0.72, 0.3, 0.2, theme.Shell)
	f.arrow(f.at(-0.42, 0), f.at(0.02, 0), theme.White)
	f.star(0.52, 0, 0.36, theme.Hot)
	f.says("Two stars merge", -0.62, 0.72)
	f.says("One bluer star", 0.55, 0.52)
}

func (f figure) below() {
	const half = 0.86
	f.arrow(f.at(-half, half), f.at(-half, -half), theme.White)
	f.arrow(f.at(-half, half), f.at(half, half), theme.White)
	const steps, drop, across, falls, right0, down0 = 9, 0.3, 0.62, 0.5, 0.08, -0.12
	for i := range steps {
		along := float64(i)/(steps-1)*2 - 1
		right, down := right0+across*along, down0+falls*along
		c := [...]color.Color{theme.Shell, theme.Warm, theme.Cool}[i*3/steps]
		f.star(right, down, 0.075, c)
		if i > 1 && i < steps-2 {
			f.star(right-0.04, down+drop, 0.045, c)
		}
	}
	f.tag("Main sequence", "", true, -0.8, 0.0, -0.18)
	f.says("Subdwarfs", -0.42, 0.36)
	if f.named {
		f.says("Brighter", -half+0.24, -half)
		f.says("Cooler", half-0.14, half-0.08)
	}
}

func (f figure) protostar() {
	const rings, flat = 3, 0.28
	f.plate(0, 0, 0.62, theme.Warm)
	for i := range rings {
		far := (0.72 + 0.11*float64(i)) * f.r
		screens.Strokes(f.Canvas, theme.Black, orbitWide, dashes(ellipse(f.x, f.y, far, far*flat))...)
	}
	f.star(0, 0, 0.2, theme.Shell)
	f.arrow(f.at(-0.5, -0.68), f.at(-0.2, -0.28), theme.White)
	f.arrow(f.at(0.5, -0.68), f.at(0.2, -0.28), theme.White)
	f.tag("Protostar", "", false, 0.8, 0, 0)
	f.tag("Gas falling in", "", true, -0.92, 0.42, -0.57)
}

func (f figure) brown() {
	const wide = 0.38
	f.star(-0.46, 0, wide, theme.Cool)
	f.star(0.46, 0, wide, theme.Warm)
	f.says("Brown dwarf", -0.46, 0.54)
	f.says("Jupiter", 0.46, 0.54)
	if f.named {
		f.says("About as wide but 13 to 80 times the mass", 0, 0.8)
	}
}

func (f figure) planetary() {
	screens.Strokes(f.Canvas, theme.Soot, figureEdge, dashes(circle([2]float64{f.x, f.y}, 0.92*f.r))...)
	f.spokes(8, 0.84, 0.46, theme.White)
	f.star(0, 0, 0.26, theme.Cool)
	f.tag("Cloud of gas", "it falls together", false, -0.9, -0.65, -0.65)
	f.tag("Mass of a planet", "", true, -0.9, 0.1, -0.1)
}

func (f figure) neutron() {
	if !f.named {
		f.star(0, 0, 0.12, theme.Compact)
		return
	}
	const wide = 0.5
	f.star(0, 0, wide, theme.Compact)
	f.measured(f.at(0, 0), wide*f.r)
	f.tag("About 10 km", "from the middle to the surface", false, -0.88, -wide/2, 0)
	f.tag("About 1.4 times Sol's mass", "", true, 0.92, 0.25, 0.25)
}

// measured draws a red line with ends from a middle to the left.
func (s *sheet) measured(from [2]float64, long float64) {
	const wide, end = 9, 20
	s.Line(from[0], from[1], from[0]-long, from[1], wide, theme.Measured)
	for _, x := range []float64{from[0], from[0] - long} {
		s.Line(x, from[1]-end, x, from[1]+end, wide, theme.Measured)
	}
}

func (f figure) pulsar() {
	const tilt, half = 34, 11
	reach, wide := 0.98, 0.14
	if f.named {
		reach, wide = 0.94, 0.11
		f.Line(f.x, f.y-0.88*f.r, f.x, f.y+0.92*f.r, figureEdge, theme.Black)
	}
	for _, way := range []float64{tilt - 90, tilt + 90} {
		beam := line{{f.x, f.y}}
		for _, off := range []float64{-half, half} {
			sin, cos := math.Sincos((way + off) * math.Pi / 180)
			beam = append(beam, f.at(reach*cos, reach*sin))
		}
		f.Polygon(beam, theme.Beam)
		screens.Strokes(f.Canvas, theme.Black, figureEdge, append(beam, beam[0]))
	}
	f.star(0, 0, wide, theme.Compact)
	f.tag("It turns about this line", "", false, -0.88, 0, -0.8)
	f.tag("Beam", "", true, -0.88, 0.45, -0.66)
	f.tag("Beam", "", false, 0.92, -0.45, 0.66)
	f.tag("Neutron star", "", true, 0.92, 0.04, 0.04)
}

func (f figure) magnetar() {
	const wide, tall, reach = 6, 0.55, 0.95
	for _, far := range []float64{0.45, 0.72, 1} {
		for _, side := range []float64{-1, 1} {
			half := reach * far / 2
			at := f.at(side*half, 0)
			screens.Strokes(f.Canvas, theme.Field, wide, ellipse(at[0], at[1], half*f.r, reach*far*tall*f.r))
		}
	}
	f.star(0, 0, 0.13, theme.Compact)
	f.tag("Magnetic field", "extremely powerful", false, -0.9, -0.7, -0.42)
	f.tag("Neutron star", "", true, 0.92, 0.05, 0.05)
}

func (f figure) dark() {
	f.star(0, 0, 0.72, theme.Disc)
	f.star(0, 0, 0.5, theme.White)
	f.star(0, 0, 0.42, theme.Black)
}

func (f figure) cold() {
	f.star(0, 0, 0.34, theme.Black)
	f.tag("No light or heat to speak of", "", false, -0.88, -0.24, -0.24)
}

// end is what is left of a heavy star: one or the other.
func (f figure) end() {
	const apart, down = 0.62, 14
	f.star(-apart*1.4, 0, 0.1, theme.Compact)
	hole := f
	hole.x, hole.r = f.x+apart*1.4*f.r, 0.62*f.r
	hole.dark()
	f.StyledText("or", int(f.x), int(f.y)+down, layout.LabelPx, canvas.Sans, theme.Black, canvas.Middle)
}
