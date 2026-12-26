package planets

// View is which part of the Solar System is drawn and how (FR-042). What is kept
// has its number, so a new one goes at the end.
type View int

const (
	// Inner is the planets out to Mars inside the asteroid belt and Outer those
	// beyond it with Pluto, both with their orbits to scale.
	Inner View = iota
	Outer
	// Orrery is all of them on rings evenly spaced (FR-048).
	Orrery
	// Pair is Pluto and Charon about the point they circle (FR-050).
	Pair
	Views
)

// AllViews are the views in the order they are offered.
var AllViews = []View{Inner, Outer, Pair, Orrery}

// The asteroid belt's edges in kilometres from the Sun: where asteroids that go
// round four times and twice to Jupiter's once are cleared away (FR-049).
const (
	BeltFrom = 2.06 * AU
	BeltTo   = 3.27 * AU
)

// frames are the middle of what each view to scale draws beside the Sun and how
// far it reaches from there to each side, in au: the inner planets are drawn
// about the Sun with the belt round them; Pluto's orbit lies so far to one side
// that the outer ones are not.
var frames = [Views]struct {
	middle Vec
	reach  float64
}{Inner: {reach: 3.3}, Outer: {middle: Vec{X: 7.6, Y: 7}, reach: 41.5}}

// Placed is where at is drawn in v, a view to scale: parts of how far it reaches,
// each from -1 to 1.
func (v View) Placed(at Vec) [2]float64 {
	f := frames[v]
	return [2]float64{(at.X/AU - f.middle.X) / f.reach, (at.Y/AU - f.middle.Y) / f.reach}
}

// Reach is how far v, a view to scale, reaches from its middle, in kilometres.
func (v View) Reach() float64 { return frames[v].reach * AU }

// spans are each view's planets from the first to the last with the one looked at
// when the view has not the one chosen before.
var spans = [Views]struct{ first, last, own Body }{
	Inner: {Mercury, Mars, Earth}, Outer: {Jupiter, Pluto, Neptune}, Orrery: {Mercury, Pluto, Earth}, Pair: {Pluto, Pluto, Pluto},
}

// Belt is where the asteroid belt starts and ends in v, a view to scale.
func (v View) Belt() [2]float64 { return [2]float64{BeltFrom / v.Reach(), BeltTo / v.Reach()} }

// Bodies are those v draws.
func (v View) Bodies() []Body {
	var out []Body
	for b := spans[v].first; b <= spans[v].last; b++ {
		out = append(out, b)
	}
	return out
}

// Looking is the one looked at in v once b was: b if v draws it, else v's own.
func (v View) Looking(b Body) Body {
	if b < spans[v].first || b > spans[v].last {
		return spans[v].own
	}
	return b
}

// The orrery's rings, in parts of the outermost's width: the belt has a slot of
// its own between Mars's and Jupiter's.
const (
	innermost = 0.17
	beltHalf  = 0.027
	slots     = int(Bodies) // steps from the first to the last
	beltSlot  = int(Mars) + 1
)

func ring(slot int) float64 { return innermost + (1-innermost)*float64(slot)/float64(slots) }

// Ring is how far out b goes round in the orrery.
func Ring(b Body) float64 {
	if b > Mars {
		return ring(int(b) + 1)
	}
	return ring(int(b))
}

// BeltRing is where the belt starts and ends there.
func BeltRing() [2]float64 { return [2]float64{ring(beltSlot) - beltHalf, ring(beltSlot) + beltHalf} }

// Turned is where at is drawn on a ring in the orrery: at its true angle.
func Turned(at Vec, out float64) [2]float64 {
	far := Vec{X: at.X, Y: at.Y}.long()
	return [2]float64{at.X / far * out, at.Y / far * out}
}
