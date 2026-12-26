package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/ui/theme"
)

func (f figure) binary() {
	const larger, smaller, cross = 0.3, 0.72, 14
	for _, far := range []float64{larger, smaller} {
		screens.Strokes(f.Canvas, theme.Black, orbitWide, dashes(circle([2]float64{f.x, f.y}, far*f.r))...)
	}
	f.Line(f.x-cross, f.y, f.x+cross, f.y, figureEdge, theme.Black)
	f.Line(f.x, f.y-cross, f.x, f.y+cross, figureEdge, theme.Black)
	f.star(-larger, 0, 0.2, theme.Shell)
	f.star(smaller, 0, 0.13, theme.Warm)
	f.tag("The point both circle", "", false, 0.95, 0, 0)
}

// feeding draws a star losing gas to a small one, whose place it answers.
func (f figure) feeding(donor color.Color, wide float64, disc bool, small color.Color) (right, down float64) {
	const starX, smallX, gas = -0.42, 0.56, 0.09
	const reach = 1.35 // of its width, to where the gas leaves it
	tip := math.Acos(1 / reach)
	sin, cos := math.Sincos(tip)
	bulge := f.at(starX+wide*reach, 0)
	point := line{f.at(starX+wide*cos, -wide*sin), bulge, f.at(starX+wide*cos, wide*sin)}
	from := bulge[0] - f.r*gas
	stream := line{{from, f.y - f.r*gas/2}, f.at(smallX-0.1, -0.06), f.at(smallX-0.1, 0.06), {from, f.y + f.r*gas/2}}
	f.Polygon(stream, theme.Warm)
	screens.Strokes(f.Canvas, theme.Black, figureEdge, append(stream, stream[0]))
	f.star(starX, 0, wide, donor)
	f.Polygon(point, donor)
	screens.Strokes(f.Canvas, theme.Black, figureEdge, point)
	if disc {
		f.plate(smallX, 0, 0.36, theme.Warm)
	}
	f.star(smallX, 0, 0.07, small)
	return smallX, 0
}

func (f figure) nova() {
	const rays, from, to = 10, 0.13, 0.34
	x, y := f.feeding(theme.Warm, 0.34, false, theme.White)
	for i := range rays {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + 0.5) / rays)
		a, b := f.at(x+from*cos, y+from*sin), f.at(x+to*cos, y+to*sin)
		f.Line(a[0], a[1], b[0], b[1], figureEdge*4, theme.Black)
		f.Line(a[0], a[1], b[0], b[1], figureEdge*2, theme.Shell)
	}
	f.tag("Companion star", "", false, -0.8, -0.5, -0.2)
	f.tag("White dwarf", "gas on it catches light", true, -0.8, x, y)
}

func (f figure) cataclysmic() {
	x, y := f.feeding(theme.Cool, 0.34, true, theme.White)
	f.tag("Donor star", "", false, -0.8, -0.5, -0.2)
	f.tag("White dwarf", "", true, -0.8, x, y)
	f.tag("Accretion disc", "", true, 0.86, x+0.2, y+0.04)
}

func (f figure) symbiotic() {
	x, y := f.feeding(theme.Cool, 0.46, true, theme.White)
	f.tag("Red giant", "", false, -0.86, -0.55, -0.3)
	f.tag("White dwarf", "", true, -0.86, x, y)
	f.tag("Accretion disc", "", true, 0.86, x+0.2, y+0.04)
}

func (f figure) xrays() {
	x, y := f.feeding(theme.Shell, 0.34, true, theme.Black)
	f.arrow(f.at(x, y-0.12), f.at(x, y-0.56), theme.Field)
	f.arrow(f.at(x, y+0.12), f.at(x, y+0.56), theme.Field)
	f.says("X-rays", x, y+0.68)
	f.tag("Donor star", "", false, -0.8, -0.5, -0.2)
	f.tag("Compact star", "a white dwarf, neutron star or black hole", true, -0.92, x, y)
}
