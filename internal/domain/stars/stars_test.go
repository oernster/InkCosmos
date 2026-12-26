package stars

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"testing"

	"inkcosmos/internal/domain/passage"
)

// FR-131: the classes follow one another by the heat of their surface and hold
// every main-sequence star between them.
func TestTheClasses(t *testing.T) {
	t.Parallel()
	share := 0.0
	for i, c := range AllClasses() {
		f := c.Figures()
		share += f.Share
		if i == 0 {
			continue
		}
		hotter := AllClasses()[i-1].Figures()
		for what, pair := range map[string][2]Range{
			"surface": {f.Surface, hotter.Surface}, "mass": {f.Mass, hotter.Mass}, "width": {f.Width, hotter.Width}, "light": {f.Light, hotter.Light},
		} {
			if pair[0].Most != pair[1].Least {
				t.Errorf("the %s of %v ends at %v; the next starts at %v", what, c, pair[0].Most, pair[1].Least)
			}
		}
	}
	const about = 1
	if len(AllClasses()) != int(Classes) || O.String() != "O" || M.String() != "M" || math.Abs(share-100) > about {
		t.Errorf("%d classes hold %v of a hundred", len(AllClasses()), share)
	}
	if m := (Range{2, 4}).Middle(); m != 3 {
		t.Errorf("the middle is %v", m)
	}
	if m := (Range{2, 0}).Middle(); m != 2 {
		t.Errorf("the middle of what has no end is %v", m)
	}
}

// FR-130: a star stands on the chart by the type it is listed under, however an
// older list writes it.
func TestTheClassOfASurface(t *testing.T) {
	t.Parallel()
	for kelvin, want := range map[float64]Class{250000: O, 33000: O, 32999: B, 5772: G, 3900: K, 3899: M, 1900: M} {
		if got := ClassOf(kelvin); got != want {
			t.Errorf("%v K is %v", kelvin, got)
		}
	}
}

func TestWhereAStarStands(t *testing.T) {
	t.Parallel()
	for of, want := range map[string]struct {
		at    float64
		class Class
	}{
		"G2V": {4.2, G}, "K2III": {5.2, K}, "O9.5Ib": {0.95, O}, "dM5  e": {6.5, M}, "sdB1": {1.1, B}, "gK0": {5, K},
		"m": {6.5, M}, "F": {3.5, F}, "D": {}, "": {}, "WN5": {},
	} {
		d, ok := Star{Type: of, Light: 1}.dot()
		if of == "D" || of == "" || of == "WN5" {
			if ok {
				t.Errorf("%q stands at %v", of, d.At)
			}
			continue
		}
		if !ok || math.Abs(d.At-want.at) > 1e-9 || d.Class != want.class || d.Dwarf || d.Light != 1 {
			t.Errorf("%q stands at %+v", of, d)
		}
	}
}

// FR-134: a white dwarf stands by the heat its type tells; one too hot or too
// cool for every class or as bright as the Sun, does not.
func TestWhereAWhiteDwarfStands(t *testing.T) {
	t.Parallel()
	const faint = 0.001
	d, ok := Star{Type: "DA5", Light: faint}.dot() // 10,080 K
	if !ok || d.Class != B || d.At < 1.9 || d.At >= 2 || !d.Dwarf || !d.In(WhiteDwarfs) || d.In(Subgiants) {
		t.Errorf("it stands at %+v", d)
	}
	if d, ok := (Star{Type: "DA1.4", Light: faint}).dot(); !ok || d.Class != O {
		t.Errorf("a hot one stands at %+v", d)
	}
	for _, of := range []string{"DA0", "DA.1", "DA30", "DC"} {
		if d, ok := (Star{Type: of, Light: faint}).dot(); ok {
			t.Errorf("%s stands at %+v", of, d)
		}
	}
	if d, ok := (Star{Type: "DA5", Light: brightestDwarf}).dot(); ok || d.Dwarf {
		t.Error("a white dwarf is as bright as the Sun")
	}
}

// FR-133: a kind is lit up by the types that are its own.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	for of, want := range map[string][]Family{
		"G8IV": {Subgiants}, "K2III": {RedGiants}, "M1III": {RedGiants}, "B3III": {BlueGiants}, "O8II": {BlueGiants}, "G5III": nil,
		"M2Iab": {RedSupergiants}, "F8Ib": {YellowSupergiants}, "A2Ia": nil, "B8Ia": {BlueSupergiants}, "B2Vne": {BeStars},
		"B2IVe": {Subgiants, BeStars}, "B8V He": nil, "B9V Fe": nil, "A0Ve": nil, "G2V": nil, "WN5": nil,
	} {
		var got []Family
		for f := range Families {
			if (Star{Type: of, Light: 1}).in(f) {
				got = append(got, f)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s is of %v, not %v", of, got, want)
		}
	}
	for f := range Families {
		words, err := json.Marshal(f)
		var back Family
		if err != nil || json.Unmarshal(words, &back) != nil || back != f {
			t.Errorf("%s is read back as %v", words, back)
		}
	}
	if err := new(Family).UnmarshalText([]byte("Green giants")); !errors.Is(err, ErrFamily) {
		t.Errorf("green giants: %v", err)
	}
}

func TestTheCatalogue(t *testing.T) {
	t.Parallel()
	c := New([]Star{{Name: "a", Type: "K0III", Away: 9}, {Name: "b", Type: "?", Away: 1}, {Name: "c", Type: "M0III", Away: 5}})
	if len(c.All) != 3 || len(c.Dots) != 2 {
		t.Errorf("%d stars of %d stand on the chart", len(c.Dots), len(c.All))
	}
	giants := c.Of(RedGiants)
	if len(giants) != 2 || giants[0].Name != "a" || Nearest(giants).Name != "c" {
		t.Errorf("the giants are %v", giants)
	}
	if Nearest(nil) != (Star{}) {
		t.Error("the nearest of none is one")
	}
}

func TestTheGuide(t *testing.T) {
	t.Parallel()
	said := func(name string) passage.Passage { return passage.Passage{Article: name} }
	g := Guide{
		Main:   []Kind{{Key: "g", Name: "G", Passage: said("G")}},
		Groups: []Group{{"Giants", []Kind{{Key: "red", Name: "Red"}}}, {"Ends", []Kind{{Key: "white", Name: "White"}, {Key: BlackHole, Name: "Hole", Passage: said("Hole")}}}},
		Hole:   []Part{{"Jets", said("Jet")}},
		Story:  []Stage{{Key: "cloud", Name: "Cloud", Passage: said("Cloud")}},
	}
	if g.Group("Ends") != 1 || g.Group("None") != -1 {
		t.Error("a group is not where it is")
	}
	if group, place, ok := g.Find(BlackHole); group != 1 || place != 1 || !ok {
		t.Errorf("the black hole is %d of %d", place, group)
	}
	if _, _, ok := g.Find("g"); ok {
		t.Error("a class is in a group")
	}
	all := g.Passages()
	if len(all) != 6 || all["G"].Article != "G" || all["Hole"].Article != "Hole" || all["Black hole: Jets"].Article != "Jet" || all["Stage: Cloud"].Article != "Cloud" {
		t.Errorf("it says %v", all)
	}
}
