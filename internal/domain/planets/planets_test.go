package planets

import (
	"errors"
	"math"
	"testing"
	"time"
)

// FR-044 and FR-046: a day the month has not is its last; a date outside the
// calendar or the years held is not taken.
func TestDates(t *testing.T) {
	t.Parallel()
	jan := Date{2023, 1, 31}
	for _, c := range []struct {
		got, want Date
	}{
		{jan.Moved(Month, 1), Date{2023, 2, 28}},
		{Date{2024, 1, 31}.Moved(Month, 1), Date{2024, 2, 29}},
		{jan.Moved(Month, -1), Date{2022, 12, 31}},
		{jan.Moved(Day, 1), Date{2023, 2, 1}},
		{Date{2024, 2, 29}.Moved(Year, 1), Date{2025, 2, 28}},
		{Date{2024, 2, 29}.In(1900), Date{1900, 2, 28}},
		{DateOf(time.Date(2026, 12, 25, 23, 0, 0, 0, time.FixedZone("", -2*3600))), Date{2026, 12, 26}},
	} {
		if c.got != c.want {
			t.Errorf("%v, want %v", c.got, c.want)
		}
	}
	for d, held := range map[Date]bool{
		{2023, 2, 30}: false, {2023, 13, 1}: false, {1899, 12, 31}: false, {2101, 1, 1}: false, {}: false,
		{1900, 1, 1}: true, {2100, 12, 31}: true, {1969, 7, 20}: true,
	} {
		if d.Held() != held {
			t.Errorf("%v held: %v", d, !held)
		}
	}
	for _, y := range []int{FirstYear, 1969, LastYear} {
		if got := YearAlong(Date{y, 7, 1}.Along()); got != y {
			t.Errorf("%d comes back as %d", y, got)
		}
	}
	if YearAlong(2) != LastYear || YearAlong(-1) != FirstYear {
		t.Error("beside the line is outside the years held")
	}
}

// flat is a system whose planets each stand still, b's so many AU out along the
// axis Z of the Earth's equator; the Earth lies along X.
func flat() *System {
	var s [Bodies]Series
	for b := range s {
		s[b] = Series{Days: 1e5, Step: AU, Terms: 1, Curve: []int32{0, 0, int32(b + 1)}}
	}
	s[Earth].Curve = []int32{1, 0, 0}
	return NewSystem(s)
}

// A series is summed as its Chebyshev polynomials are defined, piece by piece,
// and held to its first and last pieces.
func TestASeriesIsSummed(t *testing.T) {
	t.Parallel()
	s := Series{Days: 10, Step: 2, Terms: 4, Curve: []int32{
		1, 2, 3, 4, 0, 0, 0, 0, 5, 0, 0, 0,
		7, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0,
	}}
	const x = 0.2 // of 6 days into a piece of 10
	want := 2 * (1 + 2*x + 3*(2*x*x-1) + 4*(4*x*x*x-3*x))
	if v := s.Equatorial(6); math.Abs(v.X-want) > 1e-12 || v.Y != 0 || v.Z != 10 {
		t.Errorf("%v, want %v", v, want)
	}
	if v := s.Equatorial(25); v.X != 14 || v.Y != 2*2 {
		t.Errorf("past the end is %v", v)
	}
}

// A fitted series follows what it was fitted to; a place that cannot be had
// stops the fitting.
func TestAFittedSeriesFollowsItsSource(t *testing.T) {
	t.Parallel()
	circle := func(day float64) (Vec, error) {
		sin, cos := math.Sincos(2 * math.Pi * day / 100)
		return Vec{AU * cos, AU * sin, day}, nil
	}
	shape := Series{Days: 40, Step: 20, Terms: 13}
	s, err := Fit(200, shape, circle)
	if err != nil || len(s.Curve) != 5*13*Axes {
		t.Fatalf("%d terms: %v", len(s.Curve), err)
	}
	for day := 0.0; day < 200; day += 0.7 {
		want, _ := circle(day)
		if off := s.Equatorial(day).To(want); off > 150 {
			t.Errorf("%.0f km out on day %.1f", off, day)
		}
	}
	gone := errors.New("gone")
	if _, err := Fit(200, shape, func(float64) (Vec, error) { return Vec{}, gone }); !errors.Is(err, gone) {
		t.Errorf("no place: %v", err)
	}
}

// FR-040: kept beside the Earth's equator, drawn beside its orbit; the tilt
// changes no distance.
func TestPositionsAreTurnedToTheEarthsOrbit(t *testing.T) {
	t.Parallel()
	s, d := flat(), Date{2026, 12, 25}
	m := s.At(Mars, d)
	if math.Abs(m.Z/AU-4*math.Cos(leaning)) > 1e-9 || math.Abs(m.Y/AU-4*math.Sin(leaning)) > 1e-9 {
		t.Errorf("Mars is at %v", m)
	}
	k := s.Known(Mars, d)
	if math.Abs(k.Sun-4*AU) > 1 || math.Abs(k.Earth-math.Sqrt(17)*AU) > 1 || k.Light != k.Earth/Light {
		t.Errorf("Mars: %+v", k)
	}
	if e := s.Known(Earth, d); e.Earth != 0 || math.Abs(e.Light-499) > 0.1 {
		t.Errorf("the Earth: %+v", e)
	}
	for _, d := range []Date{{1900, 1, 1}, {2100, 12, 31}} {
		if got := s.Orbit(Neptune, d); len(got) != Points || got[0] != s.At(Neptune, d) {
			t.Errorf("Neptune's orbit about %v has %d points", d, len(got))
		}
	}
}

// FR-042: each view reaches further than the last and ends at its planet.
func TestViews(t *testing.T) {
	t.Parallel()
	last := 0.0
	for v := range Views {
		if v.Reach() <= last || !v.Furthest().Real() {
			t.Errorf("view %d reaches %v", v, v.Reach())
		}
		last = v.Reach()
	}
	if Body(-1).Real() || Bodies.Real() || Mars.String() != "Mars" {
		t.Error("a planet is misnamed")
	}
}
