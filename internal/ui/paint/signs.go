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
	framed
)

// control is one of a page's along the foot: nav is what it is among the
// layout's.
type control struct {
	label string
	sign  sign
	nav   int
}

var (
	back       = control{"Contents", contents, layout.NavContents}
	bookmarked = control{"Bookmarks", ribbon, layout.NavBookmarks}
	compared   = control{"Compare", two, layout.NavSecond}
	find       = control{"Find", glass, layout.NavFirst}
)

// controls are those of each subject from left to right; galleryControls those of
// a gallery, kindsControls of the pages under the chart of the kinds of star
// and kindControls of one kind.
var controls = map[application.Subject][]control{
	application.History:    {back, {"Time", clock, layout.NavFirst}, compared, bookmarked},
	application.Solar:      {back, {"Date", clock, layout.NavFirst}, compared, bookmarked},
	application.Exoplanets: {back, find, {"Filter", funnel, layout.NavSecond}, bookmarked},
	application.Galaxies:   {back, bookmarked},
	application.Nearby:     {back, find, bookmarked},
	application.Kinds:      {back, bookmarked},
	application.Lives:      {back, compared, bookmarked},
	application.Future:     {back, bookmarked},
	application.Sky:        {back, {"Date", clock, layout.NavFirst}, bookmarked},
	application.Eclipses:   {back, {"Date", clock, layout.NavFirst}, bookmarked},
}

var (
	galleryControls = []control{back, find, bookmarked}
	kindsControls   = []control{back, {"All kinds", framed, layout.NavAll}, bookmarked}
	kindControls    = []control{back, {"This group", framed, layout.NavAll}, bookmarked}
	// eclipseControls are those of one eclipse.
	eclipseControls = []control{back, {"All eclipses", framed, layout.NavAll}, bookmarked}
)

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
	case framed:
		const half, dot = 25, 10
		strokes(line{{-half, -half}, {half, -half}, {half, half}, {-half, half}, {-half, -half}})
		c.Disc(0, 0, dot, theme.Black)
	case ribbon:
		strokes(line{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}, {-18, -28}})
	}
}

// cross draws a cross about x, y, its arms reaching reach along each side.
func cross(c canvas.Canvas, x, y, reach float64) {
	const stroke = 9
	screens.Strokes(c, theme.Black, stroke, line{{x - reach, y - reach}, {x + reach, y + reach}}, line{{x + reach, y - reach}, {x - reach, y + reach}})
}
