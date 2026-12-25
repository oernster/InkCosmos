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
	back := opened(d.kept.State)
	same(t, "the first event is kept", back.History().Title, "Inflation")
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
	if p.Heading.Big != "25 Dec 2026" || len(p.Maps[0].Planets) != 4 || p.Closer || !p.Further {
		t.Errorf("opens on %s with %d planets", p.Heading.Big, len(p.Maps[0].Planets))
	}
	same(t, "the Earth", values(p.Facts), "To the Sun: 150 million km; Sunlight takes: 8.3 minutes")
	same(t, "its line", p.Maps[0].Line, "Earth: 150 million km to the Sun")
	d.Choose(planets.Neptune)
	d.Zoom(1)
	same(t, "to Saturn", len(d.Solar().Maps[0].Planets), 6)
	d.Zoom(1)
	d.Zoom(1)
	p = d.Solar()
	n := p.Maps[0].Planets[planets.Neptune]
	if !n.Chosen || p.Further || !p.Closer || len(p.Maps[0].Planets) != 8 {
		t.Error("Neptune is not in the furthest view")
	}
	if r := math.Hypot(n.At[0], n.At[1]); math.Abs(r-30.0/31) > 1e-3 {
		t.Errorf("Neptune is drawn %v of the way out", r)
	}
	if got := values(p.Facts); !strings.HasPrefix(got, "To the Sun: 4.49 billion km; To Earth: 4.") || !strings.HasSuffix(got, " hours") {
		t.Errorf("Neptune is %s", got)
	}
	d.Zoom(-1)
	d.Whole()
	same(t, "all", d.Solar().Further, false)
}

// FR-044 and FR-046: the arrows keep to the calendar and the years held; the
// line of years keeps the day.
func TestMovingThroughDates(t *testing.T) {
	t.Parallel()
	d := on(Solar)
	enterDate(t, d, false, "31012001")
	d.Move(1)
	same(t, "a month on", d.Solar().Maps[0].Date, "28 February 2001")
	d.Stride(planets.Day)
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
		"30022001": "There is no such day in the calendar.", "": "There is no such day in the calendar.", "01011899": "The atlas runs from 1900 to 2100.",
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
	if l := d.Solar().Maps[0].Line; !strings.HasPrefix(l, "Mars: 224 million km to the Sun, ") || !strings.HasSuffix(l, " km to the Earth") {
		t.Errorf("Mars's line is %q", l)
	}
}
