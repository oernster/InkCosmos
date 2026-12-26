package packed

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/testkit"
)

// loaded is what is built in.
func loaded(t *testing.T) Data {
	t.Helper()
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// NFR-ACCURATE-001: the packed positions are within 100 km of the source's.
func TestPositionsAgreeWithTheirSource(t *testing.T) {
	t.Parallel()
	const furthest = 100
	raw, err := os.ReadFile(References)
	if err != nil {
		t.Fatal(err)
	}
	var refs []Reference
	if err := json.Unmarshal(raw, &refs); err != nil {
		t.Fatal(err)
	}
	file, err := files.ReadFile(folder + "/" + PlanetsFile)
	if err != nil {
		t.Fatal(err)
	}
	series, err := decodeSeries(file)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[planets.Body]int{}
	for _, r := range refs {
		seen[r.Body]++
		if off := series[r.Body].Equatorial(r.Day).To(r.At); off > furthest {
			t.Errorf("series %d is %.0f km out on day %.1f", r.Body, off, r.Day)
		}
	}
	if len(seen) != len(series) {
		t.Errorf("references for %d planets and the Moon", len(seen))
	}
}

// FR-040 and FR-043: Mars on 25 December 2026.
func TestMarsOnADay(t *testing.T) {
	t.Parallel()
	k := loaded(t).System.Known(planets.Mars, planets.Date{Year: 2026, Month: 12, Day: 25})
	const million = 1e6
	if math.Round(k.Sun/million) != 246 || math.Round(k.Earth/million) != 145 || math.Round(k.Light/60*10) != 81 {
		t.Errorf("Mars is %.0f and %.0f km away, %.0f s by light", k.Sun, k.Earth, k.Light)
	}
}

// FR-042: the views to scale hold every orbit whole, the asteroid belt as well.
func TestOrbitsStayOnTheirMaps(t *testing.T) {
	t.Parallel()
	system := loaded(t).System
	for _, v := range []planets.View{planets.Inner, planets.Outer} {
		held := func(what string, at planets.Vec) {
			if p := v.Placed(at); math.Abs(p[0]) > 1 || math.Abs(p[1]) > 1 {
				t.Errorf("view %d: %s is drawn at %.3f", v, what, p)
			}
		}
		for _, year := range []int{planets.FirstYear, 1950, 2000, 2050, planets.LastYear} {
			for _, b := range v.Bodies() {
				for _, at := range system.Orbit(b, planets.Date{Year: year, Month: 1, Day: 1}) {
					held(b.String(), at)
				}
			}
		}
		for _, edge := range []float64{-planets.BeltTo, planets.BeltTo} {
			held("the belt", planets.Vec{X: edge, Y: 0})
			held("the belt", planets.Vec{X: 0, Y: edge})
		}
	}
}

// FR-060, FR-063, FR-065, FR-066 and FR-068 over the table built in.
func TestTheCatalogueBuiltIn(t *testing.T) {
	t.Parallel()
	c := loaded(t).Catalogue
	any := exoplanets.Filter{}
	found := c.Found(2016, any)
	if len(found) != 1503 || len(c.Known(2016, any)) != 3441 || c.Planets[found[0]].Name != "Proxima Cen b" {
		t.Errorf("2016 has %d planets of %d, from %s", len(found), len(c.Known(2016, any)), c.Planets[found[0]].Name)
	}
	if n := len(c.Found(1993, any)); n != 0 {
		t.Errorf("1993 has %d", n)
	}
	disputed := 0
	for _, p := range c.Planets {
		if p.Disputed {
			disputed++
		}
	}
	if disputed != 59 || c.Dated == "" {
		t.Errorf("%d disputed, dated %q", disputed, c.Dated)
	}
	i, ok := c.Named("TRAPPIST-1 b")
	if !ok || len(c.System(i)) != 7 {
		t.Error("TRAPPIST-1 has not its seven planets")
	}
	trap := 0
	for _, i := range c.Find("trap") {
		if c.Planets[i].Star == "TRAPPIST-1" {
			trap++
		}
	}
	if trap != 7 {
		t.Errorf("trap finds %d of TRAPPIST-1's planets", trap)
	}
}

// FR-011: everything said is there, from a recorded revision.
// packcosmos compares the sentences with their articles.
func TestTheWordsBuiltIn(t *testing.T) {
	t.Parallel()
	d := loaded(t)
	keys := []string{}
	for _, e := range cosmos.New().Events() {
		keys = append(keys, e.Key)
	}
	for b := range planets.Bodies {
		keys = append(keys, b.String())
	}
	keys = append(keys, application.PairName, sky.Sun.String(), sky.Moon.String())
	if said := len(d.Book.Events) + len(d.Book.Planets) + len(d.Book.Sky); said != len(keys) {
		t.Errorf("%d passages for %d things", said, len(keys))
	}
	for _, key := range keys {
		p, ok := d.Book.Events[key]
		if !ok {
			p, ok = d.Book.Planets[key]
		}
		if !ok {
			p = d.Book.Sky[key]
		}
		if p.Article == "" || p.Revision == 0 || len(p.Sentences) == 0 {
			t.Errorf("nothing is said of %s", key)
		}
	}
}

// What is written is read back whole; a part of it never is.
func TestPackingAndDamage(t *testing.T) {
	t.Parallel()
	raw, err := EncodeExoplanets("a day", testkit.Planets())
	if err != nil {
		t.Fatal(err)
	}
	c, err := DecodeExoplanets(raw)
	if err != nil {
		t.Fatal(err)
	}
	if want := exoplanets.New(testkit.Planets()); !reflect.DeepEqual(c.Planets, want.Planets) || c.Dated != "a day" {
		t.Errorf("read back as %+v", c.Planets)
	}
	var series curves
	for b := range series {
		series[b] = planets.Series{Days: 40000, Step: 20, Terms: 1, Curve: []int32{1, 2, int32(b), 4, 5, 6}}
		series[b].Days = 900
	}
	curves, err := EncodePlanets([planets.Bodies]planets.Series(series[:TheMoon]), series[TheMoon])
	if err != nil {
		t.Fatal(err)
	}
	if back, err := decodeSeries(curves); err != nil || !reflect.DeepEqual(back, series) {
		t.Errorf("read back as %v: %v", back, err)
	}
	for cut := range raw {
		if _, err := DecodeExoplanets(raw[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(raw))
		}
	}
	for cut := range curves {
		if _, err := DecodePlanets(curves[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(curves))
		}
	}
}

// A file in the right form that says what cannot be is refused.
func TestFilesThatMakeNoSense(t *testing.T) {
	t.Parallel()
	pack := func(magic string, fill func(w *packing.Writer)) []byte {
		var w packing.Writer
		fill(&w)
		raw, err := w.Packed(magic)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	for name, raw := range map[string][]byte{
		"no planets": pack(exoplanetsMagic, func(w *packing.Writer) { w.Text("a day"); w.Count(0) }),
		"a figure in words": pack(exoplanetsMagic, func(w *packing.Writer) {
			w.Text("a day")
			w.Count(1)
			w.Text("Ash b")
			w.Text("Ash")
			for range 2 {
				w.Count(1)
			}
			w.Text("Transit")
			for range 3 {
				w.Count(0)
			}
			w.Text("far")
			for range 4 {
				w.Count(0)
			}
		}),
	} {
		if _, err := DecodeExoplanets(raw); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	if _, err := DecodePlanets(pack(planetsMagic, func(w *packing.Writer) {
		for range 4 {
			w.Count(0)
		}
	})); err == nil {
		t.Error("a planet with no curve is taken")
	}
}

// C-8: without the table, which the repository does not hold, what is missing
// is named with the command that makes it.
func TestAMissingFileNamesItsCommand(t *testing.T) {
	t.Parallel()
	raw, err := files.ReadFile(folder + "/" + PlanetsFile)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Read(fstest.MapFS{PlanetsFile: {Data: raw}})
	if !errors.Is(err, ErrMissing) || !strings.Contains(err.Error(), ExoplanetsFile) || !strings.Contains(err.Error(), "packcosmos") {
		t.Errorf("missing: %v", err)
	}
	if _, err := Read(fstest.MapFS{PlanetsFile: {Data: []byte("nonsense")}}); err == nil || errors.Is(err, ErrMissing) {
		t.Errorf("damaged: %v", err)
	}
}
