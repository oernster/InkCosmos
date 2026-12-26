package packed

import (
	"errors"
	"reflect"
	"testing"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/testkit"
)

// FR-180 and FR-181 over the tables built in: how many there are and three known
// eclipses.
func TestTheEclipsesBuiltIn(t *testing.T) {
	t.Parallel()
	c := loaded(t).Shadows
	if suns, moons := len(c.Of(eclipses.Sun)), len(c.Of(eclipses.Moon)); suns != 452 || moons != 457 {
		t.Errorf("%d of the Sun and %d of the Moon", suns, moons)
	}
	for _, want := range []struct {
		on              planets.Date
		body            eclipses.Body
		kind            eclipses.Kind
		minute, seconds int
	}{
		{planets.Date{Year: 2027, Month: 8, Day: 2}, eclipses.Sun, eclipses.Total, 10*60 + 7, 6*60 + 23},
		{planets.Date{Year: 1999, Month: 8, Day: 11}, eclipses.Sun, eclipses.Total, 11*60 + 3, 2*60 + 23},
		{planets.Date{Year: 2028, Month: 12, Day: 31}, eclipses.Moon, eclipses.Total, 16*60 + 52, 0},
	} {
		i, ok := c.On(int(want.on.Days()))
		if !ok {
			t.Errorf("none on %v", want.on)
			continue
		}
		if e := c.All[i]; e.Body != want.body || e.Kind != want.kind || (e.Second+30)/60 != want.minute || e.Longest != want.seconds || !e.Told || e.Seen == "" {
			t.Errorf("on %v: %+v", want.on, e)
		}
	}
	// A total eclipse of the Moon has it wholly in the full shadow.
	for _, e := range c.All {
		if e.Body == eclipses.Moon && (e.Kind == eclipses.Total) != (e.Size >= 1) {
			t.Errorf("%v is %s at %v", e.Date, e.Kind, e.Size)
		}
	}
}

// FR-140: something is said of each thing that lies ahead.
func TestTheWordsOfTheFarFuture(t *testing.T) {
	t.Parallel()
	about := loaded(t).Book.Ahead
	all := cosmos.Comings()
	if len(about) != len(all) {
		t.Errorf("%d passages for %d things", len(about), len(all))
	}
	for _, e := range all {
		if p := about[e.Key]; p.Article == "" || p.Revision == 0 || len(p.Sentences) == 0 {
			t.Errorf("nothing is said of %s", e.Key)
		}
	}
}

func TestPackingEclipses(t *testing.T) {
	t.Parallel()
	raw, err := EncodeEclipses(testkit.Shadows())
	if err != nil {
		t.Fatal(err)
	}
	c, err := DecodeEclipses(raw)
	if err != nil || !reflect.DeepEqual(c, eclipses.New(testkit.Shadows())) {
		t.Errorf("read back as %v: %v", c, err)
	}
	for name, file := range map[string]string{
		"none": "[]", "another body": `[{"Body": 2, "Date": {"Year": 2000, "Month": 1, "Day": 1}}]`, "another kind": `[{"Kind": -1, "Date": {"Year": 2000, "Month": 1, "Day": 1}}]`, "no such day": `[{"Date": {"Year": 2000, "Month": 2, "Day": 30}}]`,
	} {
		if _, err := DecodeEclipses([]byte(file)); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := DecodeEclipses(raw[:9]); err == nil {
		t.Error("a part of a file is taken")
	}
}
