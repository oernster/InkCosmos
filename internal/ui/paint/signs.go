package paint

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const signStroke = 6

type line = [][2]float64

// sign is one of the controls' signs.
type sign int

const (
	contents sign = iota
	clock
	two
	glass
	funnel
	ribbon
)

// control is one of a subject's along the foot.
type control struct {
	label string
	sign  sign
}

// controls are those of each subject in their places.
var controls = map[application.Subject][layout.NavControls]control{
	application.History:    {{"Contents", contents}, {"Time", clock}, {"Compare", two}, {"Bookmarks", ribbon}},
	application.Solar:      {{"Contents", contents}, {"Date", clock}, {"Compare", two}, {"Bookmarks", ribbon}},
	application.Exoplanets: {{"Contents", contents}, {"Find", glass}, {"Filter", funnel}, {"Bookmarks", ribbon}},
}

var navLabels = func() map[application.Subject][]string {
	out := map[application.Subject][]string{}
	for s, all := range controls {
		for _, c := range all {
			out[s] = append(out[s], c.label)
		}
	}
	return out
}()

// signs draws a subject's controls' signs about each one's origin.
func signs(of application.Subject) func(c canvas.Canvas, i int, marked bool) {
	return func(c canvas.Canvas, i int, _ bool) { controls[of][i].sign.draw(c) }
}

var square = line{{-26, -26}, {-6, -26}, {-6, -6}, {-26, -6}, {-26, -26}}

func shifted(l line, x, y float64) line {
	out := make(line, len(l))
	for i, p := range l {
		out[i] = [2]float64{p[0] + x, p[1] + y}
	}
	return out
}

func (k sign) draw(c canvas.Canvas) {
	const across = 32
	strokes := func(lines ...line) { screens.Strokes(c, theme.Black, signStroke, lines...) }
	switch k {
	case contents:
		strokes(square, shifted(square, across, 0), shifted(square, 0, across), shifted(square, across, across))
	case clock:
		c.Ring(0, 0, 28, signStroke, theme.Black)
		strokes(line{{0, -18}, {0, 0}, {13, 8}})
	case two:
		box := line{{-28, -24}, {-4, -24}, {-4, 24}, {-28, 24}, {-28, -24}}
		strokes(box, shifted(box, across, 0))
	case glass:
		screens.GlassSign(c, signStroke)
	case funnel:
		strokes(line{{-28, -26}, {28, -26}, {6, 2}, {6, 28}, {-6, 28}, {-6, 2}, {-28, -26}})
	case ribbon:
		strokes(line{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}, {-18, -28}})
	}
}

// cross draws a cross about x, y, its arms reaching reach along each side.
func cross(c canvas.Canvas, x, y, reach float64) {
	const stroke = 9
	screens.Strokes(c, theme.Black, stroke, line{{x - reach, y - reach}, {x + reach, y + reach}}, line{{x + reach, y - reach}, {x - reach, y + reach}})
}
