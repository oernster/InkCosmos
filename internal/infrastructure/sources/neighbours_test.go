package sources

import (
	"errors"
	"math"
	"testing"

	"inkcosmos/internal/domain/stars"
)

// readStars reads a made-up catalogue with nothing beside it.
func readStars(file []byte) ([]stars.Star, error) { return ReadStars(file, Neighbours{}) }

// beside are lines the tests of what is beside the catalogue read.
var beside = []string{
	"1,11,Ash,,1,1,G2V,1,1,1,1,0,0,0,0,0,9,,,",
	"2,12,,Gl 9B,2,1,M5V,1,9,0.01,1,0,0,0,0,0,9,,,",
	"3,13,,,1,3,F0V,2,8,1,1,1,0,0,0,0,0,,,",
	"4,14,EZ Aqr,,1,4,M5V,3,12,0.001,0,0,3,0,0,0,0,,,",
}

// FR-106 and FR-107: the stars are given the names readers know, the neighbours
// the catalogue lacks and none of the lines that are wrong.
func TestWhatIsBesideTheCatalogue(t *testing.T) {
	t.Parallel()
	n, err := ReadNeighbours([]byte(`{"From": "a list", "Familiar": {"Ash": "Old Ash"}, "Together": {"EZ Aquarii": "Ash"},
		"Added": [{"Name": "Cold", "Type": "T6", "Right": "06 00 00", "Up": "-30 00 00", "Away": 10},
			{"Name": "Ash C", "Type": "M", "With": "Ash", "Seen": 5.5, "Absolute": 9.85}],
		"LeftOut": [{"Hipparcos": "13", "Why": "far away"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	all, err := ReadStars(listed(t, beside...), n)
	if err != nil {
		t.Fatal(err)
	}
	of, last := map[string]stars.Star{}, all[len(all)-1]
	for _, s := range all {
		of[s.Name] = s
	}
	if _, there := of["HIP 13"]; there || len(all) != 5 {
		t.Errorf("%d stars are read", len(all))
	}
	if of["Ash"].Familiar != "Old Ash" || of["Ash"].Main != "" || of["Ash B"].Main != "Ash" || of["EZ Aquarii"].Main != "Ash" {
		t.Errorf("the names are %+v", all)
	}
	if last.Name != "Cold" || last.Lit() || last.Known || math.Abs(last.At.Long()-10) > 1e-6 {
		t.Errorf("the one of unlisted light is %+v", last)
	}
	if want := turned([3]float64{0, 10 * math.Cos(math.Pi/6), -5}); math.Abs(last.At[0]-want[0])+math.Abs(last.At[1]-want[1])+math.Abs(last.At[2]-want[2]) > 1e-9 {
		t.Errorf("it is at %v, not %v", last.At, want)
	}
	if c := of["Ash C"]; c.Main != "Ash" || c.At != of["Ash"].At || !c.Known || math.Abs(c.Light-0.01) > 1e-9 || c.Seen != 5.5 {
		t.Errorf("the companion is %+v", c)
	}
}

func TestAListBesideThatIsWrong(t *testing.T) {
	t.Parallel()
	for name, raw := range map[string]string{
		"no list": "", "a part there is not": `{"Names": 1}`,
		"no such star": `{"Familiar": {"Birch": "x"}}`, "no such main star": `{"Added": [{"Name": "x", "With": "Birch"}]}`,
		"listed already": `{"Added": [{"Name": "Ash", "With": "Ash"}]}`,
		"no place":       `{"Added": [{"Name": "x"}]}`, "half a place": `{"Added": [{"Name": "x", "Right": "1 2 3", "Up": "+1 2"}]}`,
		"no figure": `{"Added": [{"Name": "x", "Right": "1 b 3", "Up": "+1 2 3"}]}`,
	} {
		n, err := ReadNeighbours([]byte(raw))
		if err == nil {
			_, err = ReadStars(listed(t, beside...), n)
		}
		if !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
