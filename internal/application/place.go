package application

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"remarkablepro-common/domain/text"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/sky"
)

// Place is where the reader is, kept in the atlas's own settings alone (FR-163).
// In says where a city is. For a position entered it says whose clock is used and
// Country is empty. The zero one is none.
type Place struct {
	Name, In, Country, Zone string
	Lat, Long               float64
}

// Short names p in one line.
func (p Place) Short() string { return joined(p.Name, p.Country) }

func (p Place) spot() sky.Spot { return sky.Spot{Lat: p.Lat, Long: p.Long} }

// joined parts what there is of some words by commas.
func joined(words ...string) string {
	out := ""
	for _, w := range words {
		switch {
		case w == "":
		case out == "":
			out = w
		default:
			out += ", " + w
		}
	}
	return out
}

// PlacePage is the screen that asks where the reader is (FR-160, FR-166).
type PlacePage struct {
	Title, Typed string
	Rows         []PlaceRow
	// None is said when no city matches (FR-162) and Purpose, what the place is
	// for, while nothing is entered.
	None, Purpose string
	// Now says which place is set, empty for none.
	Now  string
	Note string
}

// PlaceRow is a city found.
type PlaceRow struct{ Name, In string }

const (
	placeTitle   = "Where are you?"
	placePurpose = "InkCosmos draws the sky over your place and tells when " + solTheSun + ", the Moon and the planets rise and set there. Enter the start of your town's name."
	placeNote    = "Your place stays on this tablet. Cities: GeoNames, CC BY 4.0."
	placeNow     = "Your place: %s"
	noCity       = "No city has a word starting with %s."

	// PositionLabel and ForgetLabel are the place screen's own buttons.
	PositionLabel = "Not listed? Enter latitude and longitude"
	ForgetLabel   = "Forget this place"

	notePlaceNotKept = "The place could not be saved: it is forgotten when InkCosmos closes."
	notePlaceStays   = "The place could not be removed from the tablet. Try again."
)

// NeedsPlace reports whether what is showing waits for a place (FR-166).
func (d *Desk) NeedsPlace() bool { return d.page.Subject == Sky && d.zone == nil }

// Places is the place screen with at most most cities found by typed.
func (d *Desk) Places(typed string, most int) PlacePage {
	p := PlacePage{Title: placeTitle, Typed: typed, Note: placeNote}
	if d.zone != nil {
		p.Now = fmt.Sprintf(placeNow, d.place.Short())
	}
	for _, c := range d.Cities.Find(typed, most) {
		p.Rows = append(p.Rows, PlaceRow{Name: c.Name, In: joined(c.Region, c.Country)})
	}
	switch {
	case strings.TrimSpace(typed) == "":
		p.Purpose = placePurpose
	case len(p.Rows) == 0:
		p.None = fmt.Sprintf(noCity, typed)
	}
	return p
}

// Settle makes the city in place i of those found by typed the reader's; it says
// so when that cannot be kept.
func (d *Desk) Settle(typed string, i int) string {
	c := d.Cities.Find(typed, i+1)[i]
	return d.settle(Place{Name: c.Name, In: joined(c.Region, c.Country), Country: c.Country, Zone: c.Zone, Lat: c.Lat, Long: c.Long}, notePlaceNotKept)
}

// Forget lets the reader's place go (FR-163).
func (d *Desk) Forget() string { return d.settle(Place{}, notePlaceStays) }

// settle makes p the place; it answers the note failed when that cannot be kept.
func (d *Desk) settle(p Place, failed string) string {
	d.place, d.zone = p, d.zoneOf(p)
	if d.save() != nil {
		return failed
	}
	return ""
}

// zoneOf is the clock at a place; nil for no place or a clock nobody knows.
func (d *Desk) zoneOf(p Place) *time.Location {
	if p.Zone == "" {
		return nil
	}
	zone, err := d.ports.Zone(p.Zone)
	if err != nil {
		// Which one is not said, since the log holds nothing of the place.
		d.ports.Log.Printf("the place's time zone is not one the atlas knows")
		return nil
	}
	return zone
}

const (
	positionTitle = "Enter latitude and longitude"
	positionHint  = "In degrees, as in 51.5 north and 0.1 west."
	positionHeld  = "Latitude up to 90 degrees, longitude up to 180."
	positionEmpty = "Enter a number for each."
	mostLat       = 90
	mostLong      = 180

	latDigits, longDigits = 7, 8 // 51.5074 and 179.9999
)

// side is what one of a position's numbers is called and the two ways it may be
// counted with their letters.
type side struct {
	name          string
	ways, letters [2]string
}

var sides = [2]side{
	{"Latitude", [2]string{"north", "south"}, [2]string{"N", "S"}},
	{"Longitude", [2]string{"east", "west"}, [2]string{"E", "W"}},
}

func sideName(i int, other bool) string { return sides[i].name + ", degrees " + sides[i].way(other) }

// AskPosition is the pad for a position, north and east to begin with (FR-161).
func AskPosition() Pad {
	return Pad{
		Title: positionTitle, Hint: positionHint, Held: positionHeld, Position: true,
		Fields: []Field{{Name: sideName(0, false), most: latDigits}, {Name: sideName(1, false), most: longDigits}},
	}
}

// Turned is p with the number in place i counted the other way.
func (p Pad) Turned(i int) Pad {
	p = p.with(p.Fields[p.At].Digits)
	f := &p.Fields[i]
	f.Other = !f.Other
	f.Name = sideName(i, f.Other)
	return p
}

// Instead is what the key says that counts the number in place i the other way.
func (p Pad) Instead(i int) string {
	way := sides[i].way(!p.Fields[i].Other)
	return text.Capital(way) + " instead"
}

func (s side) way(other bool) string {
	if other {
		return s.ways[1]
	}
	return s.ways[0]
}

// EnterPosition makes the position entered the reader's place with the clock of
// the nearest city; false with the reason on the pad, which keeps what was entered,
// when it cannot be or cannot be kept (FR-161, FR-162).
func (d *Desk) EnterPosition(p Pad) (Pad, bool) {
	var at [2]float64
	name := make([]string, len(at))
	for i, f := range p.Fields {
		v, err := strconv.ParseFloat(f.Digits, 64)
		if err != nil {
			p.Note = positionEmpty
			return p, false
		}
		at[i] = v
		letter := sides[i].letters[0]
		if f.Other {
			at[i], letter = -v, sides[i].letters[1]
		}
		name[i] = strconv.FormatFloat(v, 'f', -1, 64) + "° " + letter
	}
	if math.Abs(at[0]) > mostLat || math.Abs(at[1]) > mostLong {
		p.Note = positionHeld
		return p, false
	}
	near := d.Cities.Nearest(at[0], at[1])
	p.Note = d.settle(Place{Name: joined(name...), In: clockIn(near), Zone: near.Zone, Lat: at[0], Long: at[1]}, notePlaceNotKept)
	return p, p.Note == ""
}

func clockIn(c cities.City) string { return "Time as in " + joined(c.Name, c.Country) }
