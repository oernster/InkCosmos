package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/eclipses"
)

// The made-up eclipses in order of time.
const (
	sunHalf = iota
	moonFaint
	sunWhole
	moonWhole
	moonHalf
	sunRing
)

// firsts are the date of the first eclipse shown with how many are listed.
func firsts(p EclipsesPage) (string, int) { return p.Rows[p.From].Date, len(p.Rows) }

func listed(t *testing.T, d desk, first string, count int) {
	t.Helper()
	if got, n := firsts(d.Eclipses()); got != first || n != count {
		t.Errorf("%d are listed from %s, not %d from %s", n, got, count, first)
	}
}

// FR-180: the list starts with the next eclipse; it can be moved and be of one
// body alone.
func TestTheListOfEclipses(t *testing.T) {
	t.Parallel()
	d := on(Eclipses)
	p := d.Eclipses()
	listed(t, d, "10 January 2027", 6)
	same(t, "the note", p.Note, "The next ones. 2020 to 2027 are listed.")
	r := p.Rows[p.From]
	if r.At != sunWhole || r.Kind != "Total" || r.Body != "Sol" || r.Of != "of Sol" || r.Time != "10:07 UT" || r.Drawn.Moon || r.Drawn.Size != 1.05 {
		t.Errorf("the first is %+v", r)
	}
	same(t, "a time just before midnight", p.Rows[sunRing].Time, "23:59 UT")
	if m := p.Rows[moonWhole].Drawn; !m.Moon || m.Up >= 0 || m.Part <= m.Full || m.Full <= 1 {
		t.Errorf("the Moon in the shadow is %+v", m)
	}
	d.From(0)
	listed(t, d, "1 March 2020", 6)
	same(t, "the note", d.Eclipses().Note, "2020 to 2027 are listed.")
	d.From(-3)
	listed(t, d, "1 March 2020", 6)
	d.From(99)
	listed(t, d, "20 July 2027", 6)
	d.Of(2)
	listed(t, d, "5 July 2027", 3) // none of the Moon's is as late
	if c := d.Eclipses().Choices; len(c) != 3 || !c[2].On || c[0].On || c[1].Name != "Sol (the Sun)" {
		t.Errorf("the choices are %v", c)
	}
	d.From(1)
	listed(t, d, "24 January 2027", 3)
	same(t, "the note", d.Eclipses().Note, "The next ones. 2020 to 2027 are listed.")
	same(t, "the article of a list", d.Article(), "")
}

// FR-181 and FR-012: what is told of each kind.
func TestOneEclipse(t *testing.T) {
	t.Parallel()
	const eyes = "Never look at the Sun without proper eclipse glasses."
	for i, want := range []struct{ date, kind, facts, where, warning, read, article string }{
		{"1 March 2020", "Partial eclipse of Sol", "Greatest at: 07:00 UT; Covered at most: 50% of its width", "Partial in: Farlands.", eyes, "Read about eclipses", "Solar eclipse"},
		{"10 December 2026", "Penumbral eclipse of the Moon", "Greatest at: 03:00 UT; In part shadow for: 3 h 0 min", "Seen from: Farlands.", "", "Read about it", "December 2026 lunar eclipse"},
		{"10 January 2027", "Total eclipse of Sol", "Greatest at: 10:07 UT; All covered for: 2 min 5 s", "Total in: Nearlands. Partial in: Farlands, northern Nearlands.", eyes, "Read about it", "Solar eclipse of January 10, 2027"},
		{"24 January 2027", "Total eclipse of the Moon", "Greatest at: 05:00 UT; Total for: 1 h 0 min; Partial or total: 3 h 20 min", "", "", "Read about it", "January 2027 lunar eclipse"},
		{"5 July 2027", "Partial eclipse of the Moon", "Greatest at: 06:00 UT; Partial for: 25 min", "Seen from: Nearlands.", "", "Read about eclipses", "Lunar eclipse"},
		{"20 July 2027", "Annular eclipse of Sol", "Greatest at: 23:59 UT; A ring for: 45 s", "Annular in: Farlands. Partial in: Nearlands.", eyes, "Read about eclipses", "Solar eclipse"},
	} {
		d := on(Eclipses)
		if _, ok := d.EclipseShown(); ok {
			t.Fatal("one is looked at from the start")
		}
		d.Look(i)
		p, ok := d.EclipseShown()
		if !ok {
			t.Fatal("none is looked at")
		}
		same(t, "the date", p.Date, want.date)
		same(t, "the kind", p.Kind, want.kind)
		same(t, "the figures", values(p.Facts), want.facts)
		same(t, "where", strings.Join(p.Where, " "), want.where)
		same(t, "the warning", p.Warning, want.warning)
		same(t, "the button", p.Read, want.read)
		same(t, "the article", d.Article(), want.article)
		same(t, "the caption is of the Moon", strings.Contains(p.Caption, "Moon"), p.Drawn.Moon)
		same(t, "the next one is said", p.Place == "Next one", i == sunWhole)
	}
}

// FR-180: the arrows go through those listed and stop at the ends; the list is
// then where they stopped.
func TestTurningThroughTheEclipses(t *testing.T) {
	t.Parallel()
	d := on(Eclipses)
	d.Move(1) // with none looked at there is nothing to turn
	listed(t, d, "10 January 2027", 6)
	d.Of(1 + int(eclipses.Sun))
	d.Look(sunWhole)
	d.Move(1)
	p, _ := d.EclipseShown()
	same(t, "the one after it", p.Date, "20 July 2027")
	same(t, "its place", p.Place, "3 of 3")
	d.Move(1)
	p, _ = d.EclipseShown()
	same(t, "after the last", p.Date, "20 July 2027")
	d.Leave()
	listed(t, d, "20 July 2027", 3)
}

// FR-180: a date entered starts the list there; one outside those held is
// refused, saying which are.
func TestADateOfEclipses(t *testing.T) {
	t.Parallel()
	const held = "Eclipses from 1 March 2020 to 20 July 2027 are held."
	d := on(Eclipses)
	same(t, "the pad", d.Ask(false).Held, held)
	enterDate(t, d, false, "02032020")
	listed(t, d, "10 December 2026", 6)
	for digits, note := range map[string]string{"28022020": held, "21072027": held, "30022021": "There is no such day in the calendar."} {
		if p, ok := d.EnterDate(typed(d.Ask(false), digits)); ok || p.Note != note {
			t.Errorf("%s: %q", digits, p.Note)
		}
	}
}

// FR-006: a bookmark is of the list where it stood or of one eclipse; one that
// cannot be is put right.
func TestKeepingEclipses(t *testing.T) {
	t.Parallel()
	d := on(Eclipses)
	d.Keep()
	d.Look(moonWhole)
	d.Keep()
	again := opened(State{Bookmarks: append(slices.Clone(d.kept.State.Bookmarks), Page{Subject: Eclipses, Eclipses: EclipsesAt{Only: 9, Day: 3}})})
	rows, _ := again.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	if want := []string{"Total eclipse of the Moon, 24 Jan 2027", "From 10 January 2027", "From 10 January 2027"}; !slices.Equal(names, want) {
		t.Errorf("the bookmarks are %q", names)
	}
	again.Return(0)
	if p, ok := again.EclipseShown(); !ok || p.Date != "24 January 2027" {
		t.Error("an eclipse's bookmark does not show it")
	}
	again.Return(2)
	if _, ok := again.EclipseShown(); ok {
		t.Error("an eclipse there is not is looked at")
	}
	listed(t, again, "10 January 2027", 6)
}
