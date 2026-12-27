package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/ui/theme"
)

// tag is a name to place on a crowded map: beside its marks, else at the end of a
// line to them.
type tag struct {
	lines []string
	// marks are the dots it names and mark all of them; x, y and r are the dot a
	// line to it starts at.
	marks   []image.Rectangle
	mark    image.Rectangle
	x, y, r float64
	// first is one that must be on the map, bold one that stands out.
	first, bold bool

	size image.Point
	at   *seat // nil until it is placed
	// seats are those worked out for it by how much is allowed for them; moved is
	// how often it made room for another.
	seats [allowances][]seat
	known [allowances]bool
	moved int
}

// seat is where a name may be, with the line to its star if it has one.
type seat struct {
	box  image.Rectangle
	line *leader
}

// What is allowed for a name's seat, the best first.
const (
	roomy   = iota // clear of the dots of other stars
	close          // almost at them
	crossed        // with a line across them
	allowances
)

// apart is how far a name keeps from the dots of others.
var apart = [allowances]int{12, 3, 3}

// tags places names on a map beside what is taken. Dots are the marks of its
// stars; every says that each name may have a line to its star.
type tags struct {
	labels
	dots  []image.Rectangle
	every bool
	// loose says that lines may cross one another.
	loose bool
}

const (
	tagGap   = 4 // between the lines of a name
	tagAside = 6 // after a name, so that the next does not run on from it
)

// place puts the names where nothing else is and answers those it found room for
// with the first line of each other.
func (t *tags) place(all []*tag) (placed []*tag, left []string) {
	t.dots = slices.DeleteFunc(slices.Clone(t.dots), func(d image.Rectangle) bool { return !d.Overlaps(t.within) })
	for _, g := range all {
		for _, l := range g.lines {
			g.size.X = max(g.size.X, t.s.StyledWidth(l, t.px, g.style())+tagAside)
		}
		g.size.Y = (t.px + tagGap) * len(g.lines)
	}
	t.settle(all)
	for _, g := range all {
		if g.at == nil && g.first {
			box, _ := t.beside(g.size, g.mark) // over what matters less
			g.at = &seat{box: box}
		}
		if g.at == nil {
			left = append(left, g.lines[0])
			continue
		}
		placed = append(placed, g)
	}
	return placed, left
}

// settle seats the names in order, those with room beside their marks before the
// others. Where every name should be there, one with no room takes that of others,
// which look for another seat; the seats kept are those that left the least over.
func (t *tags) settle(order []*tag) {
	const (
		moves  = 200 // before those left are given up
		strict = 100 // before lines may cross one another
	)
	t.workOut(order, roomy)
	var over []*tag
	for _, g := range order {
		if g.at = t.free(g, order, false); g.at == nil && g.first {
			g.at = t.free(g, order, true)
		}
		if g.at == nil {
			over = append(over, g)
		}
	}
	if t.every {
		t.workOut(over, close, crossed)
	}
	due, best := over, make([]*seat, len(order))
	keep := func() {
		over = slices.Clone(due)
		for i, g := range order {
			best[i] = g.at
		}
	}
	keep()
	for move := 0; move < moves && len(due) > 0 && t.every; move++ {
		t.loose = move >= strict
		g := due[0]
		due = due[1:]
		var out []*tag
		g.at, out = t.cheapest(g, order)
		for _, o := range out {
			o.at = nil
			o.moved++
		}
		due = append(due, out...)
		if g.at == nil {
			due = append(due, g) // there may be a seat once lines may cross
		}
		if worth(due) < worth(over) {
			keep()
		}
	}
	for i, g := range order {
		g.at = best[i]
	}
}

// workOut finds the seats of names that are sure to be asked for, on every core at once: a name's
// seats hang on what stays on the map, never on another name.
func (t *tags) workOut(of []*tag, allowed ...int) {
	canvas.Together(len(of), func(i int) {
		for _, a := range allowed {
			t.seats(of[i], a)
		}
	})
}

// worth is how much a name counts for beside others.
func (g *tag) worth() int {
	const first = 8
	if g.first {
		return first
	}
	return 1
}

func worth(of []*tag) (sum int) {
	for _, g := range of {
		sum += g.worth()
	}
	return sum
}

func (g *tag) style() canvas.Style {
	if g.bold {
		return canvas.SansBold
	}
	return canvas.Sans
}

// free is the best seat of a name that no other name is in the way of, nil for
// none; lines says that one with a line will do.
func (t *tags) free(g *tag, all []*tag, lines bool) *seat {
	for allowed := range allowances {
		for _, s := range t.seats(g, allowed) {
			if (lines || s.line == nil) && !slices.ContainsFunc(all, func(o *tag) bool { return o != g && o.at != nil && t.meet(s, *o.at) }) {
				return &s
			}
		}
	}
	return nil
}

// cheapest is the seat of a name that moves the fewest others, those moved often
// counting for more; it answers those too. It is nil where there is no seat.
func (t *tags) cheapest(g *tag, all []*tag) (best *seat, out []*tag) {
	least := math.MaxInt
	for allowed := range allowances {
		for _, s := range t.seats(g, allowed) {
			cost := allowed
			var others []*tag
			for _, o := range all {
				if o == g || o.at == nil || !t.meet(s, *o.at) {
					continue
				}
				others = append(others, o)
				if cost += o.worth() + o.moved; cost >= least {
					break
				}
			}
			if cost < least {
				best, out, least = &s, others, cost
			}
		}
	}
	return best, out
}

// seats are those of a name that nothing but another name may be in the way of and
// that less did not allow: beside its marks, then at the end of a line, the shortest first.
func (t *tags) seats(g *tag, allowed int) []seat {
	if g.known[allowed] {
		return g.seats[allowed]
	}
	g.known[allowed] = true
	add := func(s seat) {
		if t.stands(g, s, allowed) && (allowed == roomy || !t.stands(g, s, allowed-1)) {
			g.seats[allowed] = append(g.seats[allowed], s)
		}
	}
	if allowed < crossed {
		for _, r := range places(g.size, g.mark) {
			add(seat{box: r})
		}
	}
	if !t.every && !g.first {
		return g.seats[allowed]
	}
	const (
		nearest, furthest, step = 30, 640, 15
		ways                    = 40
		upright                 = 0.3 // of a line that goes neither right nor left
	)
	for far := float64(nearest); far < furthest; far += step {
		for way := range ways {
			sin, cos := math.Sincos(2 * math.Pi * float64(way) / ways)
			l := leader{g.x + g.r*cos, g.y + g.r*sin, g.x + far*cos, g.y + far*sin}
			at := image.Pt(int(l.x2), int(l.y2)-g.size.Y/2)
			switch {
			case cos < -upright:
				at.X -= g.size.X
			case cos < upright:
				at.X -= g.size.X / 2
				at.Y = int(l.y2)
				if sin < 0 {
					at.Y -= g.size.Y
				}
			}
			add(seat{image.Rectangle{Min: at, Max: at.Add(g.size)}, &l})
		}
	}
	return g.seats[allowed]
}

// stands reports whether a seat is on the map and clear of all that stays there.
func (t *tags) stands(g *tag, s seat, allowed int) bool {
	if t.over(s.box) > 0 {
		return false
	}
	own := func(r image.Rectangle) bool {
		return slices.ContainsFunc(g.marks, func(m image.Rectangle) bool { return m.Overlaps(r) })
	}
	for _, d := range t.dots {
		if keeps := apart[allowed]; s.box.Overlaps(d) || s.box.Overlaps(d.Inset(-keeps)) && !own(d) {
			return false
		}
		if s.line != nil && allowed != crossed && s.line.through(d) && !own(d) {
			return false
		}
	}
	return s.line == nil || !slices.ContainsFunc(t.taken, func(r image.Rectangle) bool { return s.line.through(r) && !own(r) })
}

// meet reports whether two names or their lines are in each other's way.
func (t *tags) meet(s, o seat) bool {
	return s.box.Overlaps(o.box) || s.line != nil && s.line.through(o.box) || o.line != nil && o.line.through(s.box) ||
		!t.loose && s.line != nil && o.line != nil && s.line.crosses(*o.line)
}

// leader is the line from a name to its star.
type leader struct{ x1, y1, x2, y2 float64 }

// through reports whether the line goes through r. Most of what it is asked about lies wholly to
// one side of it, which needs no division to tell.
func (l leader) through(r image.Rectangle) bool {
	left, top, right, bottom := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	if max(l.x1, l.x2) <= left || min(l.x1, l.x2) >= right || max(l.y1, l.y2) <= top || min(l.y1, l.y2) >= bottom {
		return false
	}
	inX, outX := within(l.x1, l.x2-l.x1, left, right)
	inY, outY := within(l.y1, l.y2-l.y1, top, bottom)
	return max(inX, inY) < min(outX, outY)
}

// within is the part of a line, from 0 to 1, that lies between two bounds one way; at is where it
// starts and along how far it goes. One that does not move that way lies between them all along.
func within(at, along, least, most float64) (from, to float64) {
	if along == 0 {
		return 0, 1
	}
	in, out := (least-at)/along, (most-at)/along
	return max(0, min(in, out)), min(1, max(in, out))
}

// crosses reports whether two lines cross.
func (l leader) crosses(o leader) bool {
	side := func(l leader, x, y float64) bool { return (l.x2-l.x1)*(y-l.y1) > (l.y2-l.y1)*(x-l.x1) }
	return side(l, o.x1, o.y1) != side(l, o.x2, o.y2) && side(o, l.x1, l.y1) != side(o, l.x2, l.y2)
}

// draw writes the names, their lines under them.
func (t *tags) draw(placed []*tag) {
	const wide = 3
	for _, g := range placed {
		if l := g.at.line; l != nil {
			t.s.Line(l.x1, l.y1, l.x2, l.y2, wide, theme.Black)
		}
	}
	for _, g := range placed {
		for i, words := range g.lines {
			t.s.edged(words, g.at.box.Min.X, g.at.box.Min.Y+(t.px+tagGap)*i+t.drop(), t.px, g.style(), canvas.Start)
		}
	}
}
