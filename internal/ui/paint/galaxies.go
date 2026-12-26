package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// GalaxiesPicture is the galaxy on the front page's tile.
const GalaxiesPicture = "galaxies/whirlpool-galaxy"

// sortNames are what the map's key calls each sort; one alone is called onlySort.
var sortNames = [galaxies.Sorts]string{galaxies.Galaxy: "Galaxies", galaxies.Red: "Bright red galaxies", galaxies.Quasar: "Quasars"}

const onlySort = "Each dot is a galaxy"

// speck is how a sort's dots are drawn, by its reach either way: small enough
// that forty thousand of them can be told apart. Each is a square without its
// corners.
var speck = [galaxies.Sorts]struct {
	long, short int
	col         color.Color
}{galaxies.Galaxy: {2, 1, theme.Black}, galaxies.Red: {2, 1, theme.RedGalaxy}, galaxies.Quasar: {3, 1, theme.Quasar}}

// galaxiesHead draws the head of a page of the galaxies with the buttons for all
// of its pages.
func (s *sheet) galaxiesHead(view application.GalaxiesView, views []application.Choice) {
	s.titled(application.Galaxies.String(), view.Kind())
	s.choices(s.g.Galaxies.Views, views, layout.LongPx, View)
}

// GalaxyMap draws a strip of the sky with what is told of the place tapped
// (FR-120 to FR-122). says is what came of asking for its article, empty for
// nothing.
func (p *Painter) GalaxyMap(of application.MapPage, credit, says string) Drawn {
	const reachPx = 48
	s, at := p.sheet(), p.g.Galaxies.Map
	s.galaxiesHead(application.GalaxyMap, of.Views)
	s.fan(at, of)
	s.mapKey(at, of.Sorts)
	s.choices(at.Reaches, of.Reaches, reachPx, Reach)

	title := at.Title
	s.shrunk(of.Title, title.Point, title.Room, canvas.SansBold, canvas.Start, title.Px, layout.LabelPx)
	y := s.facts(of.Facts, title.X, at.FactsY, at.Room, at.Step)
	if at.Hint.Most > 0 {
		y = s.Block(of.Hint, image.Pt(title.X, y+at.Hint.Down), title.Room, at.Hint.Step, at.Hint.Most, at.Hint.Px, canvas.Sans)
	}
	note := image.Pt(title.X, y+at.Note.Down)
	if says != "" {
		y = s.warned(says, note, at.Room, at.Note.Step, at.Note.Most, at.Note.Px)
	} else {
		y = s.Block(of.Note, note, at.Room, at.Note.Step, at.Note.Most, at.Note.Px, canvas.Sans)
	}
	low := y - at.Note.Step
	if at.Read.Min.Y > at.FactsY {
		s.above(of.Title, low, at.Read)
	}
	s.Button(at.Read, readLabel, false, Read, 0)
	return s.footed(controls[application.Galaxies], of.Title, credit, max(low, at.Reaches[0].Max.Y))
}

// fan draws everything measured in the strip, the Earth at its point.
func (s *sheet) fan(at layout.GalaxyMap, of application.MapPage) {
	const (
		edge, ringWide           = 4, 3
		earth, earthEdge         = 13, 4
		nameX, nameY             = 26, 34
		scaleX, scaleY           = 18, 44
		ringX, ringY             = 14, 34
		aside                    = 8
		round, under, over, half = 26, 16, 8, 2 // the ring round the place tapped
	)
	s.Panel(at.Map, 0, ruleWidth, theme.White, theme.Black)
	for _, d := range of.Dots {
		x, y := at.At(d.Turn, d.Part)
		k, px, py := speck[d.Sort], int(math.Round(x)), int(math.Round(y))
		s.Fill(image.Rect(px-k.long, py-k.short, px+k.long, py+k.short), k.col)
		s.Fill(image.Rect(px-k.short, py-k.long, px+k.short, py+k.long), k.col)
	}
	x, y := at.Earth()
	arc := func(part float64) (out line) {
		const points = 60
		for i := range points + 1 {
			ax, ay := at.At(galaxies.Half*(2*float64(i)/points-1), part)
			out = append(out, [2]float64{ax, ay})
		}
		return out
	}
	rim := append(line{{x, y}}, arc(1)...)
	screens.Strokes(s.Canvas, theme.Black, edge, append(rim, rim[0]))
	for _, r := range of.Rings {
		if r.Part < 1 { // the furthest is the edge itself
			screens.Strokes(s.Canvas, theme.Orbit, ringWide, dashes(arc(r.Part))...)
		}
	}
	for _, r := range of.Rings {
		rx, ry := at.At(galaxies.Half, r.Part)
		// One with no room outside the edge goes in from the frame and as far down
		// as clears the edge.
		x := min(int(rx)+ringX, at.Map.Max.X-aside-s.StyledWidth(r.Name, layout.LeastPx, canvas.Sans))
		in := max(0, rx-float64(x))
		s.edged(r.Name, x, int(ry+in/math.Tan(galaxies.Half))+ringY, layout.LeastPx, canvas.Sans, canvas.Start)
	}
	s.dot(x, y, earth, earthEdge, theme.Body(planets.Earth))
	s.edged(application.EarthName, int(x)+nameX, int(y)+nameY, layout.LabelPx, canvas.SansBold, canvas.Start)
	s.edged(application.MapScale, at.Map.Min.X+scaleX, at.Map.Min.Y+scaleY, layout.LeastPx, canvas.Sans, canvas.Start)
	tx, ty := at.At(of.Tapped.Turn, of.Tapped.Part)
	s.Ring(tx, ty, round+under/half, under, theme.White)
	s.Ring(tx, ty, round+over/half, over, theme.Tapped)
	s.Spot(at.Map, Touch, 0)
}

// mapKey names the sorts of dots on the map.
func (s *sheet) mapKey(at layout.GalaxyMap, of []galaxies.Sort) {
	const dot, edge, up, first, wordsIn, apart = 11, 3, 12, 14, 36, 50
	x := at.Map.Min.X
	for _, k := range of {
		words := sortNames[k]
		if len(of) == 1 {
			words = onlySort
		}
		s.dot(float64(x+first), float64(at.KeyY-up), dot, edge, speck[k].col)
		x = s.StyledText(words, x+wordsIn, at.KeyY, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start) + apart
	}
}
