package shot

import (
	"remarkablepro-common/ui/atlas/shots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/ui/paint"
)

// The sky pictured is over Paris, a place of nobody's, on an evening with six
// planets up.
const (
	townLetters = "paris"
	evening     = "140120272100"
	noon        = "210620271200"
	nowhereTown = "zzzz"
	latitude    = "51.5"
	longitude   = "0.1"
)

// overhead draws the screen that asks for a place, the sky over one and what rises
// and sets there; then an eclipse as told there.
func overhead(d *application.Desk, p *paint.Painter) (out []shots.Shot) {
	add := func(name string, of paint.Drawn) { out = append(out, shots.Shot{Name: name, Image: of.Frame}) }
	place := func(name, typed string) { add(name, p.Place(d.Places(typed, len(p.Geometry().Place.Rows)), "")) }
	page := func(name string) { add(name, p.Sky(d.Sky(), d.Credit(), "")) }
	d.Show(application.Sky)
	place("place-first", "")
	place("place", townLetters)
	place("place-none", nowhereTown)
	at := typed(application.AskPosition(), latitude).In(1)
	add("position", p.Pad(typed(at, longitude).Turned(1)))
	d.Settle(townLetters, 0)
	place("place-set", "")
	ask := d.Ask(false)
	add("moment", p.Pad(typed(ask, evening)))
	d.EnterDate(typed(ask, evening))
	d.LookAt(sky.Jupiter)
	page("sky")
	d.Keep()
	d.View(1)
	page("sky-rising")
	d.View(0)
	d.EnterDate(typed(ask, noon))
	d.LookAt(sky.Sun)
	page("sky-day")
	d.Show(application.Eclipses)
	if i, ok := d.Shadows.On(int(planets.Date{Year: 2027, Month: 8, Day: 2}.Days())); ok {
		d.Look(i)
		of, _ := d.EclipseShown()
		add("eclipse-here", p.Eclipse(of, d.Credit(), ""))
		d.Leave()
	}
	d.Forget()
	return out
}
