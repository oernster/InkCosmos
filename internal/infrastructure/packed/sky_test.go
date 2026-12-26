package packed

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// The places the published figures are for.
var (
	paris  = sky.Spot{Lat: 48.85341, Long: 2.3488}
	sydney = sky.Spot{Lat: -33.86785, Long: 151.20732}
	tromso = sky.Spot{Lat: 69.6489, Long: 18.95508}
)

func days(year int, month time.Month, day, hour int) float64 {
	from := time.Date(planets.FirstYear, 1, 1, 0, 0, 0, 0, time.UTC)
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC).Sub(from).Hours() / 24
}

// apart is the angle between two places on the sky in degrees.
func apart(a, b sky.At) float64 {
	const degree = math.Pi / 180
	cos := math.Sin(a.Height*degree)*math.Sin(b.Height*degree) + math.Cos(a.Height*degree)*math.Cos(b.Height*degree)*math.Cos((a.Round-b.Round)*degree)
	return math.Acos(min(1, cos)) / degree
}

// FR-164: heights and directions agree with NASA JPL's Horizons, which leaves the
// air out as they do. The rule asks for half a degree.
func TestTheSkyAgreesWithHorizons(t *testing.T) {
	t.Parallel()
	const furthest = 0.02
	system := loaded(t).System
	for _, c := range []struct {
		name string
		at   sky.Spot
		days float64
		want [sky.Bodies]sky.At
	}{
		{"Paris, 14 January 2027", paris, days(2027, 1, 14, 20), [sky.Bodies]sky.At{
			{Height: -35.459057, Round: 278.007881}, {Height: 33.014142, Round: 240.373414}, {Height: -29.744589, Round: 270.544783},
			{Height: -58.483657, Round: 341.086827}, {Height: -2.368346, Round: 69.993664}, {Height: 9.504129, Round: 79.558560},
			{Height: 27.713980, Round: 235.925802}, {Height: 61.425671, Round: 173.187803}, {Height: 22.294277, Round: 241.097983},
		}},
		{"Sydney, 21 June 1950", sydney, days(1950, 6, 21, 3), [sky.Bodies]sky.At{
			{Height: 30.734955, Round: 343.056773}, {Height: 21.907545, Round: 55.221284}, {Height: 25.589649, Round: 320.751105},
			{Height: 17.884469, Round: 305.162563}, {Height: 10.235665, Round: 84.559508}, {Height: -22.345066, Round: 240.211079},
			{Height: 18.674495, Round: 65.804340}, {Height: 31.769599, Round: 349.543277}, {Height: 3.109735, Round: 93.033818},
		}},
		{"Tromsø, 5 March 2099", tromso, days(2099, 3, 5, 15), [sky.Bodies]sky.At{
			{Height: 4.167353, Round: 240.884166}, {Height: 9.724991, Round: 73.181808}, {Height: -4.912159, Round: 255.348920},
			{Height: -18.342236, Round: 268.376927}, {Height: -32.907236, Round: 293.147933}, {Height: -5.235949, Round: 57.367475},
			{Height: -19.135850, Round: 37.164807}, {Height: 22.531799, Round: 215.723965}, {Height: -2.405177, Round: 61.509401},
		}},
	} {
		dome := sky.Over(system, c.at, c.days)
		for b, want := range c.want {
			if off := apart(dome.Body(sky.Body(b)), want); off > furthest {
				t.Errorf("%s: %s is %.3f degrees out", c.name, sky.Body(b), off)
			}
		}
	}
}

// FR-165: rising and setting agree with the US Naval Observatory (the Sun and the
// Moon) and Horizons (the planets) to within 3 minutes. Times are minutes into
// the day by the place's clock.
func TestRisingAndSettingAgreeWithAnAlmanac(t *testing.T) {
	t.Parallel()
	const minutes, most = 24 * 60, 3
	never := math.NaN()
	at := func(hour, minute float64) float64 { return hour*60 + minute }
	system := loaded(t).System
	for _, c := range []struct {
		name       string
		at         sky.Spot
		start      float64
		body       sky.Body
		rises, set float64
	}{
		{"Paris", paris, days(2027, 1, 13, 23), sky.Sun, at(8, 40), at(17, 20)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Moon, at(11, 7), never},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Mercury, at(9, 20), at(17, 52)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Venus, at(5, 6), at(14, 16)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Mars, at(21, 12), at(11, 5)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Jupiter, at(19, 57), at(10, 19)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Saturn, at(11, 44), at(0, 5)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Uranus, at(13, 31), at(5, 2)},
		{"Paris", paris, days(2027, 1, 13, 23), sky.Neptune, at(11, 24), at(23, 25)},
		{"Sydney", sydney, days(2027, 3, 19, 13), sky.Sun, at(6, 58), at(19, 7)},
		{"Sydney", sydney, days(2027, 3, 19, 13), sky.Moon, at(17, 43), at(4, 7)},
	} {
		day := sky.DayOf(system, c.at, c.body, c.start, 1)
		for name, one := range map[string]struct {
			got  []float64
			want float64
		}{"rises": {day.Rises, c.rises}, "sets": {day.Sets, c.set}} {
			switch {
			case math.IsNaN(one.want):
				if len(one.got) != 0 {
					t.Errorf("%s: %s %s at %v", c.name, c.body, name, one.got)
				}
			case len(one.got) != 1 || math.Abs(one.got[0]*minutes-one.want) > most:
				t.Errorf("%s: %s %s at %v of the day, not minute %.0f", c.name, c.body, name, one.got, one.want)
			}
		}
	}
	if midsummer := sky.DayOf(system, tromso, sky.Sun, days(2027, 6, 20, 22), 1); len(midsummer.Sets) != 0 || len(midsummer.Up) != 1 {
		t.Errorf("the Sun in Tromsø on 21 June is up %+v", midsummer)
	}
}

// FR-160: the acceptance's own searches over the cities built in.
func TestTheCitiesBuiltIn(t *testing.T) {
	t.Parallel()
	atlas := loaded(t).Cities
	said := func(c cities.City) string { return c.Name + ", " + c.Region + ", " + c.Country }
	for typed, want := range map[string][]string{
		"paris": {"Paris, Île-de-France, France", "Paris, Texas, United States"}, "sao p": {"São Paulo, São Paulo, Brazil"},
		"tromso": {"Tromsø, Troms, Norway"}, "munic": {"Munich, Bavaria, Germany"},
	} {
		got := atlas.Find(typed, 10)
		for i, w := range want {
			if i >= len(got) || said(got[i]) != w {
				t.Errorf("%q finds %v", typed, got)
				break
			}
		}
		if slices.ContainsFunc(got, func(c cities.City) bool {
			return strings.Contains(c.Name, "Arrondissement") || strings.HasPrefix(c.Name, "Paris 0")
		}) {
			t.Errorf("%q finds a district: %v", typed, got)
		}
	}
	if got := atlas.Find("zzzz", 10); len(got) != 0 {
		t.Errorf("zzzz finds %v", got)
	}
	if got := atlas.Nearest(51.5, -0.1); got.Zone != "Europe/London" {
		t.Errorf("the nearest to London is %+v", got)
	}
	for zone := range atlas.Zones() {
		if _, err := time.LoadLocation(zone); err != nil {
			t.Errorf("%v", err)
		}
	}
}

// FR-164: every star brighter than magnitude 4 is there, a direction for each.
func TestTheNightBuiltIn(t *testing.T) {
	t.Parallel()
	night := loaded(t).Night
	named := map[string]sky.Star{}
	for _, s := range night {
		if s.Seen >= sky.Faintest || math.Abs(s.Way.To(planets.Vec{})-1) > 1e-4 {
			t.Errorf("%+v is drawn", s)
		}
		named[s.Name] = s
	}
	if len(night) < 500 || night[0].Name != "Sirius" {
		t.Errorf("%d stars, %s first", len(night), night[0].Name)
	}
	// Sirius is at right ascension 101.287 degrees, declination -16.716.
	way := named["Sirius"].Way
	if ra, dec := math.Atan2(way.Y, way.X)*180/math.Pi, math.Asin(way.Z)*180/math.Pi; math.Abs(ra-101.287) > 0.01 || math.Abs(dec+16.716) > 0.01 {
		t.Errorf("Sirius is at %.3f, %.3f", ra, dec)
	}
}

// What is written is read back whole; a part of it never is.
func TestPackingTheCitiesAndTheNight(t *testing.T) {
	t.Parallel()
	all := []cities.City{
		{Name: "São Alto", Plain: "sao alto", Region: "Up", Country: "Farlands", Zone: "Etc/UTC", Lat: -23.5, Long: -46.25, People: 9},
		{Name: "Alton", Plain: "alton", Country: "Farlands", Zone: "Etc/UTC", Lat: 1, Long: 2},
	}
	raw, err := EncodeCities(all)
	if err != nil {
		t.Fatal(err)
	}
	if back, err := DecodeCities(raw); err != nil || !reflect.DeepEqual(back, cities.New(all)) {
		t.Errorf("read back as %+v: %v", back, err)
	}
	stars := []sky.Star{{Name: "Ash", Seen: -1.5, Way: planets.Vec{X: 0.6, Y: -0.8}}, {Seen: 3.9, Way: planets.Vec{Z: 1}}}
	night, err := EncodeNight(stars)
	if err != nil {
		t.Fatal(err)
	}
	if back, err := DecodeNight(night); err != nil || !reflect.DeepEqual(back, stars) {
		t.Errorf("read back as %+v: %v", back, err)
	}
	for cut := range raw {
		if _, err := DecodeCities(raw[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(raw))
		}
	}
	for cut := range night {
		if _, err := DecodeNight(night[:cut]); err == nil {
			t.Fatalf("%d bytes of %d are taken", cut, len(night))
		}
	}
	if empty, err := EncodeCities(nil); err != nil {
		t.Fatal(err)
	} else if _, err := DecodeCities(empty); err == nil {
		t.Error("an atlas without a city is taken")
	}
	if empty, err := EncodeNight(nil); err != nil {
		t.Fatal(err)
	} else if _, err := DecodeNight(empty); err == nil {
		t.Error("a night without a star is taken")
	}
}
