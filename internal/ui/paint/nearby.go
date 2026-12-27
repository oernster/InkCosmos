package paint

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// grain is how a map's stars are drawn: the least a dot's radius is and the
// width of its edge.
type grain struct{ dot, edge float64 }

// grains are those of each distance offered, the nearest first.
var grains = []grain{{12, 3}, {8, 2}, {5, 1.5}}

const nearbyNamePx = 34

// Nearby draws the map of the nearby stars with what is told of one (FR-100 to
// FR-104). says is what came of asking for its article, empty for nothing.
func (p *Painter) Nearby(of application.NearbyPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Nearby
	s.head(application.Nearby)
	s.when(of.Heading)
	s.around(at, of)
	s.sorts(at, of.Key)
	s.shrunk(application.KeyNote, image.Pt(at.Map.Min.X, at.SortsY), at.Map.Dx(), canvas.Sans, canvas.Start, nearbyNamePx, layout.LeastPx)
	for i, c := range of.Reaches {
		s.pressed(at.Reaches[i], c, layout.LongPx, Reach, i)
	}
	return s.foot(application.Nearby, credit, s.star(at, of, says))
}

// around draws the map: the rings about Sol, the stars and their names.
func (s *sheet) around(at layout.Nearby, of application.NearbyPage) {
	const (
		ringWide          = 3
		sun, sunEdge      = 18, 6
		ringOut, ringThin = 16, 6 // round the star told of
		turn              = 0.35  // where the rings' numbers are, from straight down
		aside, below      = 8, 4
		inside, down      = 12, 44
		edge              = 6    // of the map, that names keep off
		grows             = 0.25 // of a dot's size for each time the map is larger
	)
	s.Panel(at.Map, 0, ruleWidth, theme.White, theme.Black)
	whole := s.Img
	s.Img = whole.SubImage(at.Map.Inset(ruleWidth)).(*image.RGBA) // what is larger than the map ends at its edge
	middleX, middleY := at.Middle()
	radius := at.Radius()
	x, y := middleX+of.SolAcross*radius, middleY+of.SolDown*radius
	sin, cos := math.Sincos(turn)
	names := tags{labels: labels{s: s, within: at.Map.Inset(ruleWidth), px: layout.LeastPx}, every: of.EveryName}
	ring := func(r float64) float64 { return r / of.Reach * of.Larger * radius }
	s.Shared(at.Map, func(c canvas.Canvas) { // a ring is as large as the map
		for _, r := range of.Rings {
			c.Ring(x, y, ring(r), ringWide, theme.Orbit)
		}
	})
	g := grains[slices.IndexFunc(of.Reaches, func(c application.Choice) bool { return c.On })]
	g.dot *= 1 + (of.Larger-1)*grows
	size := func(star application.MapStar) float64 { return g.dot * (1 + float64(star.Size)/2) }
	marks := make([]image.Rectangle, len(of.Stars))
	for i, star := range of.Stars {
		sx, sy := middleX+star.Across*radius, middleY+star.Down*radius
		s.sorted(sx, sy, size(star), g.edge, star.Sort)
		marks[i] = squareAt(sx, sy, size(star))
	}
	s.dot(x, y, sun, sunEdge, theme.Sun)
	for _, r := range of.Rings {
		words, at := fmt.Sprint(r), image.Pt(int(x+ring(r)*sin)+aside, int(y+ring(r)*cos)+below)
		s.edged(words, at.X, at.Y, layout.LeastPx, canvas.Sans, canvas.Start)
		names.take(image.Rect(at.X, at.Y-layout.LeastPx, at.X+s.StyledWidth(words, layout.LeastPx, canvas.Sans), at.Y))
	}
	if !of.Zoomed {
		s.edged(application.Centre, at.Map.Min.X+inside, at.Map.Min.Y+down, layout.LeastPx, canvas.Sans, canvas.Start)
		names.take(image.Rect(at.Map.Min.X, at.Map.Min.Y, at.Map.Min.X+inside+s.StyledWidth(application.Centre, layout.LeastPx, canvas.Sans), at.Map.Min.Y+layout.NamePx))
	}
	sol := &tag{lines: []string{application.SolName}, marks: []image.Rectangle{squareAt(x, y, sun+sunEdge)}, x: x, y: y, r: sun, first: true}
	names.take(sol.marks[0])
	var told *image.Rectangle
	if c := of.Chosen; c != nil {
		r := size(*c) + ringOut
		cx, cy := middleX+c.Across*radius, middleY+c.Down*radius
		s.Ring(cx, cy, r, ringThin, theme.Black)
		about := squareAt(cx, cy, r+ringThin)
		told = &about
		names.take(about)
	}
	if of.Zooms {
		names.take(at.Zooms[0].Union(at.Zooms[1]).Inset(-inside))
	}
	placed, lost := names.place(s.starTags(of, &names, marks, told, sol))
	if of.EveryName {
		s.Cut = append(s.Cut, lost...)
	}
	names.draw(placed)
	s.Img = whole
	if of.Zooms {
		s.zooms(at, of.Zoomed)
	}
	for i, r := range at.Taps(of.Zooms) {
		s.Spot(r, Touch, i)
	}
}

// starTags are the names to place on the map: those that must be there with Sol's,
// then the others whose stars are wholly on it.
func (s *sheet) starTags(of application.NearbyPage, names *tags, marks []image.Rectangle, told *image.Rectangle, sol *tag) (out []*tag) {
	if of.EveryName || of.Zooms { // further out the dots leave no room to keep clear of
		names.dots = marks
	}
	buttons := s.g.Nearby.Zooms[0].Union(s.g.Nearby.Zooms[1])
	add := func(g *tag) {
		if at := image.Pt(int(g.x), int(g.y)); squareAt(g.x, g.y, g.r).In(s.g.Nearby.Map) && !(of.Zooms && at.In(buttons)) {
			out = append(out, g)
		}
	}
	solDue := true
	for _, n := range of.Names {
		if !n.First && solDue {
			add(sol)
			solDue = false
		}
		g := &tag{lines: n.Lines, first: n.First, bold: n.Told}
		for i, star := range n.Stars {
			m := marks[star]
			g.marks = append(g.marks, m)
			if i == 0 {
				g.mark, g.x, g.y, g.r = m, float64(m.Min.X+m.Max.X)/2, float64(m.Min.Y+m.Max.Y)/2, float64(m.Dx())/2
			}
			g.mark = g.mark.Union(m)
		}
		if n.Told && told != nil {
			g.marks, g.mark, g.r = append(g.marks, *told), g.mark.Union(*told), float64(told.Dx())/2
		}
		add(g)
	}
	if solDue {
		add(sol)
	}
	return out
}

// zooms draws the buttons that draw the map larger or whole again; the one that
// would change nothing is grey.
func (s *sheet) zooms(at layout.Nearby, zoomed bool) {
	const px, drop, edge = 60, 20, 4
	for i, sign := range []string{"−", "+"} {
		r, ink := at.Zooms[i], theme.Black
		if (i == 1) == zoomed {
			ink = theme.Idle
		}
		s.Panel(r, 0, edge, theme.White, ink)
		s.StyledText(sign, (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2+drop, px, canvas.SansBold, ink, canvas.Middle)
		s.Spot(r, Zoom, i)
	}
}

// sorted draws a star's dot by its sort: one whose type is not listed is hollow.
func (s *sheet) sorted(x, y, r, edge float64, of stars.Sort) {
	if of == stars.Unlisted {
		s.dot(x, y, r, edge, theme.White)
		s.Disc(x, y, r-edge, theme.Idle)
		s.Disc(x, y, r-edge-edge, theme.White)
		return
	}
	s.dot(x, y, r, edge, sortHue(of))
}

// sortHue is what a listed sort of star is coloured in.
func sortHue(of stars.Sort) color.RGBA {
	switch of {
	case stars.White:
		return theme.Black
	case stars.Cool:
		return theme.Idle
	}
	return theme.Class(stars.Class(of))
}

// sorts draws the key: the sorts of star in their colours with their letters and counts,
// evenly over the map's width.
func (s *sheet) sorts(at layout.Nearby, of []application.SortCount) {
	const dot, edge, apart, up, inside = 15, 4, 24, 13, 10
	const wordsIn = dot + dot + apart/2
	x := at.Map.Min.X + inside
	room, words := at.Map.Dx()-inside-inside, make([]string, len(of))
	for i, k := range of {
		words[i] = k.Sort.Letter() + " " + k.Count
		room -= wordsIn + s.StyledWidth(words[i], layout.AxisPx, canvas.Sans)
	}
	for i, k := range of {
		s.sorted(float64(x+dot), float64(at.KeyY-up), dot, edge, k.Sort)
		x = s.StyledText(words[i], x+wordsIn, at.KeyY, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start) + room/max(len(of)-1, 1)
	}
}

// star draws what is told of a star, then how many there are; it answers how far
// down that goes.
func (s *sheet) star(at layout.Nearby, of application.NearbyPage, says string) int {
	const factGap, readUp, listedDown = 30, 44, 56
	s.shrunk(of.Name, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, layout.NamePx, layout.LeastPx)
	read, y := at.Read, at.FactsY
	if y == 0 {
		y = at.WordsY
		if of.Words != "" {
			size := s.sized(of.Words, at.Room, at.Sizes)
			y = s.Block(of.Words, image.Pt(at.X, at.WordsY), at.Room, size.Step, size.Most, size.Px, canvas.Sans) + factGap
		}
	}
	room := (at.Listed.Room - (at.Facts-1)*at.FactApart) / at.Facts
	facts := slices.Clone(of.Facts)
	for i, f := range facts {
		if f.Name == application.SeenName && at.Facts > 1 {
			facts[i].Name = application.SeenShort
		}
	}
	for i := 0; i < len(facts); i += at.Facts {
		next := y
		for j, f := range facts[i:min(i+at.Facts, len(facts))] {
			next = s.facts([]application.Fact{f}, at.X+j*(room+at.FactApart), y, room, at.FactStep)
		}
		y = next
	}
	listed := at.Listed
	if listed.Y == 0 {
		read = read.Add(image.Pt(0, y-readUp))
		listed.X, listed.Y = at.X, read.Max.Y+listedDown
		if !of.Reads {
			listed.Y = y
		}
	}
	if of.Reads {
		s.Button(read, readLabel, false, Read, 0)
	}
	y = s.Block(of.Listed, listed.Point, listed.Room, listed.Step, listed.Most, listed.Px, canvas.Sans)
	const noteLines = 2
	if says != "" {
		return s.warned(says, image.Pt(listed.X, y), listed.Room, listed.Step, noteLines, listed.Px) - listed.Step
	}
	return s.Block(of.Note, image.Pt(listed.X, y), listed.Room, listed.Step, noteLines, listed.Px, canvas.Sans) - listed.Step
}

// neighbours draws stars of every colour about the Sun, for the front page.
func (s *sheet) neighbours(x, y, reach float64) {
	const (
		dots, edge     = 16, 3
		small, grows   = 0.045, 0.05
		nearest, sun   = 0.3, 0.13
		rings, whole   = 3, 1.0
		seed, eachTurn = 9, 2.4 // radians on from the last, so that none is on another
	)
	for i := range rings {
		s.Ring(x, y, reach*float64(i+1)/rings, edge, theme.Orbit)
	}
	random := rand.New(rand.NewPCG(seed, seed))
	for i := range dots {
		sin, cos := math.Sincos(float64(i) * eachTurn)
		far := reach * (nearest + (whole-nearest-small)*float64(i)/dots)
		s.dot(x+far*cos, y+far*sin, reach*(small+grows*random.Float64()), edge, theme.Class(stars.Class(1+i%int(stars.Classes-1))))
	}
	s.dot(x, y, reach*sun, edge, theme.Sun)
}
