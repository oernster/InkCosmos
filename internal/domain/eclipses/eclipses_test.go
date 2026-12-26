package eclipses

import (
	"math"
	"slices"
	"testing"
	"time"

	"inkcosmos/internal/domain/planets"
)

// three are eclipses out of order.
func three() *Catalogue {
	return New([]Eclipse{
		{Body: Moon, Kind: Total, Date: planets.Date{Year: 2027, Month: 8, Day: 17}, Second: 100},
		{Body: Sun, Kind: Total, Date: planets.Date{Year: 2027, Month: 8, Day: 2}, Second: 36420},
		{Body: Sun, Kind: Annular, Date: planets.Date{Year: 2028, Month: 1, Day: 26}},
	})
}

// FR-180: eclipses are in order of time, those of one body or of both, found by
// their day.
func TestTheEclipsesInOrder(t *testing.T) {
	t.Parallel()
	c := three()
	if c.All[0].Date.Day != 2 || c.All[2].Date.Year != 2028 {
		t.Errorf("the order is %v", c.All)
	}
	for b, want := range map[Body][]int{Sun: {0, 2}, Moon: {1}, Bodies: {0, 1, 2}} {
		if got := c.Of(b); !slices.Equal(got, want) {
			t.Errorf("those of %d are %v", b, got)
		}
	}
	day := c.All[1].Day()
	if i, ok := c.On(day); !ok || i != 1 {
		t.Errorf("on its day is %d, %v", i, ok)
	}
	for _, none := range []int{day + 1, c.All[2].Day() + 1} {
		if _, ok := c.On(none); ok {
			t.Errorf("there is one on day %d", none)
		}
	}
}

// FR-180: the next one is the one greatest at this moment or after it.
func TestTheNextEclipse(t *testing.T) {
	t.Parallel()
	c := three()
	greatest := time.Date(2027, time.August, 2, 10, 7, 0, 0, time.UTC)
	for at, want := range map[time.Time]int{
		greatest.AddDate(-1, 0, 0): 0, greatest: 0, greatest.Add(time.Second): 1, greatest.AddDate(0, 0, 1): 1, greatest.AddDate(9, 0, 0): 2,
		greatest.In(time.FixedZone("east", 14*3600)): 0,
	} {
		if got := c.Next(at); got != want {
			t.Errorf("at %v the next is %d, not %d", at, got, want)
		}
	}
}

// FR-181: the shadows' widths follow from how much of the Moon is in each. The
// Moon just touches a shadow that it is none of in.
func TestTheShadows(t *testing.T) {
	t.Parallel()
	full, part := Eclipse{Gamma: -1, Size: 0, Outer: 1}.Shadows()
	if near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }; !near(full, 1-MoonWidth) || !near(part, 1+MoonWidth) {
		t.Errorf("the shadows are %v and %v", full, part)
	}
}

func TestTheNamesOfEclipses(t *testing.T) {
	t.Parallel()
	if Sun.String() != "Sun" || Moon.String() != "Moon" || Penumbral.String() != "Penumbral" || Partial.String() != "Partial" {
		t.Error("the names are the wrong way round")
	}
}
