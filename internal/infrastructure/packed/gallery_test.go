package packed

import (
	"bytes"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"remarkablepro-common/infrastructure/freepicture"

	"inkcosmos/internal/domain/gallery"
	"inkcosmos/testkit"
)

// FR-110, FR-112, FR-115, FR-123 and FR-124: everything built in has its words, a
// maker and a free licence with both its pictures; no picture is there without its
// photograph.
func TestThePhotographsBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	const centres = 4
	for _, of := range []struct {
		Album
		*gallery.Atlas
		least int
	}{{Nebulae, d.Nebulae, 100}, {Galaxies, d.Galaxies, 150}, {Centres, d.Centres, centres}} {
		t.Run(of.File, func(t *testing.T) { builtIn(t, of.Album, of.All, of.least) })
	}
	names := func(kind string) map[string]bool {
		out := map[string]bool{}
		for _, p := range d.Galaxies.All {
			if p.Kind == kind || kind == "" {
				out[p.Name] = true
			}
		}
		return out
	}
	if ring := names("Ring galaxy"); !ring["Hoag's Object"] || !ring["Cartwheel Galaxy"] {
		t.Errorf("the ring galaxies are %v", ring)
	}
	for _, roman := range []string{"Middle of the Milky Way", "Large Magellanic Cloud", "Fornax A", "Abell 3128"} {
		if !names("")[roman] {
			t.Errorf("%s is not in the gallery", roman)
		}
	}
}

func builtIn(t *testing.T, a Album, all []gallery.Photograph, least int) {
	t.Helper()
	if len(all) < least {
		t.Errorf("only %d", len(all))
	}
	kinds, keys := map[string]int{}, map[string]bool{}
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
			raw, err := files.ReadFile(path.Join(folder, keptAt(n.Key)+ends))
			if err != nil {
				t.Errorf("%s: %v", n.Name, err)
				continue
			}
			if _, err := jpeg.DecodeConfig(bytes.NewReader(raw)); err != nil {
				t.Errorf("%s%s: %v", n.Name, ends, err)
			}
		}
	}
	if len(kinds) != len(a.Sorts) {
		t.Errorf("only %d kinds", len(kinds))
	}
	held, err := files.ReadDir(path.Join(folder, a.folder))
	if err != nil || len(held) != 2*len(all) {
		t.Errorf("%d pictures for %d photographs: %v", len(held), len(all), err)
	}
}

func TestAPictureIsRead(t *testing.T) {
	t.Parallel()
	key := loaded(t).Galaxies.All[0].Key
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

// What is written is read back; the pictures of a photograph that has gone go too.
func TestWritingAnAlbum(t *testing.T) {
	t.Parallel()
	for _, a := range []struct {
		Album
		of []gallery.Photograph
	}{{Nebulae, testkit.Clouds()}, {Galaxies, testkit.Spirals()}} {
		t.Run(a.File, func(t *testing.T) { written(t, a.Album, a.of) })
	}
}

func written(t *testing.T, a Album, of []gallery.Photograph) {
	t.Helper()
	to := t.TempDir()
	var all []Pictured
	for _, n := range of {
		n.Key = a.Key("picture-" + strconv.Itoa(len(all)))
		all = append(all, Pictured{n, []byte("whole"), []byte("small")})
	}
	for _, some := range [][]Pictured{all, all[1:]} {
		if err := a.Write(to, some); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(to, a.File))
	if err != nil {
		t.Fatal(err)
	}
	back, err := a.decode(raw)
	if err != nil || len(back.All) != len(all)-1 {
		t.Fatalf("read back: %v", err)
	}
	for i, p := range back.All {
		if !reflect.DeepEqual(p, all[i+1].Photograph) {
			t.Errorf("%+v is read back as %+v", all[i+1].Photograph, p)
		}
	}
	if _, err := os.Stat(filepath.Join(to, keptAt(all[0].Key)+wholeEnds)); !os.IsNotExist(err) {
		t.Errorf("the first one's picture is still there: %v", err)
	}
	for _, bad := range []string{"nonsense", "[]", `[{"Kind": "Cheese"}]`} {
		if _, err := a.decode([]byte(bad)); err == nil {
			t.Errorf("%s is taken", bad)
		}
	}
}
