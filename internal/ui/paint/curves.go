package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/ui/theme"
)

// lightCurve draws a star's light as time goes on, marked across one period
// where it has one.
func (f figure) lightCurve(shape line, col color.Color, period string, from, to float64) {
	const half, wide = 0.88, 12
	f.arrow(f.at(-half, 0.7), f.at(-half, -half), theme.White)
	f.arrow(f.at(-half, 0.7), f.at(half, 0.7), theme.White)
	path := make(line, len(shape))
	for i, p := range shape {
		path[i] = f.at(p[0], p[1])
	}
	screens.Strokes(f.Canvas, theme.Black, wide+figureEdge+figureEdge, path)
	screens.Strokes(f.Canvas, col, wide, path)
	if f.named {
		const bracket, tick = -0.62, 0.05
		screens.Strokes(f.Canvas, theme.Black, figureEdge,
			line{f.at(from, bracket), f.at(to, bracket)}, line{f.at(from, bracket-tick), f.at(from, bracket+tick)}, line{f.at(to, bracket-tick), f.at(to, bracket+tick)})
		f.says(period, (from+to)/2, bracket-0.09)
	}
	f.says("Time", 0, 0.84)
	f.says("Light", -half+0.17, -half)
}

// beats is a line that rises for a part of each period and falls for the rest.
func beats(count int, rising, high, low float64) (out line) {
	const from, to = -0.8, 0.8
	each := (to - from) / float64(count)
	for i := range count {
		x := from + float64(i)*each
		out = append(out, [2]float64{x, low}, [2]float64{x + rising*each, high})
	}
	return append(out, [2]float64{to, low})
}

func (f figure) cepheid() {
	f.lightCurve(beats(3, 0.25, -0.42, 0.4), theme.Shell, "1 to 100 days", -0.667, -0.133)
}

func (f figure) lyrae() {
	f.lightCurve(beats(5, 0.15, -0.3, 0.3), theme.White, "One period", -0.752, -0.432)
}

func (f figure) mira() {
	const points, turns, deep = 60, 2, 0.45
	var wave line
	for i := range points + 1 {
		along := float64(i) / points
		wave = append(wave, [2]float64{-0.8 + 1.6*along, 0.05 + deep*math.Cos(2*math.Pi*turns*along)})
	}
	f.lightCurve(wave, theme.Cool, "Longer than 100 days", -0.4, 0.4)
}

func (f figure) flaring() {
	f.lightCurve(line{{-0.8, 0.45}, {-0.1, 0.45}, {-0.06, -0.45}, {0.1, 0.2}, {0.24, 0.45}, {0.8, 0.45}}, theme.Cool, "A few minutes", -0.1, 0.24)
}
