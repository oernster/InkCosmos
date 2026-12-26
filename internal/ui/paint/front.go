package paint

import (
	"image"
	"math"
	"math/rand/v2"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Front draws the front page: a tile for each subject (FR-001).
func (p *Painter) Front() Drawn {
	const edge, inside = 4, 10
	s, at := p.sheet(), p.g.Front
	mid := s.g.Width / 2
	s.picture(p.mark, at.Mark)
	s.StyledText(p.about.Title, mid, at.NameY, layout.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(application.Subtitle, mid, at.TagY, layout.LabelPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	for i, of := range application.Subjects {
		t := at.Tiles[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		s.art(of, t.Art)
		s.label(of.String(), t.Name.X, t.Name.Y, t.Box.Dx()-inside-inside, t.NamePx, canvas.SansBold, canvas.Middle)
		s.Spot(t.Box, Open, i)
	}
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	s.bookmarks()
	return s.menu()
}

// bookmarks draws the front page's one control along the foot.
func (s *sheet) bookmarks() {
	const signX, signY, wordX, wordY = 28, 38, 74, 57
	word := bookmarked
	x, y := layout.Margin, s.g.NavY
	word.sign.draw(s.Within(1, image.Pt(x+signX, y+signY)))
	end := s.StyledText(word.label, x+wordX, y+wordY, layout.ReadPx, canvas.Sans, theme.Black, canvas.Start)
	s.Spot(image.Rect(x, y, end, s.g.MenuControl.Max.Y), Go, layout.NavBookmarks)
}

// art draws a subject's sign on its tile.
func (s *sheet) art(of application.Subject, r image.Rectangle) {
	x, y := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2)
	reach := float64(min(r.Dx(), r.Dy())) / 2
	switch of {
	case application.History:
		s.growing(r)
	case application.Solar:
		s.circling(x, y, reach)
	case application.Exoplanets:
		const world, planetX, planetY, planet, edge = 0.85, 0.28, 0.2, 0.2, 4
		s.dot(x, y, reach*world, edge, theme.World)
		s.Disc(x+reach*planetX, y+reach*planetY, reach*planet, theme.Black)
	case application.Nearby:
		s.neighbours(x, y, reach)
	case application.Kinds:
		s.classes(r)
	case application.Lives:
		s.swelling(r)
	case application.Future:
		s.cooling(r)
	case application.Eclipses:
		s.covering(x, y, reach)
	case application.Sky:
		s.overground(r)
	case application.Nebulae:
		s.photographs(s.p.whole, []string{FrontPicture}, []image.Rectangle{r}, true)
	case application.Galaxies:
		s.photographs(s.p.whole, []string{GalaxiesPicture}, []image.Rectangle{r}, true)
	}
}

// growing draws the universe widening from left to right with its galaxies.
func (s *sheet) growing(r image.Rectangle) {
	const (
		points          = 40
		narrow, wide    = 0.06, 0.4 // of the drawing's height, either side
		bend            = 0.45
		galaxies        = 26
		from, to        = 0.35, 0.97
		inside          = 0.8
		smallest, grows = 5, 9
		seed            = 4
		edge            = 2
	)
	mid := float64(r.Min.Y + r.Dy()/2)
	half := func(along float64) float64 { return float64(r.Dy()) * (narrow + wide*math.Pow(along, bend)) }
	over, under := line{}, line{}
	for i := range points + 1 {
		along := float64(i) / points
		x := between(r.Min.X, r.Max.X, along)
		over = append(over, [2]float64{x, mid - half(along)})
		under = append(line{{x, mid + half(along)}}, under...)
	}
	shape := append(over, under...)
	s.Polygon(shape, theme.Radiation)
	screens.Strokes(s.Canvas, theme.Black, edge, append(shape, shape[0]))
	random := rand.New(rand.NewPCG(seed, seed))
	for i := range galaxies {
		along := from + (to-from)*random.Float64()
		y := mid + inside*half(along)*(2*random.Float64()-1)
		s.dot(between(r.Min.X, r.Max.X, along), y, smallest+grows*along, edge, theme.Lights[i%len(theme.Lights)])
	}
}

// circling draws three planets going round the Sun.
func (s *sheet) circling(x, y, reach float64) {
	const sun, smallest, grows, edge = 0.15, 0.05, 0.035, 4
	for i, o := range []struct{ far, at float64 }{{0.36, 0.6}, {0.62, 2.6}, {0.88, 4.4}} {
		s.Ring(x, y, reach*o.far, edge, theme.Black)
		sin, cos := math.Sincos(o.at)
		col := theme.Lights[i%2]
		if i == 2 {
			col = theme.World
		}
		s.dot(x+reach*o.far*cos, y+reach*o.far*sin, reach*(smallest+grows*float64(i)), edge, col)
	}
	s.dot(x, y, reach*sun, edge, theme.Sun)
}
