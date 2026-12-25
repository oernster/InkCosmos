package application

import (
	"inkcosmos/internal/domain/planets"
)

// SolarPage is the Solar System on a date, else on two.
type SolarPage struct {
	Heading Heading
	// Maps are the drawing of each date, the first given first (FR-047).
	Maps []Map
	// Closer and Further say whether the view can change that way (FR-042).
	Closer, Further bool
	// Title and Words are the chosen planet's; with two dates they are left out.
	Title, Words string
	Facts        []Fact
	Step         planets.Step
	// Years are the places of the dates along the line of years, 0 to 1.
	Years []float64
}

// Map is the planets on a date as seen from above the Sun's north (FR-040), in
// parts of how far out it reaches: X to the right and Y up, each from -1 to 1.
type Map struct {
	Date    string
	Planets []Placed
	// Line tells the chosen planet's distances where a page has no room for
	// more.
	Line string
}

// Placed is a planet on a map.
type Placed struct {
	Body   planets.Body
	Chosen bool
	At     [2]float64
	Orbit  [][2]float64
}

// millennium is a day the positions hold whatever the tablet's clock says.
var millennium = planets.Date{Year: 2000, Month: 1, Day: 1}

// Today is the tablet's day, else the one above when its clock is out of the
// years held.
func (d *Desk) Today() planets.Date {
	if t := planets.DateOf(d.ports.Now()); t.Held() {
		return t
	}
	return millennium
}

func (d *Desk) usableSolar(s SolarAt) SolarAt {
	if !s.Date.Held() {
		return SolarAt{Date: d.Today(), Planet: planets.Earth, Step: planets.Month}
	}
	if !s.Also.Held() {
		s.Also = planets.Date{}
	}
	if !s.Planet.Real() {
		s.Planet = planets.Earth
	}
	if s.View < 0 || s.View >= planets.Views {
		s.View = planets.ToMars
	}
	if s.Step < 0 || s.Step >= planets.Steps {
		s.Step = planets.Month
	}
	return s
}

func (d *Desk) moveSolar(n int) {
	s := &d.page.Solar
	if to := s.Date.Moved(s.Step, n); to.Held() {
		s.Date = to
	}
}

// Stride chooses how far the arrows move the date (FR-044).
func (d *Desk) Stride(s planets.Step) {
	d.page.Solar.Step = s
	d.went()
}

// ToYear goes to the year at a place along the line of years, on the same day
// and month.
func (d *Desk) ToYear(along float64) {
	d.page.Solar.Date = d.page.Solar.Date.In(planets.YearAlong(along))
	d.went()
}

// Zoom changes how far out the drawing reaches: n is -1 for nearer and 1 for
// further. Whole shows all of it.
func (d *Desk) Zoom(n int) {
	if to := d.page.Solar.View + planets.View(n); to >= 0 && to < planets.Views {
		d.page.Solar.View = to
	}
	d.went()
}

func (d *Desk) Whole() {
	d.page.Solar.View = planets.Views - 1
	d.went()
}

// Choose looks at a planet (FR-043).
func (d *Desk) Choose(b planets.Body) {
	d.page.Solar.Planet = b
	d.went()
}

// Solar is the Solar System's page.
func (d *Desk) Solar() SolarPage {
	s := d.page.Solar
	p := SolarPage{
		Heading: Heading{
			Big: shortDay(s.Date), Small: midnight,
			Earlier: s.Date.Moved(s.Step, -1).Held(), Later: s.Date.Moved(s.Step, 1).Held(),
		},
		Maps: []Map{d.mapOf(s.Date)}, Closer: s.View > 0, Further: s.View < planets.Views-1,
		Step: s.Step, Years: []float64{s.Date.Along()},
	}
	if s.Also.Held() {
		p.Maps = append(p.Maps, d.mapOf(s.Also))
		p.Years = append(p.Years, s.Also.Along())
		return p
	}
	p.Title, p.Words = s.Planet.String(), d.passage().Text()
	k := d.System.Known(s.Planet, s.Date)
	p.Facts = []Fact{{Name: "To the Sun", Value: kilometres(k.Sun)}}
	if s.Planet == planets.Earth {
		p.Facts = append(p.Facts, Fact{Name: "Sunlight takes", Value: taking(k.Light)})
	} else {
		p.Facts = append(p.Facts, Fact{Name: "To Earth", Value: kilometres(k.Earth)}, Fact{Name: "Light takes", Value: taking(k.Light)})
	}
	return p
}

func (d *Desk) mapOf(date planets.Date) Map {
	s := d.page.Solar
	reach := s.View.Reach()
	on := func(v planets.Vec) [2]float64 { return [2]float64{v.X / reach, v.Y / reach} }
	m := Map{Date: dayOf(date)}
	for b := range s.View.Furthest() + 1 {
		p := Placed{Body: b, Chosen: b == s.Planet, At: on(d.System.At(b, date))}
		for _, v := range d.System.Orbit(b, date) {
			p.Orbit = append(p.Orbit, on(v))
		}
		m.Planets = append(m.Planets, p)
	}
	k := d.System.Known(s.Planet, date)
	m.Line = s.Planet.String() + ": " + kilometres(k.Sun) + " to the Sun"
	if s.Planet != planets.Earth {
		m.Line += ", " + kilometres(k.Earth) + " to the Earth"
	}
	return m
}
