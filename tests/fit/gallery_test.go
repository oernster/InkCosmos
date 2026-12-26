package fit

import (
	"fmt"
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/ui/layout"
)

// photographs holds every page of the gallery showing to its places, then every
// photograph with whatever may be said of its article.
func (r rig) photographs(at layout.Gallery, of *gallery.Atlas) {
	r.Helper()
	for kind := range r.Gallery().Kinds {
		r.Sort(kind)
		count := len(r.Gallery().Cells)
		for from := 0; from < count; from += len(at.Cells) {
			r.From(from)
			r.fits(fmt.Sprint("kind ", kind, " from ", from), r.p.Gallery(r.Gallery(), r.Credit()))
		}
	}
	r.Sort(0)
	r.Look(0)
	first, _ := r.Photograph()
	r.fits("filled", r.p.Filled(first))
	for i := range of.All {
		r.Look(i)
		n, _ := r.Photograph()
		for _, say := range longest {
			r.fits(n.Name, r.p.Photograph(n, r.Credit(), say))
		}
	}
}

// FR-110 to FR-112: every nebula.
func TestTheNebulaeFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Nebulae)
		r.photographs(r.p.Geometry().Nebulae, r.Nebulae)
	})
}

// FR-120 to FR-126: both maps, every galaxy, a quasar and the black holes with
// their photographs.
func TestTheGalaxiesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Galaxies)
		for far := range r.GalaxyMap().Reaches {
			r.Reach(far)
			for _, part := range []float64{0, 0.0001, 0.35, 0.9999} { // 0 leaves the place told of first
				r.Tap(0, part)
				for _, say := range says {
					r.fits(fmt.Sprint("strip ", far, " at ", part), r.p.GalaxyMap(r.GalaxyMap(), r.Credit(), say))
				}
			}
		}
		r.View(int(application.GalaxyPhotographs))
		r.photographs(r.p.Geometry().Galaxies.Gallery, r.Galaxies)
		for _, say := range says {
			r.View(int(application.QuasarParts))
			r.fits("quasars", r.p.Quasar(r.Quasar(), r.Credit(), say))
			r.View(int(application.GreatHoles))
			r.fits("black holes", r.p.Holes(r.Holes(), r.Credit(), say))
		}
		for _, view := range []application.GalaxiesView{application.QuasarParts, application.GreatHoles} {
			r.View(int(view))
			for _, c := range r.Gallery().Cells {
				r.Look(c.At)
				n, ok := r.Photograph()
				if !ok || n.Name != c.Name {
					r.Errorf("%s opens %s", c.Name, n.Name)
				}
				r.fits(n.Name, r.p.Photograph(n, r.Credit(), longest[0]))
				r.Leave()
			}
		}
	})
}
