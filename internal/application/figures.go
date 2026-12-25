package application

import (
	"math"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/planets"
)

// NotKnown stands where a source has no figure (FR-005).
const NotKnown = "not known"

// How many figures are written: Most anywhere (FR-026), few where a number is
// followed by a word such as million.
const (
	most = 4
	few  = 3
)

// The numbers written as words.
const (
	thousand = 1e3
	million  = 1e6
	billion  = 1e9
)

// rounded is v to so many figures.
func rounded(v float64, figures int) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'g', figures, 64), 64) // its own words are always a number
	return r
}

// figure writes v to so many figures, its thousands parted by commas.
func figure(v float64, figures int) string {
	whole, part, _ := strings.Cut(strconv.FormatFloat(rounded(v, figures), 'f', -1, 64), ".")
	if part != "" {
		return grouped(whole) + "." + part
	}
	return grouped(whole)
}

// grouped parts the thousands of a whole number written in digits.
func grouped(digits string) string {
	const group = 3
	for i := len(digits) - group; i > 0; i -= group {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

// Count writes a whole number in full.
func Count(n int) string { return grouped(strconv.Itoa(n)) }

// large writes v with the word million or billion once it is that large.
func large(v float64, figures int) string {
	switch r := rounded(v, figures); {
	case r >= billion:
		return figure(v/billion, figures) + " billion"
	case r >= million:
		return figure(v/million, figures) + " million"
	}
	return figure(v, most)
}

// of writes a number with the name of what it counts, one of which has no s.
func of(number, name string) string {
	if number == "1" {
		return number + " " + name
	}
	return number + " " + name + "s"
}

const (
	hoursPerDay = 24
	daysPerYear = 365.25
)

// age writes a time after the Big Bang.
func age(years float64) string {
	if years < 1 {
		// Three days are told in hours still.
		const longest = 72
		if hours := years / cosmos.Hour; hours < longest {
			return of(figure(hours, few), "hour")
		}
		return of(figure(years*daysPerYear, few), "day")
	}
	return of(large(years, most), "year")
}

// sizeOf writes a size beside today's: a part of one while it is small.
func sizeOf(size float64) string {
	const part = 0.1
	if size < part {
		return "1/" + large(1/size, few)
	}
	return figure(size, few)
}

// kilometres writes a distance.
func kilometres(km float64) string { return large(km, few) + " km" }

const secondsPerMinute, minutesPerHour = 60, 60

// taking writes how long light takes.
func taking(seconds float64) string {
	unit, v := "minutes", seconds/secondsPerMinute
	if v >= minutesPerHour+minutesPerHour {
		unit, v = "hours", v/minutesPerHour
	}
	return strconv.FormatFloat(v, 'f', 1, 64) + " " + unit
}

// monthNames are written whole; the first three letters where room is short.
var monthNames = []string{
	"January", "February", "March", "April", "May", "June", "July",
	"August", "September", "October", "November", "December",
}

func dayOf(d planets.Date) string {
	return strconv.Itoa(d.Day) + " " + monthNames[d.Month-1] + " " + strconv.Itoa(d.Year)
}

func shortDay(d planets.Date) string {
	const letters = 3
	return strconv.Itoa(d.Day) + " " + monthNames[d.Month-1][:letters] + " " + strconv.Itoa(d.Year)
}

// closely stands for a range too narrow for the figures written.
const closely = "known more closely than this"

// measured writes m by what it is counted in: a limit says so and nothing is
// "not known". Its range, empty when none is given, follows apart.
func measured(m exoplanets.Measure, in func(float64) string) (value, between string) {
	if !m.Known {
		return NotKnown, ""
	}
	value = in(m.Value)
	switch m.Bound {
	case exoplanets.AtMost:
		return "under " + value, ""
	case exoplanets.AtLeast:
		return "over " + value, ""
	}
	if m.Up > 0 || m.Down > 0 {
		least, greatest := in(math.Max(0, m.Value-m.Down)), in(m.Value+m.Up)
		if least == greatest {
			return value, closely
		}
		between = "between " + least + " and " + greatest
	}
	return value, between
}

// inEarths, inTurns and inLightYears are what a planet's figures are counted
// in: the Earth's own, the time of one turn round its star and light years.
func inEarths(v float64) string { return figure(v, most) + " × Earth" }

func inTurns(days float64) string {
	// From three of the Earth's years on a turn is told in years.
	const longest = 3
	switch {
	case days < 1:
		return of(figure(days*hoursPerDay, few), "hour")
	case days < longest*daysPerYear:
		return of(figure(days, most), "day")
	}
	return of(large(days/daysPerYear, few), "year")
}

func inLightYears(parsecs float64) string {
	return of(figure(parsecs*exoplanets.LightYears, most), "light year")
}
