package paint

import (
	"image"
	"math/rand/v2"
	"testing"
)

// A line is through a box when some point of it is inside: the quick answer for a box to one side
// must be what looking at the whole line gives.
func TestALineIsThroughWhatItEnters(t *testing.T) {
	t.Parallel()
	const seed, tries, room, steps = 3, 20_000, 40, 400
	random := rand.New(rand.NewPCG(seed, seed))
	at := func() float64 { return float64(random.IntN(room)) }
	through := 0
	for range tries {
		l := leader{at(), at(), at(), at()}
		r := image.Rect(random.IntN(room), random.IntN(room), random.IntN(room), random.IntN(room))
		if r.Empty() {
			continue
		}
		inside := false
		for i := range steps + 1 {
			f := float64(i) / steps
			x, y := l.x1+(l.x2-l.x1)*f, l.y1+(l.y2-l.y1)*f
			inside = inside || x > float64(r.Min.X) && x < float64(r.Max.X) && y > float64(r.Min.Y) && y < float64(r.Max.Y)
		}
		if l.x1 == l.x2 && l.y1 == l.y2 {
			continue // no line
		}
		if got := l.through(r); inside && !got || got && !inside && !grazes(l, r) {
			t.Fatalf("%v through %v: %v, a look along it says %v", l, r, got, inside)
		} else if got {
			through++
		}
	}
	if through == 0 || through == tries {
		t.Errorf("%d of %d lines are through", through, tries)
	}
}

// grazes reports whether so little of a line is in a box that a look along it can miss it.
func grazes(l leader, r image.Rectangle) bool {
	const little = 0.0026 // just over the step of the look
	inX, outX := within(l.x1, l.x2-l.x1, float64(r.Min.X), float64(r.Max.X))
	inY, outY := within(l.y1, l.y2-l.y1, float64(r.Min.Y), float64(r.Max.Y))
	return min(outX, outY)-max(inX, inY) <= little
}
