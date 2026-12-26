package nebulae

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"inkcosmos/internal/domain/passage"
)

func made() *Atlas {
	return New([]Nebula{
		{Key: "kettle", Name: "Kettle Nebula", Kind: Dark, Passage: passage.Passage{Article: "XYZ 12"}},
		{Key: "cafe", Name: "Café Nebula", Kind: Planetary},
		{Name: "Lantern Nebula", Kind: Dark},
	})
}

// FR-110 and FR-113: those of a kind, by any word of either name and by name.
func TestTheAtlas(t *testing.T) {
	t.Parallel()
	a := made()
	for what, c := range map[string]struct{ got, want []int }{
		"dark ones":     {a.Of(Dark), []int{0, 2}},
		"remnants":      {a.Of(Remnant), nil},
		"all":           {a.Everything(), []int{0, 1, 2}},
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

// A nebula is kept in a file as it is, its kind by its word.
func TestKeepingANebula(t *testing.T) {
	t.Parallel()
	want := Nebula{Key: "kettle", Name: "Kettle Nebula", Kind: Remnant, In: "Orion", Passage: passage.Passage{Article: "XYZ 12", Revision: 3, Sentences: []string{"It is."}}, Maker: "Somebody", Licence: "CC0"}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Nebula
	if err := json.Unmarshal(raw, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("read back as %+v: %v", got, err)
	}
	if err := json.Unmarshal([]byte(`{"Kind": "Galaxy"}`), &got); !errors.Is(err, ErrKind) {
		t.Errorf("a galaxy is taken: %v", err)
	}
}
