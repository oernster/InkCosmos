package galaxies

import (
	"math"
	"testing"
)

// FR-126: a black hole of 6.5 billion Suns is 128 AU from its middle to its event
// horizon; the greatest holds Neptune's whole path and ours less than Mercury's.
func TestHowLargeTheGiantsAre(t *testing.T) {
	t.Parallel()
	const mercury = 0.307 // at its nearest to the Sun
	if got := math.Round(OfM87.Radius()); got != 128 {
		t.Errorf("that of Messier 87 is %v au", got)
	}
	if Greatest.Radius() < Neptune || Ours.Radius() > mercury {
		t.Errorf("the greatest is %v au and ours %v", Greatest.Radius(), Ours.Radius())
	}
}

// FR-120: east is on the left, the ends of a strip are its half either way and
// nothing outside it is in it.
func TestWhereADotIs(t *testing.T) {
	t.Parallel()
	const near = 1e-12
	for right, want := range map[float64]float64{From: Half, 0: 0, From + Wide - 360 - 1e-9: -Half} {
		got, in := Turned(right)
		if !in || math.Abs(got-want) > 1e-9+near {
			t.Errorf("%v is at %v (%v), not %v", right, got, in, want)
		}
	}
	for _, right := range []float64{From - 1, From + Wide - 360, 180} {
		if _, in := Turned(right); in {
			t.Errorf("%v is in the strip", right)
		}
	}
}
