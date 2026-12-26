package lives

import (
	"math"
	"testing"
)

func track() Track {
	return Track{Mass: 1, Kind: Middling,
		Points: []Point{{Age: 10, Mass: 1, Light: 1, Surface: 4000, Width: 1}, {Age: 20, Mass: 0.8, Light: 100, Surface: 4000, Width: 9}, {Age: 30, Mass: 0.6, Light: 1, Surface: 9000, Width: 2}},
		Stages: []Stage{{Settled, 10}, {Brightest, 20}, {Last, 30}},
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// FR-080: a star between two points of its track; none before or after it.
func TestAStarAtAnAge(t *testing.T) {
	t.Parallel()
	one := track()
	for _, c := range []struct {
		age   float64
		state State
		want  Point
	}{
		{5, Unsettled, one.Points[0]}, {10, Alive, one.Points[0]}, {20, Alive, one.Points[1]}, {30, Alive, one.Points[2]}, {31, Ended, one.Points[2]},
		{15, Alive, Point{Age: 15, Mass: 0.9, Light: 10, Surface: 4000, Width: 3}},
	} {
		p, state := one.At(c.age)
		if state != c.state || p.Age != c.want.Age || !near(p.Mass, c.want.Mass) || !near(p.Light, c.want.Light) || !near(p.Surface, c.want.Surface) || !near(p.Width, c.want.Width) {
			t.Errorf("at %v: %+v in state %d", c.age, p, state)
		}
	}
	if !one.Widest(20) || one.Widest(15) || one.Widest(40) {
		t.Error("the star is widest at 20 alone")
	}
}

// FR-083: the stage a star is in and the one before or after an age.
func TestStages(t *testing.T) {
	t.Parallel()
	one, two := track(), Track{Stages: []Stage{{Settled, 12}, {Last, 18}}}
	for _, c := range []struct {
		age  float64
		mark Mark
		at   bool
	}{{5, Settled, false}, {10, Settled, true}, {15, Settled, false}, {20, Brightest, true}, {40, Last, false}} {
		if s, at := one.Stage(c.age); s.Mark != c.mark || at != c.at {
			t.Errorf("at %v: %v, %v", c.age, s, at)
		}
	}
	for _, c := range []struct {
		age  float64
		n    int
		want float64
		ok   bool
	}{{10, 1, 12, true}, {12, 1, 18, true}, {18, 1, 20, true}, {20, -1, 18, true}, {30, 1, 0, false}, {10, -1, 0, false}} {
		if to, ok := Next([]Track{one, two}, c.age, c.n); to != c.want || ok != c.ok {
			t.Errorf("from %v by %d: %v, %v", c.age, c.n, to, ok)
		}
	}
}

// FR-080 and FR-082: the tracks stand by their masses and the Sun's alone has
// the Sun's age as a stage.
func TestTheTracks(t *testing.T) {
	t.Parallel()
	sun := Track{Mass: 1, Stages: []Stage{{Settled, 6e7}, {Spent, 9e9}}}
	all := New([]Track{{Mass: 5, Stages: []Stage{{Settled, 1}}}, sun, {Mass: 0.2}})
	for i, want := range []float64{0.2, 1, 5} {
		if all.All[i].Mass != want {
			t.Errorf("place %d has %v", i, all.All[i].Mass)
		}
	}
	if s := all.All[1].Stages; len(s) != 3 || s[1] != (Stage{Today, Sun.Age}) {
		t.Errorf("the Sun's stages are %v", s)
	}
	if len(sun.Stages) != 2 || len(all.All[2].Stages) != 1 {
		t.Error("another's stages are changed")
	}
	for mass, want := range map[float64]int{0.1: 0, 0.5: 1, 2: 1, 3: 2, 900: 2} {
		if got := all.Nearest(mass); got != want {
			t.Errorf("nearest to %v is %d", mass, got)
		}
	}
}
