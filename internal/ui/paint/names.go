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
	// plain names are not bold.
	plain bool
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
	at, _ := l.beside(l.size(words), mark)
	l.write(words, at)
}

// clear writes a mark's name beside it only where it lies on nothing.
func (l *labels) clear(words string, mark image.Rectangle) {
	if at, over := l.beside(l.size(words), mark); over == 0 {
		l.write(words, at)
	}
}

func (l *labels) style() canvas.Style {
	if l.plain {
		return canvas.Sans
	}
	return canvas.SansBold
}

func (l *labels) size(words string) image.Point {
	return image.Pt(l.s.StyledWidth(words, l.px, l.style()), l.px)
}

// beside is the place of a mark's name, whichever is first to be clear or lies on
// the least, which is told.
func (l *labels) beside(size image.Point, mark image.Rectangle) (best image.Rectangle, least int) {
	least = -1
	for _, r := range places(size, mark) {
		if over := l.over(r); least < 0 || over < least {
			best, least = r, over
		}
	}
	return best, least
}

// places are those a mark's name may be in, the best first: to its right, else
// its left, under it, over it or at one of its corners.
func places(size image.Point, mark image.Rectangle) (out []image.Rectangle) {
	const gap = 8
	w, h := size.X, size.Y
	x, y := (mark.Min.X+mark.Max.X-w)/2, (mark.Min.Y+mark.Max.Y-h)/2
	right, left, under, above := mark.Max.X+gap, mark.Min.X-gap-w, mark.Max.Y, mark.Min.Y-h
	for _, at := range []image.Point{{right, y}, {left, y}, {x, under}, {x, above}, {right, under - h/2}, {right, above + h/2}, {left, under - h/2}, {left, above + h/2}, {mark.Min.X, under}, {mark.Min.X, above}, {mark.Max.X - w, under}, {mark.Max.X - w, above}} {
		out = append(out, rectAt(at.X, at.Y, w, h))
	}
	return out
}

// drop is how far down a name its baseline is.
func (l *labels) drop() int {
	const parts, of = 17, 20
	return l.px * parts / of
}

func (l *labels) write(words string, at image.Rectangle) {
	l.take(at)
	l.s.edged(words, at.Min.X, at.Min.Y+l.drop(), l.px, l.style(), canvas.Start)
}

// squareAt is the square of half side r about x, y.
func squareAt(x, y, r float64) image.Rectangle {
	return image.Rect(int(x-r), int(y-r), int(x+r), int(y+r))
}
