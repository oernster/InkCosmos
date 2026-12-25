package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/ui/layout"
)

// labels places the names on a map so that none lies on a mark, a button or
// another name wherever there is room for that.
type labels struct {
	s *sheet
	// within is the map; taken what is already on it.
	within image.Rectangle
	taken  []image.Rectangle
}

func (l *labels) take(r image.Rectangle) { l.taken = append(l.taken, r) }

// over is how much of r is off the map or on something else.
func (l *labels) over(r image.Rectangle) int {
	area := func(r image.Rectangle) int { return r.Dx() * r.Dy() }
	out := area(r) - area(r.Intersect(l.within))
	for _, t := range l.taken {
		out += area(r.Intersect(t))
	}
	return out
}

// name writes a mark's name beside it: to its right, else its left, under it or
// over it, whichever is first to be clear or lies on the least.
func (l *labels) name(words string, mark image.Rectangle) {
	const px, st, gap = layout.LabelPx, canvas.SansBold, 8
	w, h := l.s.StyledWidth(words, px, st), px
	x, y := (mark.Min.X+mark.Max.X-w)/2, (mark.Min.Y+mark.Max.Y-h)/2
	best, least := image.Rectangle{}, -1
	for _, at := range []image.Point{{mark.Max.X + gap, y}, {mark.Min.X - gap - w, y}, {x, mark.Max.Y}, {x, mark.Min.Y - h}} {
		r := rectAt(at.X, at.Y, w, h)
		if over := l.over(r); least < 0 || over < least {
			best, least = r, over
		}
	}
	l.take(best)
	const drop = 34 // from the top of a name to its baseline
	l.s.edged(words, best.Min.X, best.Min.Y+drop, px, st, canvas.Start)
}

// squareAt is the square of half side r about x, y.
func squareAt(x, y, r float64) image.Rectangle {
	return image.Rect(int(x-r), int(y-r), int(x+r), int(y+r))
}
