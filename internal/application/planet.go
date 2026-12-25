package application

import (
	"strconv"
	"strings"

	"inkcosmos/internal/domain/exoplanets"
)

// Card is what is known of one planet of another star (FR-064).
type Card struct {
	Name string
	// Disputed says so in words, empty for a planet that is not (FR-065).
	Disputed string
	Facts    []Fact
	// Orbits are those of its star's planets that are known, the innermost
	// first, as parts of the widest; Note says what the drawing leaves out.
	Orbits []Orbit
	Star   string
	Note   string
	// Year is the one its list is of.
	Year int
}

// Orbit is a circle round a star.
type Orbit struct {
	Name   string
	Size   float64
	Chosen bool
}

// Look opens a planet's card, with the list behind it that of its year; Leave
// goes back to the list.
func (d *Desk) Look(i int) {
	p, e := d.Catalogue.Planets[i], &d.page.Exoplanets
	if e.Year != p.Year {
		e.Year, e.From = p.Year, 0
	}
	e.Planet = p.Name
	d.went()
}

func (d *Desk) Leave() {
	d.page.Exoplanets.Planet = ""
	d.went()
}

// Looking is the card open; false when there is none.
func (d *Desk) Looking() (Card, bool) {
	i, ok := d.Catalogue.Named(d.page.Exoplanets.Planet)
	if !ok {
		return Card{}, false
	}
	p := d.Catalogue.Planets[i]
	c := Card{Name: p.Name, Star: p.Star, Year: d.page.Exoplanets.Year, Facts: factsOf(p)}
	if p.Disputed {
		c.Disputed = "This planet is disputed: some astronomers doubt that it is there."
	}
	c.Orbits, c.Note = d.orbits(i)
	return c, true
}

// The words beneath a figure that is not measured itself.
var bases = [exoplanets.Bases]struct{ width, mass string }{
	exoplanets.Least:     {"", "at least; it may be more"},
	exoplanets.Estimated: {"estimated from its mass", "estimated from its width"},
}

func factsOf(p exoplanets.Planet) []Fact {
	fact := func(name string, m exoplanets.Measure, in func(float64) string, basis string) Fact {
		f := Fact{Name: name}
		f.Value, f.Under = measured(m, in)
		if m.Known && basis != "" {
			f.Under = strings.TrimPrefix(f.Under+"; "+basis, "; ")
		}
		return f
	}
	return []Fact{
		{Name: "Star", Value: p.Star},
		fact("Width", p.Width, inEarths, bases[p.WidthFrom].width),
		fact("Mass", p.Mass, inEarths, bases[p.MassFrom].mass),
		fact("Its year", p.Period, inTurns, ""),
		fact("Distance", p.Distance, inLightYears, ""),
		{Name: "Found in", Value: strconv.Itoa(p.Year), Under: "by " + strings.ToLower(p.Method)},
	}
}

// orbits are those of the planets of a planet's star.
func (d *Desk) orbits(of int) (out []Orbit, note string) {
	all := d.Catalogue.System(of)
	widest, without := 0.0, 0
	for _, i := range all {
		widest = max(widest, d.Catalogue.Planets[i].Orbit)
	}
	for _, i := range all {
		p := d.Catalogue.Planets[i]
		if p.Orbit == 0 {
			without++
			continue
		}
		// Planets are named by what follows their star's name, if anything does.
		name := strings.TrimSpace(strings.TrimPrefix(p.Name, p.Star))
		out = append(out, Orbit{Name: name, Size: p.Orbit / widest, Chosen: i == of})
	}
	note = "Orbits to scale, drawn as circles; where the planets are on them is " + NotKnown + "."
	switch {
	case len(out) == 0:
		note = "The size of its orbit is " + NotKnown + "."
	case without > 0:
		note += " Orbits of a size " + NotKnown + ": " + Count(without) + "."
	}
	return out, note
}
