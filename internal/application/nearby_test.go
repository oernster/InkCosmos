package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/testkit"
)

// star is the place of the made-up star called name among all.
func star(t *testing.T, d desk, name string) int {
	t.Helper()
	i, ok := d.Stars.Named(name)
	if !ok {
		t.Fatal("no star is called ", name)
	}
	return i
}

// onMap are the names of the stars drawn.
func onMap(p NearbyPage) string {
	var out []string
	for _, s := range p.Stars {
		out = append(out, s.Name)
	}
	return strings.Join(out, ", ")
}

// key is the key in words.
func key(p NearbyPage) string {
	var out []string
	for _, k := range p.Key {
		out = append(out, k.Sort.Letter()+" "+k.Count)
	}
	return strings.Join(out, ", ")
}

// FR-100, FR-101 and FR-104: the map opens on today and its nearest distance,
// telling of the star there that looks brightest.
func TestTheNearbyStars(t *testing.T) {
	t.Parallel()
	d := on(Nearby)
	p := d.Nearby()
	same(t, "when", p.Heading, Heading{Big: "Today", Small: "arrows move 1,000 years", Earlier: true, Later: true})
	same(t, "the stars", onMap(p), "Drift, Spark, Frost")
	same(t, "the key", key(p), "G 0, K 0, M 1, D 1, ? 1")
	same(t, "the star told of", p.Name, testkit.Frost)
	same(t, "its figures", values(p.Facts), "Distance: 9 light years; Type: DA2; Magnitude from here: −0.50; Brightness: 0.002 Sol")
	same(t, "how many", p.Listed, "3 stars are listed this near. The list is not complete: faint stars are missing.")
	same(t, "what a tap does", p.Note, "Where stars overlap, a tap lists them all.")
	if !p.Reads || p.Words == "" || d.Article() != testkit.Frost+" (made up)" {
		t.Errorf("its article is %q", d.Article())
	}
	if c := p.Chosen; c == nil || c.Across != 0 || c.Down != -0.6 || c.Size != 0 || c.Sort != stars.White {
		t.Errorf("it is drawn as %+v", c)
	}
	if p.Reach != 15 || !slices.Equal(p.Rings, []float64{5, 10, 15}) || !p.Reaches[0].On || p.Reaches[2].Name != "80 light years" {
		t.Errorf("the map goes out to %v with rings at %v", p.Reach, p.Rings)
	}
	same(t, "a brighter one's size", p.Stars[0].Size, 1)

	d.Reach(2)
	p = d.Nearby()
	same(t, "the brighter stars", onMap(p), "Coal, Ember, Sand, Drift")
	same(t, "how many of how many", p.Listed, "4 of the 8 stars listed: a tenth as bright as Sol or more. The list is not complete.")
	same(t, "a faint one", p.Note, testkit.Frost+" is too faint for this map.")
	same(t, "a bright one's size", p.Stars[0].Size, 2)
	if p.Chosen != nil {
		t.Error("a star too faint for the map is on it")
	}
}

// FR-101 and FR-105: a star found is told of on a map that has it.
func TestFindingAStar(t *testing.T) {
	t.Parallel()
	d := on(Nearby)
	found := d.Find("oth")
	if found.Title != "Find a nearby star" || len(found.Rows) != 1 || found.Rows[0].Name != testkit.Frost || found.Rows[0].Under != "9 light years, type DA2, Other Frost" {
		t.Fatalf("the search finds %+v", found)
	}
	same(t, "none", d.Find("forge").None, "No nearby star has a word starting with forge.")
	for _, c := range []struct{ name, reach, note string }{
		{testkit.Ember, "80 light years", "Where stars overlap, a tap lists them all."},
		{testkit.Frost, "15 light years", "Where stars overlap, a tap lists them all."},
		{"Sand", "30 light years", "Zoom in for every name. Where stars overlap, a tap lists them all."},
		{"Hail", "30 light years", "Hail is further away than this map goes."},
	} {
		d.Look(star(t, d, c.name))
		p := d.Nearby()
		on := slices.IndexFunc(p.Reaches, func(c Choice) bool { return c.On })
		same(t, "the star", p.Name, c.name)
		same(t, c.name+"'s map", p.Reaches[on].Name, c.reach)
		same(t, c.name+"'s note", p.Note, c.note)
	}
	d.Look(star(t, d, "Drift"))
	p := d.Nearby()
	if p.Reads || p.Words != "" || p.Facts[1].Value != NotKnown {
		t.Errorf("a star with no article and no type is told of as %+v", p)
	}
}

// FR-102: a tap on several stars finds them all, the nearest to it first.
func TestStarsTouched(t *testing.T) {
	t.Parallel()
	d := on(Nearby)
	const near = 0.06 // of the map's reach
	touched := d.Touched(-0.02, -0.6, near)
	if want := []int{star(t, d, "Spark"), star(t, d, testkit.Frost)}; !slices.Equal(touched, want) {
		t.Fatalf("a tap touches %v, not %v", touched, want)
	}
	which := d.Which(touched)
	if which.Title != "Which star?" || len(which.Rows) != 2 || which.Rows[0].Name != "Spark" {
		t.Errorf("the choice is of %+v", which.Rows)
	}
	if one := d.Touched(0, 0.9, near); one != nil {
		t.Errorf("an empty place touches %v", one)
	}
}

// FR-103: the arrows move the stars up to 20,000 years either way. One whose
// speed is not listed is left out and counted.
func TestTheStarsMove(t *testing.T) {
	t.Parallel()
	d := on(Nearby)
	d.Move(1)
	p := d.Nearby()
	same(t, "when", p.Heading.Big, "In 1,000 years")
	same(t, "the stars", onMap(p), "Spark, Frost")
	same(t, "how many", p.Listed, "2 stars are listed this near. The list is not complete: faint stars are missing. Left out, as their speed is not listed: 1.")
	if p.Chosen.Across != -0.2 {
		t.Errorf("Frost is at %v", p.Chosen.Across)
	}
	same(t, "its distance then", p.Facts[0].Value, "9.49 light years")
	same(t, "how bright it looks then", p.Facts[2].Value, "−0.39")
	d.Look(star(t, d, "Drift"))
	p = d.Nearby()
	same(t, "one not drawn", p.Note, "Drift has no speed listed, so it is not drawn.")
	same(t, "its figures", values(p.Facts), "Distance: not known; Type: not known; Magnitude from here: not known; Brightness: 0.2 Sol")
	d.Keep()
	for range 30 {
		d.Move(1)
	}
	same(t, "the last", d.Nearby().Heading, Heading{Big: "In 20,000 years", Small: "arrows move 1,000 years", Earlier: true})
	for range 50 {
		d.Move(-1)
	}
	same(t, "the first", d.Nearby().Heading.Big, "20,000 years ago")
	d.Move(20)
	d.Look(star(t, d, testkit.Ember))
	d.Keep()

	again := opened(d.kept.State)
	rows, _ := again.Bookmarks()
	if len(rows) != 2 || rows[0].Name != testkit.Ember || rows[1].Name != "Drift, in 1,000 years" {
		t.Fatalf("the bookmarks are %+v", rows)
	}
	again.Return(1)
	same(t, "the one kept", again.Nearby().Name+" "+again.Nearby().Heading.Big, "Drift In 1,000 years")
	bad := opened(State{Bookmarks: []Page{{Subject: Nearby, Nearby: NearbyAt{Far: 7, Steps: 99, Star: "Nowhere"}}}})
	bad.Return(0)
	p = bad.Nearby()
	same(t, "one that cannot be", p.Name+" "+p.Heading.Big, testkit.Frost+" In 20,000 years")
}
