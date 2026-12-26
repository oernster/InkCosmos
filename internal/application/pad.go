package application

import (
	"slices"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/planets"
)

// Pad is the number pad for a time or a date: the fields asked for with the
// digits typed so far, the one being typed in and what is wrong with the last
// one entered.
type Pad struct {
	Title  string
	Fields []Field
	At     int
	Hint   string
	// Held says from when to when the atlas runs (FR-052).
	Held string
	Note string
	// Second says that the time entered is compared with the one showing and
	// Position that a latitude and a longitude are asked for.
	Second, Position bool
}

// Field is one number asked for. Name is empty when there is only one; Other says
// that it is counted to the south or to the west.
type Field struct {
	Name, Digits string
	Other        bool
	most         int
}

// Lengths of the longest numbers taken: 13.7871 billion years; a day or a
// month; a year.
const (
	timeDigits = 7
	dayDigits  = 2
	yearDigits = 4

	dateFields = 3
)

// Point is the key that parts a whole number from its fraction.
const Point = "."

// Units are what a time can be entered in, by the names on their keys.
var Units = []struct {
	Name  string
	Years float64
}{{"years", 1}, {"thousand", thousand}, {"million", million}, {"billion", billion}}

// AskTime and AskDate are the pads as they open; second asks for the time to
// compare with.
func AskTime(second bool) Pad {
	p := Pad{Title: timeTitle, Hint: timeHint, Second: second, Fields: []Field{{most: timeDigits}}}
	if second {
		p.Title = compareTimeTitle
	}
	return p
}

func AskDate(second bool) Pad {
	p := Pad{Title: dateTitle, Hint: dateHint, Second: second, Fields: []Field{{Name: "Day", most: dayDigits}, {Name: "Month", most: dayDigits}, {Name: "Year", most: yearDigits}}}
	if second {
		p.Title = compareDateTitle
	}
	return p
}

// AskMoment is the pad for a date with a time of day.
func AskMoment() Pad {
	p := AskDate(false)
	p.Title, p.Hint = momentTitle, momentHint
	p.Fields = append(p.Fields, Field{Name: "Hour", most: dayDigits}, Field{Name: "Minute", most: dayDigits})
	return p
}

// Ask is the pad of the subject showing, of dates for the Solar System, the sky and
// the eclipses and of times else, saying what may be entered.
func (d *Desk) Ask(second bool) (p Pad) {
	switch d.page.Subject {
	case Solar, Sky:
		p = AskDate(second)
		if d.page.Subject == Sky && !d.page.Sky.Rising {
			p = AskMoment()
		}
		p.Held = heldDates
		return p
	case Eclipses:
		p = AskDate(second)
		p.Held = d.heldEclipses()
		return p
	}
	p = AskTime(second)
	p.Held = heldTimes(d.Model.Now())
	return p
}

// Dates reports whether p asks for a date.
func (p Pad) Dates() bool { return len(p.Fields) > 1 && !p.Position }

// Timed reports whether it asks for the time of day as well.
func (p Pad) Timed() bool { return len(p.Fields) > dateFields }

// with is p with the digits of the field being typed in changed.
func (p Pad) with(digits string) Pad {
	p.Fields = slices.Clone(p.Fields)
	p.Fields[p.At].Digits = digits
	p.Note = ""
	return p
}

// Typed is p with a digit more: a full field takes no more and leads on to the
// next. A number has one point at most.
func (p Pad) Typed(digit string) Pad {
	f := p.Fields[p.At]
	if len(f.Digits) >= f.most || digit == Point && strings.Contains(f.Digits, Point) {
		return p
	}
	p = p.with(f.Digits + digit)
	if len(p.Fields[p.At].Digits) == f.most && p.At < len(p.Fields)-1 {
		p.At++
	}
	return p
}

// Deleted is p without its last digit, whichever field that is in.
func (p Pad) Deleted() Pad {
	if p.Fields[p.At].Digits == "" && p.At > 0 {
		p.At--
	}
	if d := p.Fields[p.At].Digits; d != "" {
		return p.with(d[:len(d)-1])
	}
	return p
}

// In is p typing in the field in place i.
func (p Pad) In(i int) Pad {
	p.At = i
	return p
}

// refused is p, emptied, saying why.
func (p Pad) refused(note string) Pad {
	p.Fields, p.At = slices.Clone(p.Fields), 0
	for i := range p.Fields {
		p.Fields[i].Digits = ""
	}
	p.Note = note
	return p
}

// EnterTime does what the pad asks with its number in a unit (FR-027, FR-029).
// It is false, with the reason on the pad, when it cannot (FR-028).
func (d *Desk) EnterTime(p Pad, unit int) (Pad, bool) {
	number, _ := strconv.ParseFloat(p.Fields[0].Digits, 64) // no digits is 0, which is not held
	years := number * Units[unit].Years
	h := &d.page.History
	switch {
	case !d.Model.Holds(years):
		return p.refused(heldTimes(d.Model.Now())), false
	case !p.Second:
		h.Time = years
	case years == h.Time:
		return p.refused(d.named(years) + alreadyShowing), false
	default:
		h.Also = years
	}
	return p, true
}

// EnterDate does what the pad asks with its date (FR-045, FR-047); false with
// the reason on the pad when it cannot (FR-046).
func (d *Desk) EnterDate(p Pad) (Pad, bool) {
	return d.enterDate(p, planets.Date{Day: p.number(0), Month: p.number(1), Year: p.number(2)})
}

// number is what is typed in the field in place i: 0, which is no day, month or
// year, for nothing.
func (p Pad) number(i int) int {
	n, _ := strconv.Atoi(p.Fields[i].Digits)
	return n
}

// EnterToday answers the pad with today; for the sky, with the clock's own moment.
func (d *Desk) EnterToday(p Pad) (Pad, bool) {
	if d.page.Subject == Sky {
		d.page.Sky.Minute = 0
		return p, true
	}
	return d.enterDate(p, d.Today())
}

func (d *Desk) enterDate(p Pad, date planets.Date) (Pad, bool) {
	switch d.page.Subject {
	case Eclipses:
		return d.enterEclipses(p, date)
	case Sky:
		return d.enterSky(p, date)
	}
	s := &d.page.Solar
	switch {
	case !date.Real():
		return p.refused(notADate), false
	case !date.Held():
		return p.refused(heldDates), false
	case !p.Second:
		s.Date = date
	case date == s.Date:
		return p.refused(dayOf(date) + alreadyShowing), false
	default:
		s.Also = date
	}
	return p, true
}
