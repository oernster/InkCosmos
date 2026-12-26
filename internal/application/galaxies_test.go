package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/testkit"
)

const measured = 400 // of the made-up galaxies in each strip

func onView(v GalaxiesView) desk {
	d := on(Galaxies)
	d.View(int(v))
	return d
}

// FR-120 and FR-122: the strip with everything measured in it, how thick it is and
// how much is drawn of all there is.
func TestTheMapOfTheGalaxies(t *testing.T) {
	t.Parallel()
	d := on(Galaxies)
	p := d.GalaxyMap()
	same(t, "the page", p.Views[GalaxyMap], Choice{"Map", true})
	for view, kind := range []string{"Catalogue", "Photographs", "Modelled", "Calculated"} {
		same(t, "its kind", GalaxiesView(view).Kind(), kind)
	}
	same(t, "how many", len(p.Dots), measured)
	same(t, "the sorts", len(p.Sorts), 1)
	same(t, "the rings", p.Rings[0], MapRing{1. / 3, "1 billion"})
	same(t, "how far", p.Reaches[0], Choice{"3 billion light years", true})
	same(t, "what is drawn", p.Note, "400 drawn of 12,345 measured: a strip of the sky 1.5 degrees thick. Each distance is seen at its own time. Empty edges were not measured.")
	same(t, "the article", d.Article(), "Galaxy filament")
	d.Reach(1)
	p = d.GalaxyMap()
	same(t, "the sorts further off", len(p.Sorts), int(galaxies.Sorts))
	same(t, "the thinner strip", strings.Contains(p.Note, "0.4 degrees"), true)
	same(t, "further off", p.Facts[2].Value, "14.6 billion light years")
	d.Reach(9)
	same(t, "no such strip", d.GalaxyMap().Reaches[0].On, true)
}

// FR-121: at a redshift of 0.1 the light left 1.35 billion years ago; a tap tells
// of the place tapped and one off the map changes nothing.
func TestATapOnTheMapOfTheGalaxies(t *testing.T) {
	t.Parallel()
	d := on(Galaxies)
	want := "0.1; 1.35 billion years ago; 1.42 billion light years"
	told := func() string {
		var out []string
		for _, f := range d.GalaxyMap().Facts {
			out = append(out, f.Value)
		}
		return strings.Join(out, "; ")
	}
	same(t, "a redshift of 0.1", told(), want)
	for name, off := range map[string][2]float64{"past the edge": {0, 1.01}, "to one side": {2, 0.5}, "the Earth": {0, 0}} {
		d.Tap(off[0], off[1])
		same(t, name, told(), want)
	}
	d.Tap(0.3, 0.5)
	p := d.GalaxyMap()
	if p.Tapped.Turn != 0.3 || p.Tapped.Part != 0.5 || p.Facts[2].Value != "1.5 billion light years" {
		t.Errorf("the tap tells of %+v", p)
	}
}

// FR-123 and FR-124: the kinds of galaxy, one of them with its words, its credit
// and the way back.
func TestTheGalaxiesGallery(t *testing.T) {
	t.Parallel()
	const ring = 5
	d := onView(GalaxyPhotographs)
	p := d.Gallery()
	same(t, "all of them", len(p.Cells), len(testkit.Spirals()))
	same(t, "the button of all", p.Kinds[0], Choice{"All", true})
	same(t, "the other pages", p.Views[GalaxyPhotographs].On, true)
	same(t, "the credit", strings.Contains(d.Credit(), "its own page"), true)
	same(t, "nothing to read", d.Article(), "")
	d.Sort(ring)
	same(t, "the rings", d.Gallery().Cells[0].Name, testkit.Hoop)
	d.Look(1)
	n, ok := d.Photograph()
	if !ok || n.What != "Ring galaxy in Orion" || n.Credit != "Picture: Somebody, CC BY 4.0." || n.All != "All galaxies" || n.Whole {
		t.Errorf("the ring is %+v", n)
	}
	same(t, "its article", d.Article(), testkit.Hoop+" (made up)")
	same(t, "its credit", d.Credit(), "Picture: from Wikimedia Commons. Words: Wikipedia, CC BY-SA 4.0.")
	d.Leave()
	d.From(0)
	same(t, "found", d.Find("whorl").Rows[0].Name, testkit.Whorl)
	same(t, "what is sought", d.Find("").Title, "Find a galaxy")
}

// FR-125: the parts of a quasar are named, its photographs open and lead back.
func TestAQuasar(t *testing.T) {
	t.Parallel()
	d := onView(QuasarParts)
	p := d.Quasar()
	var names []string
	for _, f := range p.Parts {
		names = append(names, f.Name)
	}
	if !slices.Equal(names, []string{"Jet", "Clouds of gas", "Ring of dust", "Hot disc"}) || p.Parts[QuasarJet].Under != "in some quasars" {
		t.Errorf("the parts are %+v", p.Parts)
	}
	same(t, "its words", strings.Contains(p.Words, QuasarTold), true)
	same(t, "its black hole", p.Facts[1].Value, "900 million Suns")
	same(t, "its article", d.Article(), QuasarTold+" (made up)")
	same(t, "the credit", strings.Contains(d.Credit(), "Hubble"), true)
	d.Look(p.Photographs[1].At)
	n, _ := d.Photograph()
	if n.Name != "Second Beacon" || n.Place != "2 of 2" || n.All != "Quasars" || !n.Whole {
		t.Errorf("the photograph is %+v", n)
	}
	d.Leave()
	same(t, "back to the drawing", d.GalaxiesView(), QuasarParts)
}

// FR-126: 6.5 billion Suns give a radius of 128 times the Earth's distance from
// the Sun.
func TestTheGreatBlackHoles(t *testing.T) {
	t.Parallel()
	d := onView(GreatHoles)
	p := d.Holes()
	same(t, "M87*", p.Facts[1], Fact{Name: "M87*", Value: "6.5 billion Suns", Under: "radius 128 times the Earth to Sun distance"})
	same(t, "the greatest", p.Sizes[0].Part, 1.)
	if len(p.Sizes) != 3 || p.Orbit <= 0 || p.Orbit >= p.Sizes[1].Part {
		t.Errorf("the sizes are %+v beside an orbit of %v", p.Sizes, p.Orbit)
	}
	same(t, "the photographs", p.Photographs[0].Name, testkit.Pit)
	same(t, "its article", d.Article(), HolesTold+" (made up)")
	same(t, "the credit", strings.Contains(d.Credit(), "EHT"), true)
}

// FR-006: each page is kept as it stood, with nothing of the others.
func TestKeepingGalaxies(t *testing.T) {
	t.Parallel()
	d := on(Galaxies)
	d.Reach(1)
	d.Tap(0.3, 0.5)
	d.Keep()
	d.View(int(GalaxyPhotographs))
	d.Keep()
	d.Look(0)
	d.Keep()
	d.View(int(QuasarParts))
	d.Keep()
	d.Look(0)
	d.Keep()
	d.View(int(GreatHoles))
	d.Keep()
	again := opened(d.kept.State)
	rows, _ := again.Bookmarks()
	want := []string{"Black holes", testkit.Beacon, "Quasars", testkit.Whorl, "Every galaxy", "Map to 18 billion light years"}
	for i, name := range want {
		same(t, "the bookmark", rows[i].Name, name)
	}
	again.Return(1)
	n, _ := again.Photograph()
	same(t, "the quasar kept", n.Name, testkit.Beacon)
	again.Return(5)
	same(t, "the place tapped", again.GalaxyMap().Tapped.Turn, 0.3)

	odd := opened(State{Bookmarks: []Page{{Subject: Galaxies, Galaxies: GalaxiesAt{View: 9, Far: 9, Away: -1}}}})
	odd.Return(0)
	same(t, "a page that is not there", odd.GalaxiesView(), GalaxyMap)
	same(t, "a strip that is not there", odd.GalaxyMap().Facts[0].Value, "0.1")
}
