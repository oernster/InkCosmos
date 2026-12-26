package paint

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// The chart reaches from one power of ten of the Sun's light to another.
const (
	faintest  = -6
	brightest = 6
)

const (
	lightAxis = "times Sol's brightness"
	hotter    = "← hotter"
	cooler    = "cooler →"
	widths    = "Their widths, to scale"
	outOfAll  = "Out of all main-sequence stars"
)

// The Sun's own place on the chart.
const (
	sunClass = 4.2
	sunLight = 1.0
)

// region is a name written on the chart from a place along the classes and a
// power of ten; plain stays when others are lit up.
type region struct {
	name      string
	at, power float64
	plain     bool
}

var regions = []region{
	{"Supergiants", 3.05, 5.15, false}, {"Giants", 5.75, 3.3, false}, {"Main sequence", 1.2, -0.1, false},
	{application.SolName, 3.35, -0.75, true}, {"White dwarfs", 0.2, -5.1, true},
}

// sky draws the stars by class and light, on black since white and yellow
// cannot be seen on paper (FR-130). Only the family lit keeps its colours, if one
// is.
func (s *sheet) sky(at image.Rectangle, dots []stars.Dot, lit stars.Family) {
	const (
		letterDown, letterPx, endsDown = 46, 48, 92
		axisIn, axisDown               = 16, 42
		sun, sunEdge, sunRing          = 15, 5, 3
		gridWide                       = 2
	)
	x := func(class float64) float64 { return between(at.Min.X, at.Max.X, class/float64(stars.Classes)) }
	y := func(power float64) float64 { return between(at.Max.Y, at.Min.Y, (power-faintest)/(brightest-faintest)) }
	s.Fill(at, theme.Night)
	for _, c := range stars.AllClasses() {
		if c > 0 {
			s.Fill(rectAt(int(x(float64(c))), at.Min.Y, gridWide, at.Dy()), theme.Grid)
		}
		s.StyledText(c.String(), int(x(float64(c)+0.5)), at.Max.Y+letterDown, letterPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
	for power := faintest + 1; power < brightest; power++ {
		if power%2 == 0 {
			s.Fill(rectAt(at.Min.X, int(y(float64(power))), at.Dx(), gridWide), theme.Grid)
			s.StyledText(times(power), at.Min.X-tickAway, int(y(float64(power)))+screensDrop, layout.LeastPx, canvas.Sans, theme.Black, canvas.End)
		}
	}
	s.scatter(dots, lit, x, y)
	s.StyledText(hotter, at.Min.X, at.Max.Y+endsDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start)
	s.StyledText(cooler, at.Max.X, at.Max.Y+endsDown, layout.AxisPx, canvas.Sans, theme.Black, canvas.End)
	s.StyledText(lightAxis, at.Min.X+axisIn, at.Min.Y+axisDown, layout.LeastPx, canvas.Sans, theme.White, canvas.Start)
	s.dot(x(sunClass), y(math.Log10(sunLight)), sun+sunRing, sunRing, theme.White)
	s.dot(x(sunClass), y(math.Log10(sunLight)), sun, sunEdge, theme.Sun)
	for _, r := range regions {
		if r.plain || lit == stars.Nobody {
			s.region(r.name, int(x(r.at)), int(y(r.power)))
		}
	}
}

// scatter draws the dots: those not lit first, so that none lies over one that
// is.
func (s *sheet) scatter(dots []stars.Dot, lit stars.Family, x, y func(float64) float64) {
	const small, plain, large, rim = 3, 4, 6, 1
	draw := func(d stars.Dot, r float64, col color.Color) {
		px, py := x(d.At), y(math.Log10(d.Light))
		if col == theme.Hot || col == theme.Field { // too dark for black without an edge
			s.Disc(px, py, r+rim, theme.White)
		}
		s.Disc(px, py, r, col)
	}
	if lit != stars.Nobody {
		for _, d := range dots {
			if !d.In(lit) {
				draw(d, small, theme.Unlit)
			}
		}
	}
	for _, d := range dots {
		r, col := float64(plain), color.Color(theme.Class(d.Class))
		if d.Dwarf {
			col = theme.White
		}
		if d.Dwarf || lit != stars.Nobody {
			r = large
		}
		if lit == stars.Nobody || d.In(lit) {
			draw(d, r, col)
		}
	}
}

// times is a power of ten written out.
func times(power int) string {
	if power < 0 {
		return fmt.Sprintf("%.*f", -power, math.Pow10(power))
	}
	return application.Count(int(math.Pow10(power)))
}

// region writes a name in white on black with a white edge from the baseline x, y.
func (s *sheet) region(name string, x, y int) {
	const px, st, side, up, tall, edge = layout.LabelPx, canvas.SansBold, 12, 40, 54, 3
	s.Panel(rectAt(x-side, y-up, s.StyledWidth(name, px, st)+side+side, tall), 0, edge, theme.Night, theme.White)
	s.StyledText(name, x, y, px, st, theme.White, canvas.Start)
}

// breadths are how wide the classes are drawn beside the Sun, the hottest first.
func breadths() (out []float64) {
	for _, c := range stars.AllClasses() {
		out = append(out, c.Figures().Width.Middle())
	}
	return out
}

// strip draws the seven classes side by side to one scale, on marked (FR-131).
func (s *sheet) strip(box image.Rectangle, on stars.Class) {
	const (
		edge, dotEdge        = 4, 5
		in, titleDown        = 24, 50
		side, floorUp        = 40, 76
		over                 = floorUp + 74 // the title's room with the floor's
		apart                = 56           // the least between two
		letterDown, letterPx = 54, 48
		least                = 0.9 // of the Sun: the room a letter needs
		markSide, markTop    = 34, 8
		markTall, markEdge   = 60, 6
	)
	s.Panel(box, 0, edge, theme.White, theme.Black)
	s.StyledText(widths, box.Min.X+in, box.Min.Y+titleDown, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	of, sum, widest := breadths(), 0.0, 0.0
	for _, b := range of {
		sum, widest = sum+max(b, least), max(widest, b)
	}
	room := float64(box.Dx() - side - side)
	scale := min(float64(box.Dy()-over)/2/widest, (room-float64(apart*(len(of)-1)))/2/sum)
	gap := (room - 2*scale*sum) / float64(len(of)-1)
	x, floor := float64(box.Min.X+side), box.Max.Y-floorUp
	for i, c := range stars.AllClasses() {
		r, half := of[i]*scale, max(of[i], least)*scale
		x += half
		s.dot(x, float64(floor)-r, r, dotEdge, theme.Class(c))
		s.StyledText(c.String(), int(x), floor+letterDown, letterPx, canvas.SansBold, theme.Black, canvas.Middle)
		if c == on {
			s.Panel(rectAt(int(x)-markSide, floor+markTop, markSide+markSide, markTall), 0, markEdge, nil, theme.Black)
		}
		x += half + gap
	}
}

// shares draws each class's part of all main-sequence stars as a bar from the
// baseline of at (FR-131).
func (s *sheet) shares(at layout.Class, said []string, on stars.Class) {
	const (
		firstDown       = 26
		barX, after     = 60, 16
		wordsRoom       = 250 // for a share beside the longest bar
		barUp, barUnder = 10, 10
		edge, onEdge    = 3, 6
		wordUp          = 21
	)
	x, y := at.Shares.X, at.Shares.Y
	s.StyledText(outOfAll, x, y, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	largest := 0.0
	for _, c := range stars.AllClasses() {
		largest = max(largest, c.Figures().Share)
	}
	y += firstDown
	for i, c := range stars.AllClasses() {
		long := int(float64(at.SharesRoom-barX-wordsRoom) * c.Figures().Share / largest)
		bar, wide, st := rectAt(x+barX, y+barUp, max(long, edge), at.Share-barUp-barUnder), edge, canvas.Sans
		if c == on {
			wide, st = onEdge, canvas.SansBold
		}
		s.Fill(bar, theme.Black)
		if inner := bar.Inset(wide); !inner.Empty() {
			s.Fill(inner, theme.Class(c))
		}
		base := y + at.Share - wordUp
		s.StyledText(c.String(), x, base, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
		s.StyledText(said[i], bar.Max.X+after, base, layout.LabelPx, st, theme.Black, canvas.Start)
		y += at.Share
	}
}

// classes draws the seven side by side on the front page's tile, their widths
// brought nearer to each other.
func (s *sheet) classes(r image.Rectangle) {
	const nearer, fills, edge = 0.6, 0.86, 5
	of, sum, widest := breadths(), 0.0, 0.0
	for i, b := range of {
		of[i] = math.Pow(b, nearer)
		sum, widest = sum+of[i], max(widest, of[i])
	}
	scale := min(float64(r.Dx())*fills/sum, float64(r.Dy())/widest) / 2
	gap := (float64(r.Dx()) - 2*scale*sum) / float64(len(of)-1)
	x := float64(r.Min.X)
	for i, c := range stars.AllClasses() {
		half := of[i] * scale
		s.dot(x+half, float64(r.Min.Y+r.Dy()/2), half, edge, theme.Class(c))
		x += 2*half + gap
	}
}
