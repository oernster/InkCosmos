package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
)

// labels places the names on a map so that none lies on a mark, a button or
// another name wherever there is room for that.
type labels struct {
	s *sheet
	// within is the map; taken what is already on it.
	within image.Rectangle
	taken  []image.Rectangle
	// px is how tall the names are.
	px int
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

// name writes a mark's name beside it, where it lies on the least.
func (l *labels) name(words string, mark image.Rectangle) {
	at, _ := l.beside(words, mark)
	l.write(words, at)
}

// clear writes a mark's name beside it only where it lies on nothing.
func (l *labels) clear(words string, mark image.Rectangle) {
	if at, over := l.beside(words, mark); over == 0 {
		l.write(words, at)
	}
}

const nameStyle = canvas.SansBold

// beside is the place of a mark's name: to its right, else its left, under it or
// over it, whichever is first to be clear or lies on the least, which is told.
func (l *labels) beside(words string, mark image.Rectangle) (best image.Rectangle, least int) {
	const gap = 8
	w, h := l.s.StyledWidth(words, l.px, nameStyle), l.px
	x, y := (mark.Min.X+mark.Max.X-w)/2, (mark.Min.Y+mark.Max.Y-h)/2
	least = -1
	for _, at := range []image.Point{{mark.Max.X + gap, y}, {mark.Min.X - gap - w, y}, {x, mark.Max.Y}, {x, mark.Min.Y - h}} {
		r := rectAt(at.X, at.Y, w, h)
		if over := l.over(r); least < 0 || over < least {
			best, least = r, over
		}
	}
	return best, least
}

func (l *labels) write(words string, at image.Rectangle) {
	const drop, of = 17, 20 // the parts of a name's height its baseline is down
	l.take(at)
	l.s.edged(words, at.Min.X, at.Min.Y+l.px*drop/of, l.px, nameStyle, canvas.Start)
}

// squareAt is the square of half side r about x, y.
func squareAt(x, y, r float64) image.Rectangle {
	return image.Rect(int(x-r), int(y-r), int(x+r), int(y+r))
}
