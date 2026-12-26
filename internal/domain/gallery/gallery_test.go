package gallery

import (
	"errors"
	"slices"
	"testing"

	"inkcosmos/internal/domain/passage"
)

// Two of the kinds and where they stand among the buttons.
const (
	planetary, dark = "Planetary nebula", "Dark nebula"
	darkButton      = 3
)

func made(t *testing.T) *Atlas {
	t.Helper()
	a, err := New(Nebulae, []Photograph{
		{Key: "kettle", Name: "Kettle Nebula", Kind: dark, Passage: passage.Passage{Article: "XYZ 12"}},
		{Key: "cafe", Name: "Café Nebula", Kind: planetary},
		{Name: "Lantern Nebula", Kind: dark},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// FR-110, FR-113 and FR-123: those of a kind, by any word of either name and by
// name.
func TestTheAtlas(t *testing.T) {
	t.Parallel()
	a := made(t)
	for what, c := range map[string]struct{ got, want []int }{
		"dark ones":     {a.Of(darkButton), []int{0, 2}},
		"remnants":      {a.Of(len(Nebulae)), nil},
		"all":           {a.Of(0), []int{0, 1, 2}},
		"by article":    {a.Find("xy"), []int{0}},
		"by any accent": {a.Find("cafe"), []int{1}},
		"none":          {a.Find("zz"), nil},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: %v, not %v", what, c.got, c.want)
		}
	}
	if i, ok := a.Named("Lantern Nebula"); i != 2 || !ok {
		t.Errorf("the lantern is %d, %v", i, ok)
	}
	if a.Keyed("cafe") != 1 || a.Keyed("nowhere") != -1 {
		t.Error("a key is of another nebula")
	}
	if _, ok := a.Named("Nowhere"); ok {
		t.Error("a nebula that is not there is named")
	}
}

// A gallery holds its own kinds alone.
func TestAKindThatIsNotThere(t *testing.T) {
	t.Parallel()
	if _, err := New(Galaxies, []Photograph{{Name: "Kettle Nebula", Kind: dark}}); !errors.Is(err, ErrKind) {
		t.Errorf("a nebula is taken for a galaxy: %v", err)
	}
}
