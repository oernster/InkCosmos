package application

import (
	"math"

	"inkcosmos/internal/domain/planets"
)

// SolarPage is the Solar System on a date, else on two.
type SolarPage struct {
	Heading Heading
	// Maps are the drawing of each date, the first given first (FR-047).
	Maps []Map
	// Views are the ways of drawing it, in the order they are offered (FR-042).
	Views []Choice
	// Title and Words are the chosen planet's; with two dates they are left out.
	Title, Words string
	Facts        []Fact
	Step         planets.Step
	// Running says that the date is moving by itself (FR-051).
	Running bool
	// Years are the places of the dates along the line of years, 0 to 1; Ends
	// the first day held and the last.
	Years []float64
	Ends  [2]string
}

// Map is a view on a date as seen from above the Sun's north (FR-040), Pluto and
// Charon as seen from the side they go round anticlockwise. Places are parts of
// how far it reaches, X to the right and Y up, each from -1 to 1; so are sizes.
type Map struct {
	Date string
	View planets.View
	// Sun is its place and Belt how far from it the asteroid belt starts and
	// ends (FR-049); the view of Pluto and Charon has neither.
	Sun     [2]float64
	Belt    [2]float64
	Planets []Placed
	// Line tells the chosen planet's distances where a page has no room for
	// more.
	Line string
}

// Placed is a planet on a map or Charon beside Pluto. It goes round either
// along Orbit or on a circle about the middle, Ring from it.
type Placed struct {
	Body   planets.Body
	Name   string
	Chosen bool
	At     [2]float64
	Orbit  [][2]float64
	Ring   float64
	// Half is half its true width where the drawing keeps to that.
	Half float64
}

// The words of the views' buttons.
var viewNames = [planets.Views]string{planets.Inner: "Inner", planets.Outer: "Outer", planets.Pair: "Pluto", planets.Orrery: "Orrery"}

const (
	// PairName is the page of Pluto with its moon and the key of its words.
	PairName   = "Pluto and Charon"
	charonName = "Charon"
)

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
	if s.View < 0 || s.View >= planets.Views {
		s.View = planets.Inner
	}
	s.Planet = s.View.Looking(s.Planet)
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

// Run starts the date moving by itself or stops it (FR-051), Halt stops it
// whatever it was doing and Tick is one step of it, the last where the years
// held end.
func (d *Desk) Run() { d.running = !d.running }

func (d *Desk) Halt() { d.running = false }

func (d *Desk) Running() bool { return d.running }

func (d *Desk) Tick() {
	d.moveSolar(1)
	s := d.page.Solar
	d.running = s.Date.Moved(s.Step, 1).Held()
}

// Stride chooses how far the arrows move the date or the sky, by its place among
// those offered (FR-044, FR-164).
func (d *Desk) Stride(s int) {
	if d.page.Subject == Sky {
		d.page.Sky.Step = SkyStep(s)
		return
	}
	d.page.Solar.Step = planets.Step(s)
}

// ToYear goes to the year at a place along the line of years, on the same day
// and month.
func (d *Desk) ToYear(along float64) {
	d.page.Solar.Date = d.page.Solar.Date.In(planets.YearAlong(along))
}

// View chooses the view offered in place i (FR-042), else the page of the
// galaxies or of the sky. Charon goes round in days, so the date moves by the day there and by
// the month again elsewhere.
func (d *Desk) View(i int) {
	switch d.page.Subject {
	case Galaxies:
		d.viewGalaxies(GalaxiesView(i))
		return
	case Sky:
		d.page.Sky.Rising = i == 1
		return
	}
	s, to := &d.page.Solar, planets.AllViews[i]
	if to != s.View {
		switch planets.Pair {
		case to:
			s.Step = planets.Day
		case s.View:
			s.Step = planets.Month
		}
	}
	s.View, s.Planet = to, to.Looking(s.Planet)
}

// Choose looks at a planet (FR-043).
func (d *Desk) Choose(b planets.Body) {
	d.page.Solar.Planet = b
}

// about is what the page is about: the planet looked at, else Pluto with its
// moon.
func (s SolarAt) about() string {
	if s.View == planets.Pair {
		return PairName
	}
	return s.Planet.String()
}

// Solar is the Solar System's page.
func (d *Desk) Solar() SolarPage {
	s := d.page.Solar
	p := SolarPage{
		Heading: Heading{
			Big: shortDay(s.Date), Small: midnight,
			Earlier: s.Date.Moved(s.Step, -1).Held(), Later: s.Date.Moved(s.Step, 1).Held(),
		},
		Maps: []Map{d.mapOf(s.Date)}, Step: s.Step, Running: d.running, Years: []float64{s.Date.Along()},
		Ends: [2]string{shortDay(planets.First), shortDay(planets.Last)},
	}
	for _, v := range planets.AllViews {
		p.Views = append(p.Views, Choice{viewNames[v], v == s.View})
	}
	if s.Also.Held() {
		p.Maps = append(p.Maps, d.mapOf(s.Also))
		p.Years = append(p.Years, s.Also.Along())
		return p
	}
	p.Title, p.Words, p.Facts = s.about(), d.passage().Text(), d.solarFacts(s)
	return p
}

// solarFacts are the distances of the planet looked at, else the widths of Pluto
// and Charon (FR-043, FR-050).
func (d *Desk) solarFacts(s SolarAt) []Fact {
	if s.View == planets.Pair {
		wide := func(name string, half float64) Fact {
			return Fact{Name: name + "'s width", Value: kilometres(half + half)}
		}
		return []Fact{wide(planets.Pluto.String(), planets.PlutoHalf), wide(charonName, planets.CharonHalf)}
	}
	k := d.System.Known(s.Planet, s.Date)
	toSun := Fact{Name: "To Sol, the Sun", Value: kilometres(k.Sun)}
	if s.Planet == planets.Earth {
		return []Fact{toSun, {Name: "Sol's light takes", Value: taking(k.Light)}}
	}
	return []Fact{toSun, {Name: "To Earth", Value: kilometres(k.Earth)}, {Name: "Light takes", Value: taking(k.Light)}}
}

func (d *Desk) mapOf(date planets.Date) Map {
	s := d.page.Solar
	m := Map{Date: dayOf(date), View: s.View}
	switch s.View {
	case planets.Pair:
		m.Planets = pairOn(date)
	case planets.Orrery:
		for _, b := range s.View.Bodies() {
			ring := planets.Ring(b)
			m.Planets = append(m.Planets, Placed{Body: b, Name: b.String(), Chosen: b == s.Planet, At: planets.Turned(d.System.At(b, date), ring), Ring: ring})
		}
		m.Belt = planets.BeltRing()
	default:
		for _, b := range s.View.Bodies() {
			p := Placed{Body: b, Name: b.String(), Chosen: b == s.Planet, At: s.View.Placed(d.System.At(b, date))}
			for _, v := range d.System.Orbit(b, date) {
				p.Orbit = append(p.Orbit, s.View.Placed(v))
			}
			m.Planets = append(m.Planets, p)
		}
		m.Sun, m.Belt = s.View.Placed(planets.Vec{}), s.View.Belt()
	}
	k := d.System.Known(s.Planet, date)
	m.Line = s.Planet.String() + ": " + kilometres(k.Sun) + " to Sol"
	if s.Planet != planets.Earth {
		m.Line += ", " + kilometres(k.Earth) + " to the Earth"
	}
	return m
}

// pairOn is Pluto and Charon on a date, either side of the point they circle
// (FR-050).
func pairOn(date planets.Date) []Placed {
	const near = planets.PlutoOut / planets.CharonOut
	sin, cos := math.Sincos(planets.CharonAt(date))
	return []Placed{
		{Body: planets.Pluto, Name: planets.Pluto.String(), At: [2]float64{-near * cos, -near * sin}, Ring: near, Half: planets.PlutoHalf / planets.CharonOut},
		{Body: planets.Pluto, Name: charonName, At: [2]float64{cos, sin}, Ring: 1, Half: planets.CharonHalf / planets.CharonOut},
	}
}
