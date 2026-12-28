package shot

import (
	"remarkablepro-common/ui/atlas/shots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/paint"
)

// nearby draws the nearby stars: the nearest today, those a tap on Alpha
// Centauri is on, those within 30 light years whole and larger, those within 80
// and the nearest long from now.
func nearby(d *application.Desk, p *paint.Painter) (out []shots.Shot) {
	const (
		further  = 1  // the place of 30 light years
		furthest = 2  // that of 80
		later    = 10 // steps of the arrows
		double   = "Rigil Kentaurus"
		barnard  = "Barnard's Star"
		sought   = "gliese 5"
	)
	add := func(name string, drawn paint.Drawn) { out = append(out, shots.Shot{Name: name, Image: drawn.Frame}) }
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
	d.Reach(further)
	page("nearby-30")
	d.Zoom(true)
	page("nearby-zoomed")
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
