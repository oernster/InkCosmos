package app

import (
	"fmt"
	"image"
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

func (p drawn) GalaxyMap(of application.MapPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.GalaxyMap(of, credit, says), "strip of %d, %s away: %s", len(of.Dots), of.Facts[len(of.Facts)-1].Value, says)
}

func (p drawn) Quasar(of application.QuasarPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Quasar(of, credit, says), "quasar with %d photographs: %s", len(of.Photographs), says)
}

func (p drawn) Holes(of application.HolesPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Holes(of, credit, says), "holes with %d photographs: %s", len(of.Photographs), says)
}

// FR-120 to FR-126: the map and a tap on it, the further strip, the gallery with
// one galaxy, then a quasar and a black hole with their photographs.
func TestTheGalaxies(t *testing.T) {
	t.Parallel()
	const ring, half = 5, 0.5
	r := opened(t, application.Galaxies)
	m := layout.Portrait.Galaxies.Map
	x, y := m.At(0, half)
	r.screen.Tap(image.Pt(int(x), int(y)))
	r.sees("strip of 400, 1.5 billion light years away")
	r.does(paint.Reach, 1)
	r.sees("strip of 400, 14.6 billion light years away")

	r.does(paint.View, int(application.GalaxyPhotographs))
	r.sees("Galaxies 16 of kind 0, from 0")
	r.does(paint.Sort, ring)
	r.sees("Galaxies 1 of kind 5")
	r.does(paint.Go, layout.NavFirst)
	r.sees("find")
	r.types(layout.Portrait.Lists.Keys, "whorl")
	r.does(paint.Look, 0)
	r.sees("photograph " + testkit.Whorl)
	r.does(paint.Fill, 0)
	r.sees("filled with " + testkit.Whorl)
	r.does(paint.Back, 0)
	r.sees("photograph " + testkit.Whorl)
	r.does(paint.Go, layout.NavAll)
	r.sees("Galaxies 16 of kind 0")

	for view, page := range map[application.GalaxiesView]string{application.QuasarParts: "quasar", application.GreatHoles: "holes"} {
		r.does(paint.View, int(view))
		r.sees(page + " with 2 photographs")
		r.does(paint.Look, map[string]int{"quasar": 0, "holes": 2}[page])
		r.sees("photograph " + map[string]string{"quasar": testkit.Beacon, "holes": testkit.Pit}[page])
		r.does(paint.Go, layout.NavAll)
		r.sees(fmt.Sprint(page, " with"))
	}
}
