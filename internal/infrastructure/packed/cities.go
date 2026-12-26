package packed

import (
	"errors"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// The cities of the world and the stars drawn on the sky.
const (
	CitiesFile = "cities.bin"
	NightFile  = "night.bin"

	citiesMagic = "InkCosmos cities 1\n"
	nightMagic  = "InkCosmos night 1\n"
)

const (
	// degreeParts are what a city's place is written in, about 100 metres each,
	// and wayParts what a star's direction is.
	degreeParts = 1e3
	wayParts    = 1e5
	// mostPeople is more than live in any one city.
	mostPeople = 1e9
)

// EncodeCities packs cities in the order given, the most people first. The names
// of regions, countries and zones are written once each.
func EncodeCities(all []cities.City) ([]byte, error) {
	var w packing.Writer
	lists := [3][]string{}
	places := [3]map[string]int{{}, {}, {}}
	for _, c := range all {
		for i, name := range []string{c.Region, c.Country, c.Zone} {
			if _, ok := places[i][name]; !ok {
				places[i][name] = len(lists[i])
				lists[i] = append(lists[i], name)
			}
		}
	}
	for _, list := range lists {
		w.Count(len(list))
		for _, name := range list {
			w.Text(name)
		}
	}
	w.Count(len(all))
	for _, c := range all {
		w.Text(c.Name)
		plain := c.Plain
		if plain == strings.ToLower(c.Name) {
			plain = ""
		}
		w.Text(plain)
		for i, name := range []string{c.Region, c.Country, c.Zone} {
			w.Count(places[i][name])
		}
		parts(&w, c.Lat, degreeParts)
		parts(&w, c.Long, degreeParts)
		w.Count(c.People)
	}
	return w.Packed(citiesMagic)
}

// DecodeCities reads a file EncodeCities wrote.
func DecodeCities(file []byte) (*cities.Atlas, error) {
	r, err := packing.Open(file, citiesMagic)
	if err != nil {
		return nil, err
	}
	var lists [3][]string
	for i := range lists {
		lists[i] = make([]string, r.Count(r.Left()))
		for j := range lists[i] {
			lists[i][j] = r.Text()
		}
	}
	if slices.ContainsFunc(lists[:], func(list []string) bool { return len(list) == 0 }) {
		r.Fail(errors.New("no country"))
		return nil, r.Done()
	}
	of := func(i int) string { return lists[i][r.Count(len(lists[i])-1)] }
	all := make([]cities.City, r.Count(r.Left()))
	for i := range all {
		c := cities.City{Name: r.Text(), Plain: r.Text(), Region: of(0), Country: of(1), Zone: of(2)}
		if c.Plain == "" {
			c.Plain = strings.ToLower(c.Name)
		}
		c.Lat, c.Long, c.People = readParts(r, degreeParts), readParts(r, degreeParts), r.Count(mostPeople)
		all[i] = c
	}
	if len(all) == 0 {
		r.Fail(errors.New("no city"))
	}
	if err := r.Done(); err != nil {
		return nil, err
	}
	return cities.New(all), nil
}

// EncodeNight packs the stars drawn on the sky.
func EncodeNight(all []sky.Star) ([]byte, error) {
	var w packing.Writer
	w.Count(len(all))
	for _, s := range all {
		w.Text(s.Name)
		parts(&w, s.Seen, magnitudeParts)
		for _, v := range []float64{s.Way.X, s.Way.Y, s.Way.Z} {
			parts(&w, v, wayParts)
		}
	}
	return w.Packed(nightMagic)
}

// DecodeNight reads a file EncodeNight wrote.
func DecodeNight(file []byte) ([]sky.Star, error) {
	r, err := packing.Open(file, nightMagic)
	if err != nil {
		return nil, err
	}
	all := make([]sky.Star, r.Count(r.Left()))
	for i := range all {
		all[i] = sky.Star{
			Name: r.Text(), Seen: readParts(r, magnitudeParts),
			Way: planets.Vec{X: readParts(r, wayParts), Y: readParts(r, wayParts), Z: readParts(r, wayParts)},
		}
	}
	if len(all) == 0 {
		r.Fail(errors.New("no star"))
	}
	return all, r.Done()
}
