package application

import (
	"strconv"
	"strings"

	"inkcosmos/internal/domain/cosmos"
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
