package application

import (
	"math"
	"slices"

	"inkcosmos/internal/domain/cosmos"
)

// FutureAt is where the far future stands: the key of what is looked at.
type FutureAt struct{ Event string }

// FuturePage is the far future (FR-140, FR-141): Kind is that of the event
// looked at and In when it comes.
type FuturePage struct {
	Kind             string
	Bands            []Band
	Rows             []ComingRow
	Title, In, Words string
	// Doubt is said of what no measurement supports; empty for the rest.
	Doubt string
	Facts []Fact
	Note  string
	Turning
}

// Band is a part of the line of time ahead, each place on it from 0 to 1.
type Band struct {
	Title string
	Ages  []Age
	Ticks []Tick
	Marks []Flag
}

// Age is a named stretch of a band: At is its place among them all. Its name is
// empty where there is no room for it.
type Age struct {
	Stretch
	At int
}

// Flag is something ahead in its place on a band: At is its place among them all.
type Flag struct {
	At    int
	Along float64
}

// ComingRow is something ahead on the list.
type ComingRow struct {
	When, Name string
	On         bool
}

const hypothetical = "Hypothetical"

// What is said of the times ahead.
const (
	doubted = "Hypothetical: no one has seen this happen. It follows from a theory not confirmed."
	assumes = "The size and temperature assume that dark energy stays as it is."
	tooFar  = "No size or temperature is shown this far ahead."
)

// parting is where the two bands meet and lastTime where the second ends.
const (
	firstTime = 1e8
	parting   = 1e15
	lastTime  = 1e100
)

// tick is a time written under a band.
type tick struct {
	name  string
	years float64
}

// bands are the two parts of the line as they are drawn: the same on every page.
var bands = []Band{
	banded("The next 1,000 trillion years", firstTime, parting, []tick{{"1 billion", 1e9}, {"10 billion", 1e10}, {"100 billion", 1e11}, {"1 trillion", 1e12}, {"100 trillion", 1e14}}),
	banded("And after that, in years", parting, lastTime, []tick{{"10²⁰", 1e20}, {"10⁴⁰", 1e40}, {"10⁶⁰", 1e60}, {"10⁸⁰", 1e80}, {"10¹⁰⁰", lastTime}}),
}

func banded(title string, from, to float64, ticks []tick) Band {
	const narrow = 0.2 // of a band: too little for a name
	line := axis{from: from, to: to}
	b := Band{Title: title}
	for i, a := range cosmos.Ages() {
		if a.From >= to || a.To <= from {
			continue
		}
		s := Stretch{a.Name, line.along(math.Max(a.From, from)), line.along(math.Min(a.To, to))}
		if s.To-s.From < narrow {
			s.Name = ""
		}
		b.Ages = append(b.Ages, Age{s, i})
	}
	for _, t := range ticks {
		b.Ticks = append(b.Ticks, Tick{t.name, line.along(t.years)})
	}
	for i, e := range cosmos.Comings() {
		if e.Years > from && e.Years <= to {
			b.Marks = append(b.Marks, Flag{i, line.along(e.Years)})
		}
	}
	return b
}

func (d *Desk) usableFuture(f FutureAt) FutureAt {
	return FutureAt{d.ahead[d.aheadAt(f)].Key}
}

// aheadAt is the place of what is looked at; the first where it is not there.
func (d *Desk) aheadAt(f FutureAt) int {
	return max(0, slices.IndexFunc(d.ahead, func(e cosmos.Coming) bool { return e.Key == f.Event }))
}

func (d *Desk) coming(f FutureAt) cosmos.Coming { return d.ahead[d.aheadAt(f)] }

func (d *Desk) moveFuture(n int) {
	if to := d.aheadAt(d.page.Future) + n; to >= 0 && to < len(d.ahead) {
		d.page.Future.Event = d.ahead[to].Key
	}
}

// Future is the far future's page.
func (d *Desk) Future() FuturePage {
	at := d.aheadAt(d.page.Future)
	e := d.ahead[at]
	p := FuturePage{Kind: Future.Kind(), Bands: bands, Title: e.Name, In: "in " + e.When + " years", Words: d.passage().Text(), Note: tooFar, Turning: turning(at, len(d.ahead))}
	for i, c := range d.ahead {
		when := c.When
		if c.Listed != "" {
			when = c.Listed
		}
		p.Rows = append(p.Rows, ComingRow{when, c.Name, i == at})
	}
	if e.Least {
		p.In = "no sooner than " + e.When + " years"
	}
	if e.Hypothetical {
		p.Kind, p.Doubt = hypothetical, doubted
	}
	if e.Years <= cosmos.Ahead {
		m := d.Model.After(e.Years)
		p.Facts = []Fact{{Name: "Size", Value: figure(m.Size, few) + " × today's"}, {Name: temperatureName, Value: figure(m.Temperature, few) + " K"}}
		p.Note = assumes
	}
	return p
}
