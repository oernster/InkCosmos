package sources

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// town is a line of a made-up table of cities.
func town(name, lat, long, kind, country, region, people, zone string) string {
	columns := make([]string, cityColumns)
	for i, s := range map[int]string{cityName: name, cityLat: lat, cityLong: long, cityKind: kind, cityCountry: country, cityRegion: region, cityPeople: people, cityZone: zone} {
		columns[i] = s
	}
	return strings.Join(columns, "\t")
}

const (
	madeRegions   = "NL.01\tHigh Fells\tHigh Fells\t1\n"
	madeCountries = "# a remark\nNL\tNLL\t1\tNL\tNearlands\n"
	township      = "United Townships of Ash, Birch, Cedar, Elder, Hazel, Oak, Rowan, Willow and Yew"
)

// FR-160: cities come with those of the most people first, without a section of a
// city, a numbered part of one close by or a name no key enters.
func TestReadingCities(t *testing.T) {
	t.Parallel()
	got, err := ReadCities(zipped(t, map[string]string{citiesTable: strings.Join([]string{
		town("Hill", "10", "20", "PPL", "NL", "01", "7000", "Europe/London"),
		town("Bröok", "50", "1", "PPLC", "NL", "01", "900000", "Europe/London"),
		town("Bröok 05", "50.1", "1", "PPL", "NL", "01", "60000", "Europe/London"),
		town("Bröok 9", "55", "1", "PPL", "NL", "", "8000", "Europe/London"),
		town("East Bröok", "50", "1", "PPLX", "NL", "01", "50000", "Europe/London"),
		town("Дом", "50", "1", "PPL", "NL", "01", "50000", "Europe/London"),
		town("Dom Дом", "50", "2", "PPL", "NL", "01", "6000", "Europe/London"),
		town(township, "51", "2", "PPL", "NL", "01", "5500", "Europe/London"),
	}, "\n")}), []byte(madeRegions), []byte(madeCountries))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range got {
		names = append(names, c.Name)
	}
	if want := "Bröok|Bröok 9|Hill|Dom|United Townships of Ash"; strings.Join(names, "|") != want {
		t.Errorf("the cities are %q", names)
	}
	if c := got[0]; c.Plain != "brook" || c.Region != "High Fells" || c.Country != "Nearlands" || c.Lat != 50 || c.People != 900000 {
		t.Errorf("the first is %+v", c)
	}
}

func TestCitiesThatCannotBeRead(t *testing.T) {
	t.Parallel()
	good := town("Hill", "10", "20", "PPL", "NL", "01", "7000", "Europe/London")
	table := func(line string) []byte { return zipped(t, map[string]string{citiesTable: line}) }
	for name, of := range map[string][3][]byte{
		"not a zip":          {[]byte("x"), []byte(madeRegions), []byte(madeCountries)},
		"no table in it":     {zipped(t, map[string]string{"other.txt": good}), []byte(madeRegions), []byte(madeCountries)},
		"nothing in it":      {table(""), []byte(madeRegions), []byte(madeCountries)},
		"a short line":       {table("1\tHill"), []byte(madeRegions), []byte(madeCountries)},
		"no such figure":     {table(strings.Replace(good, "10", "north", 1)), []byte(madeRegions), []byte(madeCountries)},
		"no regions":         {table(good), nil, []byte(madeCountries)},
		"no countries":       {table(good), []byte(madeRegions), nil},
		"a country unlisted": {table(town("Hill", "10", "20", "PPL", "XX", "01", "7000", "Europe/London")), []byte(madeRegions), []byte(madeCountries)},
	} {
		if _, err := ReadCities(of[0], of[1], of[2]); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPlainNames(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"São Paulo": "sao paulo", "Łódź": "lodz", "Sant'Eufemia": "santeufemia sant eufemia", "Saint-Denis (Nord)": "saint denis nord"} {
		if got := Plain(name); got != want {
			t.Errorf("%s is %q", name, got)
		}
	}
}

// FR-164: the stars of the sky are those brighter than magnitude 4, the brightest
// first, each with its direction and only a name of its own.
func TestReadingTheNight(t *testing.T) {
	t.Parallel()
	const head = "id,proper,mag,ra,dec\n"
	night := func(lines string) []byte { return packedAs(t, head+lines) }
	got, err := ReadNight(night("0,Sol,-26.7,0,0\n1,,3.9,6,0\n2,Ash,-1.4,0,90\n3,Dim,4.1,0,0"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "Ash" || got[1].Name != "" || math.Abs(got[0].Way.Z-1) > 1e-9 || math.Abs(got[1].Way.Y-1) > 1e-9 {
		t.Errorf("the stars are %+v", got)
	}
	for name, file := range map[string][]byte{"not packed": []byte(head), "no such figure": night("1,,bright,6,0"), "no such place": night("1,,3,east,0")} {
		if _, err := ReadNight(file); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
