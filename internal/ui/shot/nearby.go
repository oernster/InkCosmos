package shot

import (
	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/paint"
)

// nearby draws the nearby stars: the nearest today, those a tap on Alpha
// Centauri is on, those within 80 light years and the nearest long from now.
func nearby(d *application.Desk, p *paint.Painter) (out []Shot) {
	const (
		furthest = 2  // the place of 80 light years
		later    = 10 // steps of the arrows
		double   = "Rigil Kentaurus"
		barnard  = "Barnard's Star"
		sought   = "gliese 5"
	)
	add := func(name string, drawn paint.Drawn) { out = append(out, Shot{name, drawn.Frame}) }
	page := func(name string) { add(name, p.Nearby(d.Nearby(), d.Credit(), "")) }
	d.Show(application.Nearby)
	page("nearby")
	d.Keep()
	near := p.Geometry().Nearby
	for _, s := range d.Nearby().Stars {
		if s.Name == double {
			add("nearby-which", p.Listed(d.Which(d.Touched(s.Across, s.Down, near.Near())), 0))
		}
	}
	add("find-star", p.Find(d.Find(sought), 0))
	d.Reach(furthest)
	page("nearby-80")
	d.Reach(0)
	if i, ok := d.Stars.Named(barnard); ok {
		d.Look(i)
	}
	d.Move(later)
	page("nearby-later")
	d.Move(-later)
	return out
}
