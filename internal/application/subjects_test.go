package application_test

import (
	"math"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
)

// typed is p with each digit typed in turn.
func typed(p Pad, digits string) Pad {
	for _, r := range digits {
		p = p.Typed(string(r))
	}
	return p
}

// enter compares with a time: digits in a unit.
func enter(t *testing.T, d desk, digits string, unit int) {
	t.Helper()
	if p, ok := d.EnterTime(typed(AskTime(true), digits), unit); !ok {
		t.Fatal(p.Note)
	}
}

func values(facts []Fact) string {
	var out []string
	for _, f := range facts {
		out = append(out, f.Name+": "+f.Value)
	}
	return strings.Join(out, "; ")
}

// at is a desk on the history at a time entered.
func at(t *testing.T, digits string, unit int) desk {
	t.Helper()
	d := on(History)
	if p, ok := d.EnterTime(typed(AskTime(false), digits), unit); !ok {
		t.Fatal(p.Note)
	}
	return d
}

const (
	years = iota
	thousands
	millions
	billions
)

// FR-020, FR-021, FR-026 and FR-027: the figures and the words of a time.
func TestTheHistoryAtATime(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		digits     string
		unit       int
		big, small string
		title      string
		facts      string
	}{
		{"380", thousands, "380,000 years", "after the Big Bang", "Recombination", "Temperature: 2,932 K; Redshift: 1,075; Size beside today: 1/1,076"},
		{"200", millions, "About 200 million", "years after the Big Bang", "The first stars", "Temperature: 52.89 K; Redshift: 18.41; Size beside today: 1/19.41"},
		{"1", billions, "About 1 billion", "years after the Big Bang", "Reionization ends", ""},
		{"1", years, "1 year", "after the Big Bang", "After: The first nuclei", ""},
		{".01", years, "3.65 days", "after the Big Bang", "After: The first nuclei", ""},
		{".001", years, "8.77 hours", "after the Big Bang", "After: The first nuclei", ""},
		{"13.5", billions, "13.5 billion", "years after the Big Bang", "After: Dark energy takes over", ""},
	} {
		p := at(t, c.digits, c.unit).History()
		if p.Heading.Big != c.big || p.Heading.Small != c.small || p.Title != c.title || len(p.Marks) != 1 || p.Words == "" {
			t.Errorf("%s: %q, %q, %q", c.digits, p.Heading.Big, p.Heading.Small, p.Title)
		}
		if got := values(p.Facts); c.facts != "" && got != c.facts {
			t.Errorf("%s: %s", c.digits, got)
		}
	}
	now := on(History).History()
	same(t, "today", values(now.Facts), "Temperature: 2.725 K; Redshift: 0; Size beside today: 1")
	same(t, "today's age", now.Heading.Small, "13.79 billion years old")
}

// FR-023 to FR-025: the arrows go from one event to the next, stop at the ends
// and pass the events before the model with their words and no marker.
func TestTheHistorysArrows(t *testing.T) {
	t.Parallel()
	d := on(History)
	if h := d.History().Heading; h.Later || !h.Earlier {
		t.Error("today leads on")
	}
	d.Move(1)
	same(t, "after today", d.History().Heading.Big, "Today")
	var seen []string
	for d.History().Heading.Earlier {
		d.Move(-1)
		p := d.History()
		seen = append(seen, p.Heading.Big)
		before := len(seen) > 8
		if (len(p.Marks) == 0) != before || (len(p.Facts) == 0) != before || strings.Contains(p.Note, "The charts start 1 hour after") != before {
			t.Errorf("%s: %d marks, %d figures, %q", p.Title, len(p.Marks), len(p.Facts), p.Note)
		}
	}
	d.Move(-1)
	want := "10.29 billion|9.2 billion|About 5 billion|About 1 billion|About 200 million|About 3 million|380,000 years|50,460 years|About 3 minutes|About 1 second|10⁻¹² seconds|10⁻³² seconds"
	same(t, "the times", strings.Join(seen, "|"), want)
	if n := d.History().Note; !strings.HasPrefix(n, "That is far under a trillionth of a second.") {
		t.Errorf("the note is %q", n)
	}
	same(t, "the first event", d.History().Title, "Inflation")
}

// FR-022: a tap on the charts shows its time, that of an event within reach.
func TestATapOnTheCharts(t *testing.T) {
	t.Parallel()
	d := on(History)
	c := d.Charts()
	const reach = 14.0 / 1120
	light := c.Events[1]
	d.Along(light+reach/2, reach)
	same(t, "beside recombination", d.History().Title, "Recombination")
	d.Along(light+2*reach, reach)
	same(t, "further off", d.History().Title, "After: Recombination")
	if m := d.History().Marks[0]; math.Abs(m-light-2*reach) > 1e-9 {
		t.Errorf("the marker is at %v", m)
	}
	if len(c.Epochs) != 3 || c.Sizes[1].Name != "1/10,000" || c.Sizes[1].At <= 0 || c.Sizes[1].At >= 1 || c.Ticks[0] != (Tick{"1 hour", 0}) || c.Curve[0].Height != 0 || c.Curve[len(c.Curve)-1].Height != 1 {
		t.Errorf("the charts are %v, %v", c.Epochs, c.Ticks)
	}
}

// FR-028: a time the model has not is refused in words; the number pad takes
// one point and only so many digits.
func TestTimesRefused(t *testing.T) {
	t.Parallel()
	d := on(History)
	for _, digits := range []string{"", ".", "20", "0"} {
		p, ok := d.EnterTime(typed(AskTime(false), digits), billions)
		if ok || p.Note != "The atlas runs from 1 hour to 13.79 billion years after the Big Bang." || p.Fields[0].Digits != "" {
			t.Errorf("%q billion is taken: %q", digits, p.Note)
		}
	}
	p := typed(AskTime(false), "1.2.34567")
	same(t, "the digits", p.Fields[0].Digits, "1.23456")
	same(t, "one deleted", p.Deleted().Fields[0].Digits, "1.2345")
	same(t, "none to delete", AskTime(true).Deleted().Fields[0].Digits, "")
	d.EnterTime(typed(AskTime(false), "1"), billions)
	q, ok := d.EnterTime(typed(AskTime(true), "1"), billions)
	if ok || q.Note != "About 1 billion years is already showing." {
		t.Errorf("a time compared with itself: %q", q.Note)
	}
}

// FR-029: two times stand side by side, the earlier first, until one is asked
// for again.
func TestTwoTimes(t *testing.T) {
	t.Parallel()
	d := at(t, "1", billions)
	enter(t, d, "380", thousands)
	p := d.History()
	if !d.Comparing() || len(p.Both) != 2 || p.Both[0].When != "380,000 years" || p.Both[1].When != "About 1 billion years" || len(p.Marks) != 2 {
		t.Errorf("compared: %+v", p.Both)
	}
	d.Show(Solar)
	same(t, "another subject compares", d.Comparing(), false)
	d.Show(History)
	for range 7 {
		d.Move(-1)
	}
	p = d.History()
	same(t, "before the charts", values(p.Both[0].Facts), "Temperature: not shown; Redshift: not shown; Size beside today: not shown")
	same(t, "one marker", len(p.Marks), 1)
	d.Alone()
	same(t, "alone", d.Comparing(), false)
}

// FR-040 to FR-043: the made-up planets on a date, their figures and the views.
func TestTheSolarSystem(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	p := d.Solar()
	if p.Heading.Big != "25 Dec 2026" || len(p.Maps[0].Planets) != 4 || !p.Views[0].On || p.Views[1].On {
		t.Errorf("opens on %s with %d planets", p.Heading.Big, len(p.Maps[0].Planets))
	}
	same(t, "the Earth", values(p.Facts), "To Sol, the Sun: 150 million km; Sol's light takes: 8.3 minutes")
	same(t, "its line", p.Maps[0].Line, "Earth: 150 million km to Sol")
	d.View(outer)
	p = d.Solar()
	m := p.Maps[0]
	n := m.Planets[planets.Neptune-planets.Jupiter]
	if !n.Chosen || p.Title != "Neptune" || !p.Views[outer].On || len(m.Planets) != 5 {
		t.Errorf("the outer view looks at %s", p.Title)
	}
	if r := math.Hypot(n.At[0]-m.Sun[0], n.At[1]-m.Sun[1]) * m.View.Reach() / planets.AU; math.Abs(r-30) > 1e-3 {
		t.Errorf("Neptune is drawn %v au from the Sun", r)
	}
	if got := values(p.Facts); !strings.HasPrefix(got, "To Sol, the Sun: 4.49 billion km; To Earth: 4.") || !strings.HasSuffix(got, " hours") {
		t.Errorf("Neptune is %s", got)
	}
}

// The views' places among those offered.
const (
	outer  = 1
	pluto  = 2
	orrery = 3
)

// FR-048 and FR-050: the orrery has every planet on its ring; Pluto and Charon
// stand either side of what they circle, with the date moving by the day.
func TestTheOrreryAndPluto(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	d.Choose(planets.Mars)
	d.View(orrery)
	p := d.Solar()
	same(t, "the planet looked at", p.Title, "Mars")
	for _, on := range p.Maps[0].Planets {
		if r := math.Hypot(on.At[0], on.At[1]); math.Abs(r-planets.Ring(on.Body)) > 1e-9 || on.Ring != planets.Ring(on.Body) {
			t.Errorf("%s is %v out", on.Name, r)
		}
	}
	d.View(pluto)
	d.View(pluto)
	p = d.Solar()
	if p.Title != PairName || p.Step != planets.Day || d.Article() != PairName+" (made up)" {
		t.Errorf("%s by the %d", p.Title, p.Step)
	}
	same(t, "the widths", values(p.Facts), "Pluto's width: 2,377 km; Charon's width: 1,212 km")
	a, c := p.Maps[0].Planets[0], p.Maps[0].Planets[1]
	if off := math.Hypot(a.At[0]*planets.CharonOut+c.At[0]*planets.PlutoOut, a.At[1]*planets.CharonOut+c.At[1]*planets.PlutoOut); off > 1e-6 || c.Name != "Charon" {
		t.Errorf("Pluto is at %v, %s at %v", a.At, c.Name, c.At)
	}
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the bookmark", rows[0].Name, "Pluto and Charon, 25 December 2026")
	d.View(0)
	p = d.Solar()
	if p.Title != "Earth" || p.Step != planets.Month {
		t.Errorf("back at %s by the %d", p.Title, p.Step)
	}
}

// FR-051: the date moves by itself until it is stopped or the years held end.
func TestRunningTheDate(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	d.Run()
	d.Tick()
	if p := d.Solar(); !p.Running || !d.Running() || p.Heading.Big != "25 Jan 2027" {
		t.Errorf("%s, running %v", p.Heading.Big, p.Running)
	}
	d.Run()
	same(t, "stopped", d.Running(), false)
	d.Run()
	d.Halt()
	same(t, "halted", d.Running(), false)
	enterDate(t, d, false, "30122100")
	d.Stride(int(planets.Day))
	d.Run()
	d.Tick()
	if p := d.Solar(); p.Running || p.Heading.Big != "31 Dec 2100" {
		t.Errorf("at the end: %s, running %v", p.Heading.Big, p.Running)
	}
}

// FR-044 and FR-046: the arrows keep to the calendar and the years held; the
// line of years keeps the day.
func TestMovingThroughDates(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	enterDate(t, d, false, "31012001")
	d.Move(1)
	same(t, "a month on", d.Solar().Maps[0].Date, "28 February 2001")
	d.Stride(int(planets.Day))
	d.Move(1)
	same(t, "a day on", d.Solar().Maps[0].Date, "1 March 2001")
	d.ToYear(0)
	same(t, "the first year", d.Solar().Maps[0].Date, "1 March 1900")
	d.ToYear(1)
	enterDate(t, d, false, "31122100")
	if h := d.Solar().Heading; h.Later || !h.Earlier {
		t.Error("the last day leads on")
	}
	d.Move(1)
	same(t, "the last day", d.Solar().Maps[0].Date, "31 December 2100")
}

// FR-052: the first day held and the last are on the line of years; each pad says
// what may be entered before anything is.
func TestWhatTheAtlasHoldsIsSaid(t *testing.T) {
	t.Parallel()
	ends := on(Solar).Solar().Ends
	same(t, "the first day", ends[0], "1 Jan 1900")
	same(t, "the last day", ends[1], "31 Dec 2100")
	for s, want := range map[Subject]string{
		Solar: "The atlas runs from 1 January 1900 to 31 December 2100.", History: "The atlas runs from 1 hour to 13.79 billion years after the Big Bang.",
	} {
		same(t, "the pad", on(s).Ask(true).Held, want)
	}
}

func enterDate(t *testing.T, d desk, second bool, digits string) {
	t.Helper()
	if p, ok := d.EnterDate(typed(AskDate(second), digits)); !ok {
		t.Fatal(p.Note)
	}
}

// FR-045 to FR-047: the date pad's fields, what it refuses and two dates.
func TestTheDatePad(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	for digits, note := range map[string]string{
		"30022001": "There is no such day in the calendar.", "": "There is no such day in the calendar.", "01011899": "The atlas runs from 1 January 1900 to 31 December 2100.",
	} {
		if p, ok := d.EnterDate(typed(AskDate(false), digits)); ok || p.Note != note || p.At != 0 {
			t.Errorf("%q: %q", digits, p.Note)
		}
	}
	p := typed(AskDate(false), "20071969").Deleted()
	if !p.Dates() || AskTime(false).Dates() || p.Fields[2].Digits != "196" || p.Fields[0].Digits != "20" {
		t.Errorf("the fields are %+v", p.Fields)
	}
	p = p.In(1).Deleted().Deleted().Deleted()
	if p.At != 0 || p.Fields[0].Digits != "2" || p.Fields[1].Digits != "" {
		t.Errorf("after deleting: %+v", p)
	}
	enterDate(t, d, true, "20071969")
	s := d.Solar()
	if !d.Comparing() || len(s.Maps) != 2 || len(s.Years) != 2 || s.Maps[1].Date != "20 July 1969" || s.Words != "" {
		t.Errorf("two dates: %d maps", len(s.Maps))
	}
	d.Choose(planets.Mars)
	if l := d.Solar().Maps[0].Line; !strings.HasPrefix(l, "Mars: 224 million km to Sol, ") || !strings.HasSuffix(l, " km to the Earth") {
		t.Errorf("Mars's line is %q", l)
	}
}
