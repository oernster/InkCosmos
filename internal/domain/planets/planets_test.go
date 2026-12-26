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
	return NewSystem(s, Series{Days: 1e5, Step: 1000, Terms: 1, Curve: []int32{0, 384, 0}})
}

// FR-164: seen from the Earth, the Sun is where it is not, the Moon where its own
// series has it and a planet where it was when its light left.
func TestSeenFromTheEarth(t *testing.T) {
	t.Parallel()
	s := flat()
	if got := s.Sun(0); got != (Vec{X: -AU}) {
		t.Errorf("the Sun is at %v", got)
	}
	if got := s.Moon(0); got != (Vec{Y: 384000}) {
		t.Errorf("the Moon is at %v", got)
	}
	const each = 1e6 // km a day along Y
	s.series[Mars] = Series{Days: 1e5, Step: each * 1e5 / 2, Terms: 2, Curve: []int32{0, 0, 1, 1, 0, 0}}
	got := s.Seen(Mars, 1000)
	took := got.To(Vec{}) / Light / secondsPerDay
	if want := each * (1000 + ahead/secondsPerDay - took); math.Abs(got.Y-want) > 1 || got.X != -AU {
		t.Errorf("Mars is seen at %v, not %.0f along", got, want)
	}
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

// FR-042: each view draws its own planets and looks at one of them.
func TestViews(t *testing.T) {
	t.Parallel()
	for v, want := range map[View]struct {
		bodies     int
		from, kept Body
		gone, own  Body
	}{
		Inner: {4, Mercury, Mars, Neptune, Earth}, Outer: {5, Jupiter, Saturn, Mars, Neptune},
		Orrery: {9, Mercury, Pluto, Body(-1), Earth}, Pair: {1, Pluto, Pluto, Mars, Pluto},
	} {
		if b := v.Bodies(); len(b) != want.bodies || b[0] != want.from {
			t.Errorf("view %d draws %v", v, b)
		}
		if v.Looking(want.kept) != want.kept || v.Looking(want.gone) != want.own {
			t.Errorf("view %d looks at %v, then %v", v, v.Looking(want.kept), v.Looking(want.gone))
		}
	}
	if len(AllViews) != int(Views) {
		t.Errorf("%d views are offered", len(AllViews))
	}
	if Mars.String() != "Mars" {
		t.Error("a planet is misnamed")
	}
}

// FR-048 and FR-049: the rings are evenly spaced with the belt between Mars's and
// Jupiter's; a planet keeps its angle.
func TestTheOrrery(t *testing.T) {
	t.Parallel()
	const near = 1e-12
	step, belt := Ring(Venus)-Ring(Mercury), BeltRing()
	if math.Abs(Ring(Jupiter)-Ring(Mars)-2*step) > near || math.Abs(Ring(Pluto)-1) > near || math.Abs((belt[0]+belt[1])/2-Ring(Mars)-step) > near {
		t.Error("the rings are not evenly spaced")
	}
	if at := Turned(Vec{X: 3 * AU, Y: 4 * AU, Z: AU}, 0.5); math.Abs(at[0]-0.3) > near || math.Abs(at[1]-0.4) > near {
		t.Errorf("a planet is turned to %v", at)
	}
	for _, v := range []View{Inner, Outer} {
		sun, edge := v.Placed(Vec{}), v.Placed(Vec{X: BeltTo})
		if b := v.Belt(); math.Abs(edge[0]-sun[0]-b[1]) > near || b[0] >= b[1] {
			t.Errorf("view %d has the belt from %v to %v", v, b[0], b[1])
		}
	}
}

// FR-040: a body that takes longer to go round than the years held is drawn on
// the ellipse it is on that day, here one 40 au wide and a quarter off a circle.
func TestALongOrbitIsAnEllipse(t *testing.T) {
	t.Parallel()
	const far, lean, days = 40 * AU, 0.25, 73100
	turn := 2 * math.Pi * math.Sqrt(far*far*far/pull) / secondsPerDay
	place := func(day float64) (Vec, error) {
		mean, e := 2*math.Pi*day/turn, 0.0
		for range 50 {
			e = mean + lean*math.Sin(e)
		}
		return Vec{X: far * (math.Cos(e) - lean), Y: far * math.Sqrt(1-lean*lean) * math.Sin(e)}, nil
	}
	fitted, err := Fit(days, Series{Days: 320, Step: 20, Terms: 13}, place)
	if err != nil {
		t.Fatal(err)
	}
	var all [Bodies]Series
	all[Pluto] = fitted
	s := NewSystem(all, Series{})
	for _, d := range []Date{{1900, 1, 1}, {1990, 5, 6}, {2100, 12, 31}} {
		round, least, most := s.Orbit(Pluto, d), math.Inf(1), 0.0
		if off := round[0].To(s.At(Pluto, d)); len(round) != Points || off > 1 {
			t.Errorf("%v: the orbit starts %.0f km from Pluto", d, off)
		}
		for _, at := range round {
			r := at.To(Vec{})
			least, most = min(least, r), max(most, r)
		}
		if math.Abs(least/AU-30) > 0.05 || math.Abs(most/AU-50) > 0.05 {
			t.Errorf("%v: it runs from %.2f to %.2f au", d, least/AU, most/AU)
		}
	}
}

// FR-050: Charon is where JPL's satellite ephemeris PLU060 has it (Horizons,
// Charon about Pluto beside the plane of the Earth's orbit, kilometres).
func TestCharonIsWhereItsSourceHasIt(t *testing.T) {
	t.Parallel()
	const furthest = 20.0
	for _, c := range []struct {
		day float64 // from noon on 1 January 2000 in the source's clock
		at  Vec
	}{
		{2415021.5 - 2451545, Vec{10792.698, 1579.718, -16278.149}},
		{2451725.5 - 2451545, Vec{-12249.114, -4130.499, 14729.209}},
		{2488429.5 - 2451545, Vec{13343.341, 6545.137, -12768.520}},
	} {
		// The dates are midnights in that clock, which runs ahead of the one a
		// date is in: Charon goes round by so much less.
		d := DateOf(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(c.day * 24 * float64(time.Hour))))
		angle := CharonAt(d) - 2*math.Pi*ahead/secondsPerDay/CharonTurns
		pole := Vec{-0.6780451933761691, 0.6236738395607095, -0.38895457008123185}
		node := Vec{-pole.Y, pole.X, 0}
		node = node.times(1 / node.long())
		if off := node.turned(pole, angle).times(Apart).To(c.at); off > furthest {
			t.Errorf("%v: %.0f km out", d, off)
		}
	}
}
