package exoplanets

import (
	"slices"
	"testing"
)

func is(v float64) Measure { return Measure{Known: true, Value: v} }

// made are planets made up for these tests.
var made = []Planet{
	{Name: "Far b", Star: "Far", Year: 2016, Way: Microlensing, Width: is(5), Period: is(900)},
	{Name: "Mid c", Star: "Mid", Year: 2016, Way: Transit, Width: is(2), Period: is(8), Distance: is(100), Orbit: 0.2},
	{Name: "Mid b", Star: "Mid", Year: 2010, Way: Transit, Width: is(1.2), Period: is(3), Distance: is(100), Orbit: 0.1},
	{Name: "Mid d", Star: "Mid", Year: 2016, Way: RadialVelocity, Width: Measure{Known: true, Value: 3, Bound: AtMost}, Period: is(20), Distance: is(100)},
	{Name: "Near b", Star: "Old Name", Year: 2016, Way: RadialVelocity, Width: is(1), Distance: is(2)},
}

func names(c *Catalogue, at []int) []string {
	var out []string
	for _, i := range at {
		out = append(out, c.Planets[i].Name)
	}
	return out
}

func same(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// FR-063: a year's planets, the nearest first and one with no distance last.
func TestTheNearestComeFirst(t *testing.T) {
	t.Parallel()
	c := New(made)
	same(t, "2016", names(c, c.Found(2016, Filter{})), "Near b", "Mid c", "Mid d", "Far b")
	same(t, "2013", names(c, c.Found(2013, Filter{})))
	if c.First != 2010 || c.Last != 2016 || !c.Holds(2013) || c.Holds(2009) || c.Holds(2017) {
		t.Errorf("the years are %d to %d", c.First, c.Last)
	}
}

// FR-060, FR-062: every planet known is counted once, drawn or left out for
// want of a figure; a limit is no figure.
func TestEveryPlanetIsCounted(t *testing.T) {
	t.Parallel()
	c := New(made)
	years := c.Years(Filter{})
	if len(years) != 7 || years[0] != (Count{Transit: 1}) || years[6].Total() != 4 || years[3].Total() != 0 {
		t.Errorf("the years count %v", years)
	}
	drawn, without := c.Placed(2016, Filter{})
	same(t, "drawn", names(c, drawn), "Mid b", "Mid c", "Far b")
	if without != 2 || len(drawn)+without != len(c.Known(2016, Filter{})) {
		t.Errorf("%d without a figure", without)
	}
}

// FR-067: each choice lets through what it says and nothing whose figure is not
// known.
func TestFilters(t *testing.T) {
	t.Parallel()
	c := New(made)
	for _, k := range []struct {
		f    Filter
		want []string
	}{
		{Filter{Way: int(RadialVelocity) + 1}, []string{"Near b", "Mid d"}},
		{Filter{Width: SmallWidth}, []string{"Mid b", "Near b"}},
		{Filter{Width: MiddleWidth}, []string{"Mid c"}},
		{Filter{Width: LargeWidth}, []string{"Far b"}},
		{Filter{Distance: Near}, []string{"Near b"}},
		{Filter{Distance: Nearer}, []string{"Mid b", "Near b", "Mid c", "Mid d"}},
	} {
		same(t, "a filter", names(c, c.Known(2016, k.f)), k.want...)
	}
	f := Filter{Way: 2, Width: 1, Distance: 2}
	if f.Usable() != f || (Filter{Way: 9, Width: -1, Distance: 7}).Usable() != (Filter{}) {
		t.Error("a choice there is not is kept")
	}
}

// FR-064: a star's planets from the innermost, one with no orbit last.
func TestAStarsPlanets(t *testing.T) {
	t.Parallel()
	c := New(made)
	at, ok := c.Named("Mid c")
	if !ok {
		t.Fatal("Mid c is not found")
	}
	same(t, "its system", names(c, c.System(at)), "Mid b", "Mid c", "Mid d")
	if _, ok := c.Named("Nowhere b"); ok {
		t.Error("a planet there is not is found")
	}
}

// FR-066: by the planet's name and by a star's name that is not in it.
func TestFind(t *testing.T) {
	t.Parallel()
	c := New(made)
	same(t, "mi", names(c, c.Find("mi")), "Mid b", "Mid c", "Mid d")
	same(t, "old", names(c, c.Find("old")), "Near b")
	same(t, "xyz", names(c, c.Find("xyz")))
}
