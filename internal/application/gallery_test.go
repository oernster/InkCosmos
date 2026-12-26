package application_test

import (
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/gallery"
	"inkcosmos/testkit"
)

const (
	every = 17 // of the made-up nebulae
	dark  = 3
)

// FR-110: the gallery holds every nebula, else those of one kind, with how many
// there are of each on the buttons.
func TestTheGallery(t *testing.T) {
	t.Parallel()
	d := on(Nebulae)
	p := d.Gallery()
	same(t, "the buttons", len(p.Kinds), 1+len(gallery.Nebulae))
	same(t, "the first", p.Kinds[0], Choice{"All 17", true})
	same(t, "the dark ones", p.Kinds[dark], Choice{"Dark 2", false})
	same(t, "how many", len(p.Cells), every)
	d.From(12)
	same(t, "the page", d.Gallery().From, 12)
	d.Move(1)
	same(t, "the arrows of one nebula", d.Gallery().From, 12)
	d.Sort(dark)
	p = d.Gallery()
	if len(p.Cells) != 2 || p.From != 0 || !p.Kinds[dark].On || p.Cells[1].Name != testkit.Lantern || p.Cells[1].At != 2 {
		t.Errorf("the dark ones are %+v from %d", p.Cells, p.From)
	}
	if _, ok := d.Photograph(); ok {
		t.Error("the gallery shows one nebula")
	}
	same(t, "the article", d.Article(), "")
}

// FR-111 and FR-112: a nebula with its words, credit and place; the arrows go to
// the next of the kind chosen and no further than the last.
func TestANebula(t *testing.T) {
	t.Parallel()
	d := on(Nebulae)
	d.Sort(dark)
	d.Look(0)
	n, ok := d.Photograph()
	if !ok || n.Name != testkit.Kettle || n.What != "Dark nebula in Orion" || !strings.Contains(n.Words, testkit.Kettle) {
		t.Errorf("the first is %+v", n)
	}
	same(t, "the credit", n.Credit, "Picture: Somebody, CC BY 4.0.")
	same(t, "the place", n.Place, "1 of 2")
	same(t, "the foot", d.Credit(), "Picture: from Wikimedia Commons. Words: Wikipedia, CC BY-SA 4.0.")
	same(t, "the article", d.Article(), testkit.Kettle+" (made up)")
	d.Move(-1)
	d.Move(1)
	d.Move(1)
	n, _ = d.Photograph()
	if n.Name != testkit.Lantern || n.Place != "2 of 2" || !n.Earlier || n.Later {
		t.Errorf("the last is %+v", n)
	}
	d.Leave()
	same(t, "the gallery is where the nebula was", d.Gallery().From, 1)
	d.Look(1) // no dark one
	n, _ = d.Photograph()
	same(t, "among all", n.Place, "2 of 17")
}

// FR-113: a nebula is found by its name or its article's, which is told when it
// is another.
func TestFindingANebula(t *testing.T) {
	t.Parallel()
	d := on(Nebulae)
	s := d.Find("lan")
	if len(s.Rows) != 1 || s.Rows[0].Name != testkit.Lantern || s.Rows[0].Under != "Dark nebula in Orion, "+testkit.Lantern+" (made up)" || s.None != "" {
		t.Errorf("lan finds %+v", s)
	}
	same(t, "a letter more", Entered("la", "n", false), "lan")
	same(t, "the title", s.Title, "Find a nebula")
	same(t, "nothing found", d.Find("zz").None, "No nebula has a word starting with zz.")
	d.Sources.Nebulae.All[0].Article = testkit.Kettle
	same(t, "one name alone", d.Find("kettle").Rows[0].Under, "Dark nebula in Orion")
}

// FR-006: the gallery, a kind and a nebula are kept and shown again; what is not
// there is not.
func TestKeepingNebulae(t *testing.T) {
	t.Parallel()
	d := on(Nebulae)
	d.Keep()
	d.Sort(dark)
	d.Keep()
	d.Look(2)
	d.Keep()
	again := opened(d.kept.State)
	rows, _ := again.Bookmarks()
	for i, want := range []string{testkit.Lantern, "Only Dark nebula", "Every nebula"} {
		same(t, "the bookmark", rows[i].Name, want)
	}
	again.Return(0)
	n, _ := again.Photograph()
	same(t, "the nebula kept", n.Name, testkit.Lantern)
	again.Return(1)
	same(t, "the kind", again.Gallery().Kinds[dark].On, true)

	odd := opened(State{Bookmarks: []Page{{Subject: Nebulae, Nebulae: GalleryAt{Kind: 9, From: 99, Photograph: "Nowhere"}}}})
	odd.Return(0)
	p := odd.Gallery()
	if _, ok := odd.Photograph(); ok || !p.Kinds[0].On || p.From != 0 {
		t.Errorf("a place that is not there shows %+v from %d", p.Kinds, p.From)
	}
}
