package packed

import (
	"bytes"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"testing"

	"remarkablepro-common/infrastructure/freepicture"

	"inkcosmos/internal/domain/nebulae"
	"inkcosmos/testkit"
)

// FR-110, FR-112 and FR-115: every nebula built in has its words, a maker and a
// free licence with both its pictures; no picture is there without its nebula.
func TestTheNebulaeBuiltIn(t *testing.T) {
	t.Parallel()
	const least = 100
	all := loaded(t).Atlas.All
	if len(all) < least {
		t.Errorf("only %d nebulae", len(all))
	}
	kinds, keys := map[nebulae.Kind]int{}, map[string]bool{}
	for _, n := range all {
		kinds[n.Kind]++
		if _, free := freepicture.Licence(n.Licence); !free || n.Maker == "" {
			t.Errorf("%s: by %q under %q", n.Name, n.Maker, n.Licence)
		}
		if keys[n.Key] || n.Article == "" || n.Revision == 0 || len(n.Sentences) == 0 || n.In == "" {
			t.Errorf("%s: %+v", n.Name, n)
		}
		keys[n.Key] = true
		for _, ends := range []string{wholeEnds, smallEnds} {
			raw, err := files.ReadFile(path.Join(folder, pictures, n.Key+ends))
			if err != nil {
				t.Errorf("%s: %v", n.Name, err)
				continue
			}
			if _, err := jpeg.DecodeConfig(bytes.NewReader(raw)); err != nil {
				t.Errorf("%s%s: %v", n.Name, ends, err)
			}
		}
	}
	if len(kinds) != int(nebulae.Kinds) {
		t.Errorf("only %d kinds", len(kinds))
	}
	held, err := files.ReadDir(path.Join(folder, pictures))
	if err != nil || len(held) != 2*len(all) {
		t.Errorf("%d pictures for %d nebulae: %v", len(held), len(all), err)
	}
}

func TestAPictureIsRead(t *testing.T) {
	t.Parallel()
	key := loaded(t).Atlas.All[0].Key
	whole, err := Picture(key, false)
	if err != nil {
		t.Fatal(err)
	}
	small, err := Picture(key, true)
	if err != nil || small.Bounds().Dx() >= whole.Bounds().Dx() {
		t.Errorf("the small one is %v of %v: %v", small.Bounds(), whole.Bounds(), err)
	}
	if _, err := Picture("nowhere", false); err == nil {
		t.Error("a picture that is not there is read")
	}
}

// What is written is read back; the pictures of a nebula that has gone go too.
func TestWritingNebulae(t *testing.T) {
	t.Parallel()
	to := t.TempDir()
	var all []Pictured
	for _, n := range testkit.Clouds() {
		all = append(all, Pictured{n, []byte("whole"), []byte("small")})
	}
	for _, some := range [][]Pictured{all, all[1:]} {
		if err := WriteNebulae(to, some); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(to, NebulaeFile))
	if err != nil {
		t.Fatal(err)
	}
	back, err := decodeNebulae(raw)
	if err != nil || !reflect.DeepEqual(back.All, testkit.Clouds()[1:]) {
		t.Errorf("read back: %v", err)
	}
	if _, err := os.Stat(filepath.Join(to, pictures, all[0].Key+wholeEnds)); !os.IsNotExist(err) {
		t.Errorf("the first one's picture is still there: %v", err)
	}
	for _, bad := range []string{"nonsense", "[]", `[{"Kind": "Cheese"}]`} {
		if _, err := decodeNebulae([]byte(bad)); err == nil {
			t.Errorf("%s is taken", bad)
		}
	}
}
