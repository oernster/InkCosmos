package application_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	commonkit "remarkablepro-common/testkit"

	. "inkcosmos/internal/application"
	"inkcosmos/testkit"
)

// settled is a desk with a made-up city for its place, the sky showing.
func settled(t *testing.T, city string) desk {
	t.Helper()
	d := on(Sky)
	settle(t, d, city)
	return d
}

func settle(t *testing.T, d desk, city string) {
	t.Helper()
	typed := strings.ToLower(strings.ReplaceAll(city, "ö", "o"))
	if note := d.Settle(typed, 0); note != "" || d.NeedsPlace() {
		t.Fatalf("%s is not the place: %s", city, note)
	}
}

// FR-160, FR-162 and FR-166: no place is assumed; cities are listed as their
// names are entered and one tapped is the place.
func TestChoosingACity(t *testing.T) {
	t.Parallel()
	d := on(Sky)
	if !d.NeedsPlace() || d.Sky().Place != (Place{}) {
		t.Error("a place is assumed")
	}
	p := d.Places("", 5)
	if p.Purpose == "" || p.None != "" || p.Now != "" || len(p.Rows) != 0 {
		t.Errorf("nothing entered shows %+v", p)
	}
	p = d.Places("brook", 5)
	if len(p.Rows) != 2 || p.Rows[0] != (PlaceRow{testkit.Brook, "Overthere, Farlands"}) || p.Purpose != "" {
		t.Errorf("brook lists %+v", p.Rows)
	}
	same(t, "no more than there is room for", len(d.Places("br", 5).Rows), 5)
	same(t, "no city", d.Places("zzzz", 5).None, "No city has a word starting with zzzz.")
	same(t, "keeping", d.Settle("brook", 1), "")
	got := d.Sky().Place
	if d.NeedsPlace() || got.Name != "Brook" || got.In != "Elsewhere, Nearlands" || got.Zone != "America/New_York" || got.Lat != 40 {
		t.Errorf("the place is %+v", got)
	}
	same(t, "the place now", d.Places("", 5).Now, "Your place: Brook, Nearlands")
	again := opened(d.kept.State)
	again.Show(Sky)
	same(t, "after a restart", again.Sky().Place, got)
	again.Show(Solar)
	same(t, "elsewhere it is not needed", opened(State{}).NeedsPlace(), false)
}

// position is the pad filled in: each number with whether it is counted the other
// way.
func position(lat string, south bool, long string, west bool) Pad {
	p := typed(AskPosition(), lat).In(1)
	p = typed(p, long)
	for i, other := range []bool{south, west} {
		if other {
			p = p.Turned(i)
		}
	}
	return p
}

// FR-161 and FR-162: a position takes the clock of the nearest city, named; one
// that cannot be is refused and what was entered stays.
func TestEnteringAPosition(t *testing.T) {
	t.Parallel()
	d := on(Sky)
	if p, ok := d.EnterPosition(position("51.5", false, "0.1", true)); !ok {
		t.Fatal(p.Note)
	}
	got := d.Sky().Place
	if got.Name != "51.5° N, 0.1° W" || got.In != "Time as in "+testkit.Brook+", Farlands" || got.Zone != "Europe/London" || got.Lat != 51.5 || got.Long != -0.1 {
		t.Errorf("the place is %+v", got)
	}
	same(t, "whose time it is", d.Sky().Heading.Small, "local time")
	same(t, "the place now", d.Places("", 5).Now, "Your place: 51.5° N, 0.1° W")
	for name, c := range map[string]struct {
		pad  Pad
		note string
	}{
		"91 north":   {position("91", false, "1", false), "Latitude up to 90 degrees, longitude up to 180."},
		"181 west":   {position("9", true, "181", true), "Latitude up to 90 degrees, longitude up to 180."},
		"no number":  {position("9", true, "", false), "Enter a number for each."},
		"no figures": {position(Point, true, "1", false), "Enter a number for each."},
	} {
		p, ok := d.EnterPosition(c.pad)
		if ok || p.Note != c.note || p.Fields[0].Digits != c.pad.Fields[0].Digits || p.Fields[1].Digits != c.pad.Fields[1].Digits {
			t.Errorf("%s: %q with %+v", name, p.Note, p.Fields)
		}
	}
	p := position("1", true, "2", false)
	if p.Dates() || p.Fields[0].Name != "Latitude, degrees south" || p.Fields[1].Name != "Longitude, degrees east" || p.Instead(0) != "North instead" || p.Instead(1) != "West instead" {
		t.Errorf("the fields are %+v", p.Fields)
	}
}

// FR-163: the place is in the settings alone and gone from them once forgotten,
// whatever else is kept; the log never holds it.
func TestThePlaceStaysHere(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Northend)
	d.Keep()
	d.Move(1)
	d.Keep()
	said := func() string {
		raw, err := json.Marshal(d.kept.State)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if !strings.Contains(said(), testkit.Northend) {
		t.Error("the place is not kept")
	}
	d.kept.Err = errFull
	same(t, "a place that cannot be kept", d.Settle("brook", 0), "The place could not be saved: it is forgotten when InkCosmos closes.")
	if p, ok := d.EnterPosition(position("1", false, "1", false)); ok || !strings.Contains(p.Note, "could not be saved") {
		t.Errorf("a position that cannot be kept: %q", p.Note)
	}
	same(t, "one that cannot be removed", d.Forget(), "The place could not be removed from the tablet. Try again.")
	d.kept.Err = nil
	same(t, "forgetting", d.Forget(), "")
	if !d.NeedsPlace() {
		t.Error("the place is still there")
	}
	for _, part := range []string{testkit.Northend, "Oslo", "69.6", "Farlands"} {
		if strings.Contains(said(), part) {
			t.Errorf("the settings still hold %s", part)
		}
		if d.log.Says(part) {
			t.Errorf("the log holds %s", part)
		}
	}
	if rows, _ := d.Bookmarks(); len(rows) != 2 {
		t.Errorf("%d bookmarks are left", len(rows))
	}
}

// A place kept from before whose clock is not known is none; the log says so
// without naming it.
func TestAClockNobodyKnows(t *testing.T) {
	t.Parallel()
	log := &commonkit.Log{}
	d := Open(testkit.Sources(), Ports{
		Store: &testkit.Kept{State: State{Place: Place{Name: "Nowhere", Zone: "Nowhere/Atall"}}}, Log: log, Now: testkit.Now,
		Zone: func(string) (*time.Location, error) { return nil, errors.New("unknown time zone Nowhere/Atall") },
	})
	d.Show(Sky)
	if !d.NeedsPlace() || d.Places("", 1).Now != "" {
		t.Error("the place is taken")
	}
	if !log.Says("time zone") || log.Says("Nowhere") {
		t.Error("the log does not say so or names the place")
	}
}
