package application

import (
	"fmt"
	"strings"
	"time"

	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// startOf is when a date starts by a clock, which is not at midnight where the
// clocks are put on then.
func startOf(d planets.Date, zone *time.Location) time.Time {
	const step = 30 * time.Minute // no clock is put on by less
	t := onDate(time.Date(1, 1, 1, 0, 0, 0, 0, zone), d)
	for dateAt(t).Days() < d.Days() {
		t = t.Add(step)
	}
	return t
}

// dayAt is when t's day starts by its clock and how many days long it is: not
// quite one where the clocks change.
func dayAt(t time.Time) (start time.Time, length float64) {
	today := dateAt(t)
	start = startOf(today, t.Location())
	return start, daysOf(startOf(today.Moved(planets.Day, 1), t.Location())) - daysOf(start)
}

// Twice parts two times of one day.
const Twice = ", "

func (d *Desk) skyRow(b sky.Body, t time.Time) SkyRow {
	start, length := dayAt(t)
	day := sky.DayOf(d.System, d.place.spot(), b, daysOf(start), length)
	row := SkyRow{Body: b, Name: b.String(), Up: day.Up}
	if len(day.Rises)+len(day.Sets) == 0 {
		row.Always = downAllDay
		if len(day.Up) > 0 {
			row.Always = upAllDay
		}
		return row
	}
	// A planet rises about four minutes earlier each day, so on one day of the
	// year it does so twice.
	at := func(of []float64) string {
		if len(of) == 0 {
			return notToday
		}
		var out []string
		for _, along := range of {
			in := time.Duration(along * length * hoursPerDay * float64(time.Hour))
			out = append(out, start.Add(in).Round(time.Minute).Format(clockFace))
		}
		return strings.Join(out, Twice)
	}
	row.Rises, row.Sets = at(day.Rises), at(day.Sets)
	return row
}

// rising fills in the page of rising and setting.
func (d *Desk) rising(p *SkyPage, t time.Time) {
	for b := range sky.Bodies {
		p.Rows = append(p.Rows, d.skyRow(b, t))
	}
	from := 0.0
	for _, up := range p.Rows[sky.Sun].Up {
		if up.From > from {
			p.Night = append(p.Night, sky.Span{From: from, To: up.From})
		}
		from = up.To
	}
	if from < 1 {
		p.Night = append(p.Night, sky.Span{From: from, To: 1})
	}
	const apart = 6
	start, length := dayAt(t)
	y, m, day := t.Date()
	for hour := 0; hour <= hoursPerDay; hour += apart {
		at := time.Date(y, m, day, hour, 0, 0, 0, t.Location())
		along := (daysOf(at) - daysOf(start)) / length
		p.Hours = append(p.Hours, SkyHour{Along: min(1, max(0, along)), Name: fmt.Sprintf("%02d:00", hour)})
	}
}
