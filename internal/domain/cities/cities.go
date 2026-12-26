// Package cities is where a place on the Earth is found by its name: the cities
// of the world with their regions, countries and time zones.
package cities

import (
	"math"
	"strings"
)

// City is a place on the Earth: Plain is its name as a search reads it, in lower
// case without accents; Zone is the name of its time zone.
type City struct {
	Name, Plain, Region, Country, Zone string
	Lat, Long                          float64 // degrees, north and east of 0
	People                             int
}

// Atlas is every city, those of the most people first.
type Atlas struct{ all []City }

// New is an atlas of cities in the order of their people.
func New(all []City) *Atlas { return &Atlas{all} }

// Len is how many there are.
func (a *Atlas) Len() int { return len(a.all) }

// All are the cities, which are not to be changed.
func (a *Atlas) All() []City { return a.all }

// Zones are the names of the time zones there are.
func (a *Atlas) Zones() map[string]bool {
	out := map[string]bool{}
	for _, c := range a.all {
		out[c.Zone] = true
	}
	return out
}

// Find is at most most cities with a word starting with typed: those whose name
// starts with it first, the most people first within that (FR-160). Nothing typed
// finds none.
func (a *Atlas) Find(typed string, most int) []City {
	typed = strings.Join(strings.Fields(strings.ToLower(typed)), " ")
	if typed == "" {
		return nil
	}
	var first, then []City
	for _, c := range a.all {
		switch {
		case strings.HasPrefix(c.Plain, typed):
			if first = append(first, c); len(first) == most {
				return first
			}
		case len(then) < most && strings.Contains(c.Plain, " "+typed):
			then = append(then, c)
		}
	}
	return append(first, then[:min(len(then), most-len(first))]...)
}

// Nearest is the city closest to a position (FR-161).
func (a *Atlas) Nearest(lat, long float64) City {
	at, best, least := upright(lat, long), 0, math.Inf(1)
	for i, c := range a.all {
		o := upright(c.Lat, c.Long)
		off := 0.0
		for axis := range at {
			off += (at[axis] - o[axis]) * (at[axis] - o[axis])
		}
		if off < least {
			best, least = i, off
		}
	}
	return a.all[best]
}

// upright is the way straight up from a position.
func upright(lat, long float64) [3]float64 {
	const degree = math.Pi / 180
	sinLat, cosLat := math.Sincos(lat * degree)
	sinLong, cosLong := math.Sincos(long * degree)
	return [3]float64{cosLat * cosLong, cosLat * sinLong, sinLat}
}
