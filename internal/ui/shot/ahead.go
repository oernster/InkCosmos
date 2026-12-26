package shot

import (
	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/paint"
)

// foreseen is what the picture of the hypothetical shows.
const foreseen = "protons"

// future draws the far future: the first thing to come and one that no
// measurement has confirmed.
func future(d *application.Desk, p *paint.Painter) (out []Shot) {
	page := func(name string) {
		out = append(out, Shot{name, p.Future(d.Future(), d.Credit(), "").Frame})
	}
	d.Show(application.Future)
	page("future")
	d.Keep()
	for i, e := range cosmos.Comings() {
		if e.Key == foreseen {
			d.Look(i)
			page("future-foreseen")
		}
	}
	d.Look(0)
	return out
}

// shown are the eclipses pictured, one of each kind, by the names of their
// pictures: the first is the one the list starts at.
var shown = []struct {
	name string
	on   planets.Date
}{
	{"eclipse-total", planets.Date{Year: 2027, Month: 8, Day: 2}},
	{"eclipse-annular", planets.Date{Year: 2027, Month: 2, Day: 6}},
	{"eclipse-partial", planets.Date{Year: 2029, Month: 1, Day: 14}},
	{"eclipse-moon", planets.Date{Year: 2028, Month: 12, Day: 31}},
	{"eclipse-moon-partial", planets.Date{Year: 2028, Month: 7, Day: 6}},
	{"eclipse-moon-penumbral", planets.Date{Year: 2027, Month: 8, Day: 17}},
}

// eclipses draws the list of eclipses and one of each kind.
func eclipses(d *application.Desk, p *paint.Painter) (out []Shot) {
	d.Show(application.Eclipses)
	for i, e := range shown {
		at, ok := d.Shadows.On(int(e.on.Days()))
		if !ok {
			continue
		}
		d.Look(at)
		if i == 0 {
			d.Keep()
			d.Leave()
			out = append(out, Shot{"eclipses", p.Eclipses(d.Eclipses(), d.Credit()).Frame})
			d.Look(at)
		}
		of, _ := d.EclipseShown()
		out = append(out, Shot{e.name, p.Eclipse(of, d.Credit(), "").Frame})
	}
	d.Leave()
	return out
}
