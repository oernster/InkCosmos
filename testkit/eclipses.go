package testkit

import (
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/planets"
)

// Shadows are the made-up eclipses: two before Now, of which one is of each body,
// then one of most kinds.
func Shadows() []eclipses.Eclipse {
	const minute, hour = 60, 3600
	on := func(day, month, year int) planets.Date { return planets.Date{Year: year, Month: month, Day: day} }
	return []eclipses.Eclipse{
		{Body: eclipses.Sun, Kind: eclipses.Total, Date: on(10, 1, 2027), Second: 10*hour + 6*minute + 40, Gamma: 0.1, Size: 1.05, Longest: 2*minute + 5, Seen: "Farlands, northern Nearlands", Best: "Nearlands", Told: true},
		{Body: eclipses.Sun, Kind: eclipses.Partial, Date: on(1, 3, 2020), Second: 7 * hour, Gamma: 1.2, Size: 0.5, Seen: "Farlands"},
		{Body: eclipses.Moon, Kind: eclipses.Penumbral, Date: on(10, 12, 2026), Second: 3 * hour, Gamma: 1.4, Size: -0.2, Outer: 0.8, Outside: 3 * hour, Seen: "Farlands", Told: true},
		{Body: eclipses.Moon, Kind: eclipses.Total, Date: on(24, 1, 2027), Second: 5 * hour, Gamma: -0.2, Size: 1.5, Outer: 2.5, Outside: 5 * hour, Inside: 3*hour + 20*minute, Whole: hour, Told: true},
		{Body: eclipses.Moon, Kind: eclipses.Partial, Date: on(5, 7, 2027), Second: 6 * hour, Gamma: 0.8, Size: 0.25, Outer: 1.3, Outside: 4 * hour, Inside: 25 * minute, Seen: "Nearlands"},
		{Body: eclipses.Sun, Kind: eclipses.Annular, Date: on(20, 7, 2027), Second: 24*hour - 10, Gamma: 0.3, Size: 0.95, Longest: 45, Seen: "Nearlands", Best: "Farlands"},
	}
}
