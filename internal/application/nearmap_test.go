package application_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/testkit"
)

// closest is a made-up star called as one a map must name.
const closest = "Proxima Centauri"

// among is a desk on the nearby stars with some more of them.
func among(more ...stars.Star) desk {
	from := testkit.Sources()
	from.Stars = stars.New(append(testkit.Suns(), more...))
	d := over(from, State{}, testkit.Now)
	d.Show(Nearby)
	return d
}

// named are the names on a map, those that must be there marked.
func named(p NearbyPage) string {
	var out []string
	for _, n := range p.Names {
		name := strings.Join(n.Lines, "/")
		if n.First {
			name += "!"
		}
		out = append(out, name)
	}
	return strings.Join(out, ", ")
}

// FR-106: the star told of and Proxima Centauri come first, then the landmarks
// and the nearest. Stars that go round each other share a name where they are
// drawn together.
func TestTheNamesOnTheMap(t *testing.T) {
	t.Parallel()
	at := func(toMiddle, onward float64) stars.Motion {
		return stars.Motion{At: stars.Vec{toMiddle, onward}, Known: true}
	}
	d := among(
		stars.Star{Name: "Ran", Familiar: "Epsilon Eridani", Type: "K2V", Away: 10, Light: 0.3, Seen: 4, Motion: at(0, 10)},
		stars.Star{Name: closest, Main: "Birch", Type: "M5V", Away: 4, Light: 0.001, Seen: 11, Motion: at(4, 0)},
		stars.Star{Name: "Birch", Familiar: "Old Birch A", Type: "G2V", Away: 4.2, Light: 1.5, Seen: 0, Motion: at(4.2, 0)},
		stars.Star{Name: "Beech", Familiar: "Old Birch B", Main: "Birch", Type: "K1V", Away: 4.2, Light: 0.5, Seen: 1, Motion: at(4.2, 0)},
		stars.Star{Name: "Birch C", Main: "Birch", Type: "M6V", Away: 11, Light: 0.001, Seen: 12, Motion: at(-11, 0)},
		stars.Star{Name: "Birch D", Main: "Birch", Type: "T6", Away: 4.2, Motion: at(4.2, 0)},
	)
	d.Look(star(t, d, testkit.Frost))
	p := d.Nearby()
	same(t, "every name", named(p), "Frost!, Beech (Old Birch B)/Birch (Old Birch A)/Birch D/Proxima Centauri!, Ran (Epsilon Eridani), Spark, Birch C, Drift")
	if !p.EveryName || p.Zooms || !p.Names[0].Told || p.Names[1].Told {
		t.Errorf("the map is %+v", p)
	}
	for _, s := range p.Stars {
		if s.Name == "Birch D" && (s.Size != -1 || s.Sort != stars.Cool) {
			t.Errorf("a companion of unlisted light is drawn as %+v", s)
		}
	}

	d.Reach(1)
	p = d.Nearby()
	same(t, "names where there is room", named(p), "Frost!, Old Birch A, B/Birch D/Proxima Centauri!, Ran (Epsilon Eridani), Spark, Birch C, Drift, Sand")
	if p.EveryName || !p.Zooms || p.Zoomed || p.Larger != 1 {
		t.Errorf("the map is %+v", p)
	}
	d.Reach(2)
	same(t, "a name too faint for the map", named(d.Nearby()), "")
	d.Look(star(t, d, testkit.Ember))
	same(t, "the one name far out", named(d.Nearby()), "Ember!")

	d.Look(star(t, d, "Birch D"))
	same(t, "one of unlisted light", values(d.Nearby().Facts), "Distance: 4.2 light years; Type: T6; Magnitude from here: not known; Brightness: not known")
}

// FR-108: the larger map is about the star told of; a tap on it touches what is
// drawn there.
func TestALargerMap(t *testing.T) {
	t.Parallel()
	d := on(Nearby)
	d.Zoom(true)
	same(t, "a map that cannot be larger", d.Nearby().Zoomed, false)
	d.Reach(1)
	same(t, "what the button does", d.Nearby().Note, "Zoom in for every name. Where stars overlap, a tap lists them all.")
	d.Zoom(true)
	p := d.Nearby()
	same(t, "what a tap does", p.Note, "A tap on a star moves the map to it.")
	if !p.Zoomed || !p.EveryName || p.Larger != 4 || p.Chosen.Across != 0 || p.Chosen.Down != 0 || p.SolAcross != 0 || math.Abs(p.SolDown-1.2) > 1e-9 {
		t.Errorf("the map is %+v", p)
	}
	const near = 0.06 // of the map's radius
	if got, want := d.Touched(0, 0, near), []int{star(t, d, testkit.Frost)}; !slices.Equal(got, want) {
		t.Errorf("its middle touches %v, not %v", got, want)
	}
	d.Look(star(t, d, "Sand"))
	if p = d.Nearby(); !p.Zoomed || p.Name != "Sand" || p.Chosen.Across != 0 {
		t.Errorf("the map does not move to a star touched: %+v", p)
	}
	d.Look(star(t, d, "Hail"))
	if p = d.Nearby(); p.SolAcross != 0 || p.SolDown != 0 || p.Larger != 4 {
		t.Errorf("one further than the map goes is told about round %v, %v", p.SolAcross, p.SolDown)
	}
	d.Zoom(false)
	same(t, "the whole of it", d.Nearby().Larger, 1.0)
	d.Zoom(true)
	d.Look(star(t, d, testkit.Ember))
	same(t, "a map that has the star", d.Nearby().Zoomed, false)
}
