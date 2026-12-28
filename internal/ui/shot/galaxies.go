package shot

import (
	"remarkablepro-common/ui/atlas/shots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/paint"
)

// whirlpool is the galaxy pictured.
const whirlpool = "Whirlpool Galaxy"

// galaxies draws both strips of the sky, the gallery with one galaxy, a quasar and
// the great black holes.
func galaxies(d *application.Desk, p *paint.Painter) (out []shots.Shot) {
	add := func(name string, of paint.Drawn) { out = append(out, shots.Shot{Name: name, Image: of.Frame}) }
	d.Show(application.Galaxies)
	add("galaxies-near", p.GalaxyMap(d.GalaxyMap(), d.Credit(), ""))
	d.Keep()
	d.Reach(1)
	add("galaxies-far", p.GalaxyMap(d.GalaxyMap(), d.Credit(), ""))
	d.View(int(application.GalaxyPhotographs))
	add("galaxies", p.Gallery(d.Gallery(), d.Credit()))
	if i, ok := d.Galaxies.Named(whirlpool); ok {
		d.Look(i)
		of, _ := d.Photograph()
		add("galaxy", p.Photograph(of, d.Credit(), ""))
		d.Leave()
	}
	d.View(int(application.QuasarParts))
	add("quasar", p.Quasar(d.Quasar(), d.Credit(), ""))
	d.View(int(application.GreatHoles))
	add("black-holes", p.Holes(d.Holes(), d.Credit(), ""))
	d.View(int(application.GalaxyMap))
	return out
}
