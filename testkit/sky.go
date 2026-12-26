package testkit

import (
	"math"
	"math/rand/v2"
	"strings"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// The made-up cities that tests look at by name: Brook is the largest, on the line
// of Greenwich, Northend is where the Sun does not set in June and Springs is
// where the clocks are put on at midnight.
const (
	Brook    = "Bröök"
	Northend = "Northend"
	Springs  = "Springs"
)

// Towns are the made-up cities, the most people first: more start with "br" than a
// page holds. Their clocks are real ones.
func Towns() []cities.City {
	const more = 12
	all := []cities.City{
		{Name: Brook, Plain: "brook", Region: "Overthere", Country: "Farlands", Zone: "Europe/London", Lat: 51.5, People: 900000},
		{Name: "Brook", Plain: "brook", Region: "Elsewhere", Country: "Nearlands", Zone: "America/New_York", Lat: 40, Long: -75, People: 5000},
		{Name: Northend, Plain: "northend", Country: "Farlands", Zone: "Europe/Oslo", Lat: 69.6, Long: 19, People: 70000},
		{Name: Springs, Plain: "springs", Region: "Down", Country: "Nearlands", Zone: "America/Sao_Paulo", Lat: -23.5, Long: -46.6, People: 6000},
	}
	for i := range more {
		name := "Bridge " + strings.Repeat("i", i+1)
		all = append(all, cities.City{Name: name, Plain: strings.ToLower(name), Region: "Overthere", Country: "Farlands", Zone: "Europe/London", Lat: 52, Long: 1, People: 6000 - i})
	}
	return all
}

// Night are made-up stars all over the sky, the brightest first, with a name for
// the first few.
func Night() []sky.Star {
	const (
		all, named    = 200, 8
		first, faints = -1.4, 5.3 // the brightest and how much fainter the last is
		seed          = 7
	)
	random := rand.New(rand.NewPCG(seed, seed))
	out := make([]sky.Star, all)
	for i := range out {
		z := 2*random.Float64() - 1
		sin, cos := math.Sincos(2 * math.Pi * random.Float64())
		flat := math.Sqrt(1 - z*z)
		out[i] = sky.Star{Seen: first + faints*float64(i)/all, Way: planets.Vec{X: flat * cos, Y: flat * sin, Z: z}}
		if i < named {
			out[i].Name = "Glimmer " + string(rune('A'+i))
		}
	}
	return out
}
