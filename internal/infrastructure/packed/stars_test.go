package packed

import (
	"errors"
	"reflect"
	"testing"

	"inkcosmos/internal/domain/stars"
)

// FR-130 and FR-134: the stars built in, those each kind is lit up by and what
// its page names among them.
func TestTheStarsBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	const all, dwarfs = 11272, 152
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
		if key != "" && d.Atlas.Keyed(key) < 0 {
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

func TestStarsAreReadAsPacked(t *testing.T) {
	t.Parallel()
	all := []stars.Star{{Name: "Ash", Type: "G2V", Away: 4.25, Light: 1.5}, {Name: "Birch", Type: "DA2", Away: 9, Light: 0.25}}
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
