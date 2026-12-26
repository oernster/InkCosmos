package packed

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"inkcosmos/internal/domain/stars"
)

// FR-130 and FR-134: the stars built in, those each kind is lit up by and what
// its page names among them.
func TestTheStarsBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	const all, dwarfs = 11297, 152
	if n := len(d.Stars.All); n != all {
		t.Errorf("%d stars", n)
	}
	if n := len(d.Stars.Of(stars.WhiteDwarfs)); n != dwarfs {
		t.Errorf("%d white dwarfs", n)
	}
	for f, want := range map[stars.Family]string{
		stars.Subgiants: "Procyon", stars.RedGiants: "Arcturus", stars.BlueGiants: "Hadar", stars.RedSupergiants: "Betelgeuse",
		stars.YellowSupergiants: "Canopus", stars.BlueSupergiants: "Rigel", stars.BeStars: "Tiansi",
	} {
		if got := d.Stars.Of(f)[0].Name; got != want {
			t.Errorf("the brightest of family %d is %s, not %s", f, got, want)
		}
	}
	if near := stars.Nearest(d.Stars.Of(stars.WhiteDwarfs)); near.Name != "Sirius B" {
		t.Errorf("the nearest white dwarf is %s", near.Name)
	}
	seen := map[stars.Class]int{}
	for _, s := range d.Stars.Dots {
		seen[s.Class]++
		if s.At < 0 || s.At >= float64(stars.Classes) || s.Light <= 0 {
			t.Fatalf("a star stands at %v with %v of the light", s.At, s.Light)
		}
	}
	if len(seen) != int(stars.Classes) {
		t.Errorf("stars of %d classes", len(seen))
	}
}

// FR-133, FR-135 and FR-137: every photograph the guide names is built in and
// every stage leads to a kind there is.
func TestTheGuideBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	const kinds, parts = 34, 8
	count := 0
	keys := map[string]bool{}
	pictured := func(name, key string) {
		if key != "" && d.Nebulae.Keyed(key) < 0 {
			t.Errorf("%s: no picture %s", name, key)
		}
	}
	for _, g := range d.Guide.Groups {
		for _, k := range g.Kinds {
			count++
			keys[k.Key] = true
			pictured(k.Name, k.Picture)
		}
	}
	for _, k := range d.Guide.Main {
		keys[k.Key] = true
	}
	if count != kinds || len(keys) != kinds+int(stars.Classes) || len(d.Guide.Hole) != parts {
		t.Errorf("%d kinds under %d keys, %d parts", count, len(keys), len(d.Guide.Hole))
	}
	for _, s := range d.Guide.Story {
		pictured(s.Name, s.Picture)
		if s.See != "" && !keys[s.See] || s.See == "" && s.Picture == "" {
			t.Errorf("%s leads nowhere", s.Name)
		}
	}
	for name, p := range d.Guide.Passages() {
		if p.Text() == "" || p.Revision == 0 {
			t.Errorf("nothing is said of %s", name)
		}
	}
}

// FR-100, FR-102, FR-103 and FR-105: the neighbourhood built in.
func TestTheNeighbourhoodBuiltIn(t *testing.T) {
	t.Parallel()
	all := loaded(t).Stars
	const near, fifteen, thirty, bright, unknown = 2970, 59, 293, 777, 1443
	const lit = 0.1 // of the Sun's light
	within := func(far float64) (n int) {
		for _, i := range all.Neighbours {
			if all.All[i].Away <= far {
				n++
			}
		}
		return n
	}
	if len(all.Neighbours) != near || within(15) != fifteen || within(30) != thirty {
		t.Errorf("%d stars, %d within 30 and %d within 15", len(all.Neighbours), within(30), within(15))
	}
	if first := all.All[all.Neighbours[0]]; first.Name != "Proxima Centauri" {
		t.Errorf("the nearest is %s", first.Name)
	}
	names, shining, still := map[string]bool{}, 0, 0
	for _, i := range all.Neighbours {
		s := all.All[i]
		if names[s.Name] || s.Name == "" || s.Name == s.Also {
			t.Errorf("two stars called %q, also %q", s.Name, s.Also)
		}
		names[s.Name] = true
		if s.Light >= lit {
			shining++
		}
		if !s.Known {
			still++
		}
		if s.Main != "" {
			if _, ok := all.Named(s.Main); !ok {
				t.Errorf("%s goes round %s, which is not listed", s.Name, s.Main)
			}
		}
		if off := math.Abs(s.At.Long() - s.Away); off > s.Away/500 { // the catalogue rounds its distances
			t.Errorf("%s is %.3f light years off its distance", s.Name, off)
		}
	}
	if shining != bright || still < unknown {
		t.Errorf("%d are a tenth as bright as the Sun, %d have no known motion", shining, still)
	}
	named := func(name string) stars.Star {
		i, ok := all.Named(name)
		if !ok {
			t.Fatal("no star ", name)
		}
		return all.All[i]
	}
	main, dwarf := named("Sirius"), named("Sirius B")
	at, _, ok := main.After(20000)
	beside, _, also := dwarf.After(20000)
	if !ok || !also || (stars.Vec{at[0] - beside[0], at[1] - beside[1], at[2] - beside[2]}).Long() > 0.01 {
		t.Errorf("Sirius B is at %v and Sirius at %v", beside, at)
	}
	if s := named("Tau Ceti"); s.Also != "Gliese 71" {
		t.Errorf("Tau Ceti is also %q", s.Also)
	}
	const further = 80 // light years: the furthest the map shows
	words := loaded(t).Book.Stars
	for name := range words {
		if i, ok := all.Named(name); !ok || all.All[i].Away > further {
			t.Errorf("no near star is called %s, which has words", name)
		}
	}
	for name, familiar := range map[string]string{"Rigil Kentaurus": "Alpha Centauri A", "Toliman": "Alpha Centauri B", "Ran": "Epsilon Eridani"} {
		if s := named(name); s.Familiar != familiar {
			t.Errorf("%s is known as %q", name, s.Familiar)
		}
	}
	if found := all.Find("alpha cen"); len(found) != 2 {
		t.Errorf("alpha cen finds %v", found)
	}
	for name, sort := range map[string]stars.Sort{"Luhman 16 B": stars.Cool, "WISE 0855−0714": stars.Cool, "Teegarden's Star": stars.Sort(stars.M)} {
		if got, _ := named(name).Sort(); got != sort {
			t.Errorf("%s is of sort %s", name, got.Letter())
		}
	}
	for _, wrong := range []string{"HIP 82724", "HIP 82725", "HIP 67593"} { // Gaia finds them far away or not at all
		if _, ok := all.Named(wrong); ok {
			t.Errorf("%s is near", wrong)
		}
	}
	if found := all.Find("barn"); len(found) != 1 || all.All[found[0]].Name != "Barnard's Star" {
		t.Errorf("barn finds %v", found)
	}
}

func TestStarsAreReadAsPacked(t *testing.T) {
	t.Parallel()
	all := []stars.Star{
		{Name: "Ash", Also: "Alpha Ceti", Familiar: "Old Ash", Type: "G2V", Away: 4.25, Light: 1.5, Seen: -1.44, Motion: stars.Motion{At: stars.Vec{-4, 1.5, 0.125}, Way: stars.Vec{0.0001, -0.0002, 0}, Known: true}},
		{Name: "Birch", Main: "Ash", Type: "DA2", Away: 9, Light: 0.25, Motion: stars.Motion{At: stars.Vec{0, 9, 0}}},
		{Name: "Cedar", Type: "K2III", Away: 900, Light: 250, Seen: 6.25},
	}
	file, err := EncodeStars(all)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeStars(file)
	if err != nil || !reflect.DeepEqual(got.All, all) {
		t.Errorf("%v: %v", got, err)
	}
	empty, err := EncodeStars(nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{"nothing": nil, "no star": empty, "cut short": file[:len(file)/2]} {
		if _, err := DecodeStars(file); err == nil {
			t.Errorf("%s is read", name)
		}
	}
}

func TestAGuideThatIsNotWhole(t *testing.T) {
	t.Parallel()
	if _, err := decodeKinds([]byte("{}")); err == nil {
		t.Error("an empty guide is taken")
	}
	if _, err := decodeKinds([]byte(`{"Groups":[{"Kinds":[{"Lit":"Nonsense"}]}]}`)); !errors.Is(err, stars.ErrFamily) {
		t.Errorf("a family there is not: %v", err)
	}
}
