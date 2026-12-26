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

// around draws the map: the rings about the Sun, the stars and the names worth
// their room.
func (s *sheet) around(at layout.Nearby, of application.NearbyPage) {
	const (
		ringWide          = 3
		sun, sunEdge      = 18, 6
		ringOut, ringThin = 16, 6 // round the star told of
		turn              = 0.35  // where the rings' numbers are, from straight down
		aside, below      = 8, 4
		inside, down      = 18, 44
	)
	s.Panel(at.Map, 0, ruleWidth, theme.White, theme.Black)
	x, y := at.Sun()
	radius := at.Radius()
	sin, cos := math.Sincos(turn)
	names := labels{s: s, within: at.Map.Inset(inside), px: nearbyNamePx}
	for _, r := range of.Rings {
		s.Ring(x, y, r/of.Reach*radius, ringWide, theme.Orbit)
	}
	g := grains[slices.IndexFunc(of.Reaches, func(c application.Choice) bool { return c.On })]
	marks := make([]image.Rectangle, len(of.Stars))
	for i, star := range of.Stars {
		r := g.dot * (1 + float64(star.Size)/2)
		sx, sy := x+star.Across*radius, y+star.Down*radius
		s.dot(sx, sy, r, g.edge, sortHue(star.Sort))
		marks[i] = squareAt(sx, sy, r)
	}
	s.dot(x, y, sun, sunEdge, theme.Sun)
	for _, r := range of.Rings {
		words, at := fmt.Sprint(r), image.Pt(int(x+r/of.Reach*radius*sin)+aside, int(y+r/of.Reach*radius*cos)+below)
		s.edged(words, at.X, at.Y, layout.LeastPx, canvas.Sans, canvas.Start)
		names.take(image.Rect(at.X, at.Y-layout.LeastPx, at.X+s.StyledWidth(words, layout.LeastPx, canvas.Sans), at.Y))
	}
	s.edged(application.Centre, at.Map.Min.X+inside, at.Map.Min.Y+down, nearbyNamePx, canvas.Sans, canvas.Start)
	names.take(image.Rect(at.Map.Min.X, at.Map.Min.Y, at.Map.Min.X+inside+s.StyledWidth(application.Centre, nearbyNamePx, canvas.Sans), at.Map.Min.Y+layout.NamePx))
	sunAt := squareAt(x, y, sun+sunEdge)
	names.take(sunAt)
	if c := of.Chosen; c != nil {
		r := g.dot*(1+float64(c.Size)/2) + ringOut
		cx, cy := x+c.Across*radius, y+c.Down*radius
		s.Ring(cx, cy, r, ringThin, theme.Black)
		ring := squareAt(cx, cy, r+ringThin)
		names.name(c.Name, ring)
		names.take(ring)
	}
	if grains[0] == g { // further out the dots leave no room to keep clear of
		names.taken = append(names.taken, marks...)
	}
	names.name(application.SolName, sunAt)
	for i, star := range of.Stars {
		if star.Named && (of.Chosen == nil || of.Chosen.Name != star.Name) {
			names.clear(star.Name, marks[i])
		}
	}
	s.Spot(at.Map, Touch, 0)
}

// sortHue is what a sort of star is coloured in.
func sortHue(of stars.Sort) color.RGBA {
	switch of {
	case stars.White:
		return theme.Black
	case stars.Unlisted:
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
		s.dot(float64(x+dot), float64(at.KeyY-up), dot, edge, sortHue(k.Sort))
		x = s.StyledText(words[i], x+wordsIn, at.KeyY, layout.AxisPx, canvas.Sans, theme.Black, canvas.Start) + room/max(len(of)-1, 1)
	}
}

// star draws what is told of a star, then how many there are; it answers how far
// down that goes.
func (s *sheet) star(at layout.Nearby, of application.NearbyPage, says string) int {
	const factGap, readUp, listedDown = 30, 44, 56
	s.title(at.Column, of.Name)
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
