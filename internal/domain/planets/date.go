// Package planets is the Solar System on a date: the calendar the atlas holds,
// where each planet is and the line of its orbit.
package planets

import "time"

// The years the positions are built in for (FR-046).
const (
	FirstYear = 1900
	LastYear  = 2100
)

// Date is a day of the Gregorian calendar.
type Date struct{ Year, Month, Day int }

const dayLength = 24 * time.Hour

func (d Date) time() time.Time {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
}

// DateOf is the day t falls on in universal time.
func DateOf(t time.Time) Date {
	y, m, d := t.UTC().Date()
	return Date{y, int(m), d}
}

// First and Last are the days at either end of those held.
var First, Last = Date{FirstYear, 1, 1}, Date{LastYear, months, 31}

// Real reports whether d is in the calendar; Held whether the positions reach
// it too.
func (d Date) Real() bool { return DateOf(d.time()) == d }

func (d Date) Held() bool { return d.Real() && d.Year >= FirstYear && d.Year <= LastYear }

// Days are those from the first day held to d.
func (d Date) Days() float64 {
	return float64(d.time().Sub(First.time()) / dayLength)
}

// Step is how far an arrow moves the date (FR-044).
type Step int

const (
	Day Step = iota
	Month
	Year
	Steps
)

const months = 12

// Moved is d moved n steps. A day the month reached has not is its last one.
func (d Date) Moved(s Step, n int) Date {
	switch s {
	case Day:
		return DateOf(d.time().AddDate(0, 0, n))
	case Year:
		n *= months
	}
	all := d.Year*months + d.Month - 1 + n
	return Date{all / months, all%months + 1, d.Day}.inMonth()
}

// In is the same day and month of a year.
func (d Date) In(year int) Date { return Date{year, d.Month, d.Day}.inMonth() }

// inMonth is d with its day brought back to its month's last if it is past it.
func (d Date) inMonth() Date {
	last := DateOf(Date{d.Year, d.Month + 1, 0}.time()).Day
	d.Day = min(d.Day, last)
	return d
}

// Along is where a year's day stands between the first day held and the last,
// 0 to 1; YearAlong is the year there.
func (d Date) Along() float64 { return d.Days() / lastDay() }

func YearAlong(along float64) int {
	return DateOf(First.time().Add(time.Duration(min(max(0, along), 1)*lastDay()) * dayLength)).Year
}

func lastDay() float64 { return Last.Days() }
