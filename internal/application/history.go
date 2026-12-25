package application

import (
	"math"

	"inkcosmos/internal/domain/cosmos"
)

// Heading is the time a page shows, in two lines, with whether its arrows lead
// anywhere.
type Heading struct {
	Big, Small     string
	Earlier, Later bool
}

// Fact is a figure with its name; Under is a smaller line beneath it, empty for
// none.
type Fact struct{ Name, Value, Under string }

// HistoryPage is the cosmic history at a time, else at two.
type HistoryPage struct {
	Heading Heading
	// Title and Words are the event's; with two times they are left out.
	Title, Words string
	Facts        []Fact
	// Note says what the charts cannot show (FR-025).
	Note string
	// Marks are the places of the times along the charts, 0 to 1; none for a
	// time before them.
	Marks []float64
	// Both are the two times compared, the earlier first (FR-029).
	Both []Moment
}

// Moment is one of two times with its figures.
type Moment struct {
	When  string
	Facts []Fact
}

// Charts are what the history's two charts are drawn from, at places along
// their line of time from 0 to 1.
type Charts struct {
	Curve []Sample
	// Epochs lie side by side; Ticks are the times written under the line and
	// Events the named ones on it.
	Epochs []Stretch
	Ticks  []Tick
	Events []float64
	// Sizes are those written beside the chart of size, by their heights.
	Sizes []Tick
}

// Sample is the universe at a place along the charts: Height is its size on a
// logarithmic scale from the first hour's, 0, to today's, 1.
type Sample struct{ Along, Height, Radiation, Matter, Dark float64 }

// Stretch is an epoch's place.
type Stretch struct {
	Name     string
	From, To float64
}

// Tick is a time written on an axis.
type Tick struct {
	Name string
	At   float64
}

// samples are how many places the curves are worked out at.
const samples = 281

// drawCharts works the charts out once.
func (d *Desk) drawCharts() Charts {
	m := d.Model
	var c Charts
	least := math.Log(m.At(cosmos.Hour).Size)
	for i := range samples {
		along := float64(i) / (samples - 1)
		at := m.At(m.TimeAlong(along))
		c.Curve = append(c.Curve, Sample{along, 1 - math.Log(at.Size)/least, at.Radiation, at.Matter, at.Dark})
	}
	for _, e := range m.Epochs() {
		c.Epochs = append(c.Epochs, Stretch{e.Name, m.Along(e.From), m.Along(e.To)})
	}
	for _, e := range d.events {
		if m.Holds(e.Years) {
			c.Events = append(c.Events, m.Along(e.Years))
		}
	}
	for _, years := range []float64{cosmos.Hour, 1, thousand, million} {
		c.Ticks = append(c.Ticks, Tick{age(years), m.Along(years)})
	}
	c.Ticks = append(c.Ticks, Tick{"today", 1})
	const small = 1e-4 // of today's size
	c.Sizes = []Tick{{"today", 1}, {sizeOf(small), 1 - math.Log(small)/least}}
	return c
}

// Charts are the history's charts.
func (d *Desk) Charts() Charts { return d.charts }

func (d *Desk) usableHistory(h HistoryAt) HistoryAt {
	if at, _, _ := cosmos.Around(d.events, h.Time); !d.Model.Holds(h.Time) && (at < 0 || !d.events[at].Is(h.Time)) {
		return HistoryAt{Time: d.Model.Now()}
	}
	if !d.Model.Holds(h.Also) {
		h.Also = 0
	}
	return h
}

func (d *Desk) moveHistory(n int) {
	_, before, after := cosmos.Around(d.events, d.page.History.Time)
	to := after
	if n < 0 {
		to = before
	}
	if to >= 0 {
		d.page.History.Time = d.events[to].Years
	}
}

// Along goes to the time at a place along the charts: that of the nearest named
// event no further than reach from it, if there is one (FR-022).
func (d *Desk) Along(along, reach float64) {
	m, to := d.Model, 0.0
	for _, e := range d.events {
		if off := math.Abs(m.Along(e.Years) - along); m.Holds(e.Years) && off <= reach {
			reach, to = off, e.Years
		}
	}
	if to == 0 {
		to = m.TimeAlong(along)
	}
	d.page.History.Time = to
	d.went()
}

// eventShown is the event at the time shown, else the last before it: the
// epoch the time is in.
func (d *Desk) eventShown() cosmos.Event {
	at, _, _ := cosmos.Around(d.events, d.page.History.Time)
	return d.events[max(0, at)]
}

// named writes a time as the event at it has it.
func (d *Desk) named(years float64) string {
	at, _, _ := cosmos.Around(d.events, years)
	if at >= 0 && d.events[at].Is(years) {
		e := d.events[at]
		if e.Said != "" {
			return e.Said
		}
		if e.About {
			return aboutWord + age(years)
		}
	}
	return age(years)
}

// History is the cosmic history's page (FR-020 to FR-029).
func (d *Desk) History() HistoryPage {
	h := d.page.History
	_, before, after := cosmos.Around(d.events, h.Time)
	p := HistoryPage{Heading: heading(d.named(h.Time))}
	p.Heading.Earlier, p.Heading.Later = before >= 0, after >= 0
	if h.Time == d.Model.Now() {
		p.Heading.Small = age(h.Time) + " old"
	}
	for _, t := range []float64{h.Time, h.Also} {
		if d.Model.Holds(t) {
			p.Marks = append(p.Marks, d.Model.Along(t))
		}
	}
	if h.Also != 0 {
		p.Both = []Moment{d.moment(min(h.Time, h.Also)), d.moment(max(h.Time, h.Also))}
		return p
	}
	e := d.eventShown()
	p.Title, p.Words = e.Name, d.passage().Text()
	if !e.Is(h.Time) {
		p.Title = "After: " + e.Name
	}
	if !d.Model.Holds(h.Time) {
		p.Note = chartsStart
		if e.Plain != "" {
			p.Note = e.Plain + " " + p.Note
		}
		return p
	}
	p.Facts = d.moment(h.Time).Facts
	return p
}

// moment is a time with its figures (FR-026); one before the charts has none.
func (d *Desk) moment(years float64) Moment {
	m := Moment{When: d.named(years)}
	if !d.Model.Holds(years) {
		for _, name := range []string{temperatureName, redshiftName, sizeName} {
			m.Facts = append(m.Facts, Fact{Name: name, Value: notShown})
		}
		return m
	}
	at := d.Model.At(years)
	m.Facts = []Fact{
		{Name: temperatureName, Value: large(at.Temperature, few) + " K"},
		{Name: redshiftName, Value: large(at.Redshift, few)},
		{Name: sizeName, Value: sizeOf(at.Size)},
	}
	return m
}
