package application

import (
	"fmt"
	"math"
	"time"

	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// SkyStep is how far an arrow moves the sky.
type SkyStep int

const (
	ByHour SkyStep = iota
	ByDay
	ByMonth
	SkySteps
)

// SkyAt is where the sky stands: Minute is the moment shown, counted in universal
// time from the first held, 0 for that of the clock; Rising says that the page of
// rising and setting is showing; Body is 0 while none has been chosen, else one
// more than the one looked at.
type SkyAt struct {
	Minute int
	Rising bool
	Step   SkyStep
	Body   int
}

// SkyPage is the sky over the place at a moment (FR-164); when Rising it is what
// rises and sets there on its day (FR-165).
type SkyPage struct {
	Heading Heading
	Views   []Choice
	Rising  bool
	Place   Place
	Steps   []Choice

	Stars  []SkyStar
	Bodies []SkyBody
	Moon   SkyMoon
	// Title and Words are those of the body looked at; Note says how to read the
	// drawing.
	Title, Words string
	Facts        []Fact
	Note         string

	Rows []SkyRow
	// Night are the parts of the day the Sun is down and Hours the marks along
	// it.
	Night []sky.Span
	Hours []SkyHour
}

// SkyStar is a star on the drawing. A place on it is a part of the way from the
// middle, overhead, to the ring, the horizon: X to the right, which is west; Y up,
// which is north. Name is empty for all but the brightest.
type SkyStar struct {
	At   [2]float64
	Seen float64
	Name string
}

// SkyBody is one of the Sun, the Moon and the planets above the horizon.
type SkyBody struct {
	Body   sky.Body
	Name   string
	At     [2]float64
	Chosen bool
}

// SkyMoon is how the Moon looks: the part of it that is lit and the way to its lit
// side on the drawing, right and up.
type SkyMoon struct {
	Lit    float64
	Toward [2]float64
}

// SkyRow is when a body is up on a day. Always is said in place of when it rises
// and sets on a day it does neither.
type SkyRow struct {
	Body                      sky.Body
	Name, Rises, Sets, Always string
	Up                        []sky.Span
}

// SkyHour is a mark along a day.
type SkyHour struct {
	Along float64
	Name  string
}

const (
	overhead   = "The middle is overhead; the ring is the horizon."
	daylight   = " Sol is up, so the stars cannot be seen."
	risingNote = "Grey is night. None means not on this day."
	notToday   = "none"
	notATime   = "There is no such time of day."
	upAllDay   = "up all day"
	downAllDay = "not up all day"

	// brightest is the magnitude of the faintest star named on the drawing.
	brightest = 1.5
	// longestName is that of a place whose name fits under the time.
	longestName = 20
)

var (
	skyViews = []string{"Sky", "Rise and set"}
	skySteps = [SkySteps]string{ByHour: "Hour", ByDay: "Day", ByMonth: "Month"}
	// winds are the ways round the horizon.
	winds = []string{"North", "North-east", "East", "South-east", "South", "South-west", "West", "North-west"}
	// firstLooked is the order in which the first above the horizon is looked at.
	firstLooked = []sky.Body{sky.Sun, sky.Moon, sky.Venus, sky.Jupiter, sky.Mars, sky.Saturn, sky.Mercury, sky.Uranus, sky.Neptune}
	epoch       = time.Date(planets.FirstYear, time.January, 1, 0, 0, 0, 0, time.UTC)
)

func minuteOf(t time.Time) int { return int(t.Sub(epoch) / time.Minute) }

// minuteBy is the first whole minute from t on. A clock of long ago may run odd
// seconds beside universal time: a time entered by it is still shown as entered.
func minuteBy(t time.Time) int { return minuteOf(t.Add(time.Minute - 1)) }

// clockFace is how a time of day is written.
const clockFace = "15:04"

// daysOf is t as the positions count it.
func daysOf(t time.Time) float64 { return t.Sub(epoch).Hours() / hoursPerDay }

func dateAt(t time.Time) planets.Date {
	y, m, day := t.Date()
	return planets.Date{Year: y, Month: int(m), Day: day}
}

func (d *Desk) usableSky(s SkyAt) SkyAt {
	if !dateAt(epoch.Add(time.Duration(s.Minute) * time.Minute)).Held() {
		s.Minute = 0
	}
	if s.Step < 0 || s.Step >= SkySteps {
		s.Step = ByHour
	}
	if s.Body < 0 || s.Body > int(sky.Bodies) {
		s.Body = 0
	}
	return s
}

// skyTime is the moment shown, by the place's clock or in universal time while there
// is no place.
func (d *Desk) skyTime(s SkyAt) time.Time {
	minute := s.Minute
	if minute == 0 {
		if minute = minuteOf(d.ports.Now()); !planets.DateOf(d.ports.Now()).Held() {
			minute = minuteOf(epoch.AddDate(millennium.Year-planets.FirstYear, 0, 0))
		}
	}
	zone := d.zone
	if zone == nil {
		zone = time.UTC
	}
	return epoch.Add(time.Duration(minute) * time.Minute).In(zone)
}

// onDate is t's time of day on another date.
func onDate(t time.Time, to planets.Date) time.Time {
	return time.Date(to.Year, time.Month(to.Month), to.Day, t.Hour(), t.Minute(), 0, 0, t.Location())
}

// skyMoved is the moment n arrows on; the page of rising and setting goes by days.
func (d *Desk) skyMoved(n int) time.Time {
	s := d.page.Sky
	t := d.skyTime(s)
	switch {
	case s.Rising || s.Step == ByDay:
		return onDate(t, dateAt(t).Moved(planets.Day, n))
	case s.Step == ByMonth:
		return onDate(t, dateAt(t).Moved(planets.Month, n))
	}
	return t.Add(time.Duration(n) * time.Hour)
}

func (d *Desk) moveSky(n int) {
	if to := d.skyMoved(n); dateAt(to).Held() {
		d.page.Sky.Minute = minuteBy(to)
	}
}

// enterSky goes to a date at the time of day entered, else the one shown.
func (d *Desk) enterSky(p Pad, date planets.Date) (Pad, bool) {
	const midnight = 24
	at := d.skyTime(d.page.Sky)
	if p.Timed() && p.Fields[dateFields].Digits != "" {
		hour, minute := p.number(dateFields), p.number(dateFields+1)
		if hour >= midnight || minute >= minutesPerHour {
			return p.refused(notATime), false
		}
		at = time.Date(at.Year(), at.Month(), at.Day(), hour, minute, 0, 0, at.Location())
	}
	switch {
	case !date.Real():
		return p.refused(notADate), false
	case !date.Held():
		return p.refused(heldDates), false
	}
	d.page.Sky.Minute = minuteBy(onDate(at, date))
	return p, true
}

// LookAt looks at the Sun, the Moon or a planet on the drawing.
func (d *Desk) LookAt(b sky.Body) {
	d.page.Sky.Body, d.page.Sky.Rising = int(b)+1, false
}

func (d *Desk) dome(t time.Time) sky.Dome { return sky.Over(d.System, d.place.spot(), daysOf(t)) }

// skyLooked is the body looked at: the one chosen, else the first of those above
// the horizon and the Sun when none is.
func (d *Desk) skyLooked() sky.Body {
	if chosen := d.page.Sky.Body; chosen > 0 {
		return sky.Body(chosen - 1)
	}
	if d.zone != nil {
		dome := d.dome(d.skyTime(d.page.Sky))
		for _, b := range firstLooked {
			if dome.Body(b).Height > 0 {
				return b
			}
		}
	}
	return sky.Sun
}

// onDrawing is where on the drawing a point of the sky is: north up and so east to
// the left, as the sky is seen from below.
func onDrawing(at sky.At) [2]float64 {
	const zenith = 90
	sin, cos := math.Sincos(at.Round * math.Pi / (zenith + zenith))
	out := (zenith - at.Height) / zenith
	return [2]float64{-out * sin, out * cos}
}

// Sky is the sky's page; it needs a place.
func (d *Desk) Sky() SkyPage {
	s := d.page.Sky
	t := d.skyTime(s)
	p := SkyPage{
		Rising: s.Rising, Place: d.place, Note: overhead,
		Heading: Heading{
			Big: shortDay(dateAt(t)) + t.Format(", "+clockFace), Small: "local time",
			Earlier: dateAt(d.skyMoved(-1)).Held(), Later: dateAt(d.skyMoved(1)).Held(),
		},
	}
	if len([]rune(d.place.Name)) <= longestName && d.place.Country != "" {
		p.Heading.Small = d.place.Name + " time"
	}
	for i, name := range skyViews {
		p.Views = append(p.Views, Choice{name, s.Rising == (i == 1)})
	}
	if s.Rising {
		p.Heading.Big, p.Note = shortDay(dateAt(t)), risingNote
		d.rising(&p, t)
		return p
	}
	for i, name := range skySteps {
		p.Steps = append(p.Steps, Choice{name, s.Step == SkyStep(i)})
	}
	dome, looked := d.dome(t), d.skyLooked()
	for _, star := range d.Night {
		if at := dome.Star(star); at.Height > 0 {
			shown := SkyStar{At: onDrawing(at), Seen: star.Seen}
			if star.Seen < brightest {
				shown.Name = star.Name
			}
			p.Stars = append(p.Stars, shown)
		}
	}
	for b := range sky.Bodies {
		if at := dome.Body(b); at.Height > 0 {
			p.Bodies = append(p.Bodies, SkyBody{Body: b, Name: b.String(), At: onDrawing(at), Chosen: b == looked})
			if b == sky.Sun {
				p.Note += daylight
			}
		}
	}
	lit, side := dome.Lit()
	from, to := onDrawing(dome.Body(sky.Moon)), onDrawing(side)
	p.Moon = SkyMoon{Lit: lit, Toward: [2]float64{to[0] - from[0], to[1] - from[1]}}
	p.Title, p.Words = looked.String(), d.passage().Text()
	p.Facts = d.skyFacts(looked, dome.Body(looked), t)
	return p
}

// skyFacts are where a body is and when it rises and sets on the day shown.
func (d *Desk) skyFacts(b sky.Body, at sky.At, t time.Time) []Fact {
	height := fmt.Sprintf("%.0f°", math.Abs(math.Round(at.Height)))
	if at.Height < 0 {
		height += " below the horizon"
	}
	const turn = 360
	each := turn / len(winds)
	wind := winds[int(math.Round(at.Round/float64(each)))%len(winds)]
	facts := []Fact{{Name: "Height", Value: height}, {Name: "Direction", Value: wind}}
	row := d.skyRow(b, t)
	if row.Always != "" {
		return append(facts, Fact{Name: "This day", Value: row.Always})
	}
	return append(facts, Fact{Name: "Rises", Value: row.Rises}, Fact{Name: "Sets", Value: row.Sets})
}

// hereAt says whether an eclipsed body is above the horizon at the place when the
// eclipse is greatest (FR-182); empty while there is no place.
func (d *Desk) hereAt(b sky.Body, days float64) string {
	if d.zone == nil {
		return ""
	}
	at := sky.Over(d.System, d.place.spot(), days).Body(b)
	where := "below the horizon"
	if at.Height > 0 {
		where = fmt.Sprintf("%.0f° above the horizon", at.Height)
	}
	return fmt.Sprintf("At %s %s is %s when it is greatest. This does not say how much is covered there.", d.place.Name, called(b.String()), where)
}

// skyPassage is what is said of the body looked at.
func (d *Desk) skyPassage() passage.Passage {
	name := d.skyLooked().String()
	if p, ok := d.Book.Sky[name]; ok {
		return p
	}
	return d.Book.Planets[name]
}

func (d *Desk) skyCredit() string {
	if d.page.Sky.Rising {
		return "Positions: NASA JPL's DE440. A level horizon is assumed. Your place stays here."
	}
	return "Positions: JPL's DE440. Stars: HYG 4.4. Words: Wikipedia. Both CC BY-SA 4.0. Your place stays here."
}

// nameSky is what a bookmark of the sky shows.
func (d *Desk) nameSky(s SkyAt) string {
	t := d.skyTime(s)
	if s.Rising {
		return skyViews[1] + ", " + dayOf(dateAt(t))
	}
	name := dayOf(dateAt(t)) + t.Format(", "+clockFace)
	if d.zone == nil {
		name += universal
	}
	return name
}
