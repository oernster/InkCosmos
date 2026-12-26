package sources

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/exoplanets"
)

// TableAddress asks the NASA Exoplanet Archive for its composite table: one row
// for each planet, with the columns the atlas shows.
const TableAddress = "https://exoplanetarchive.ipac.caltech.edu/TAP/sync?query=select+" +
	"pl_name,hostname,disc_year,discoverymethod,pl_controv_flag,pl_orbper,pl_orbpererr1,pl_orbpererr2,pl_orbperlim,pl_orbsmax," +
	"pl_rade,pl_radeerr1,pl_radeerr2,pl_radelim,pl_rade_reflink,pl_bmasse,pl_bmasseerr1,pl_bmasseerr2,pl_bmasselim,pl_bmassprov," +
	"sy_dist,sy_disterr1,sy_disterr2+from+pscomppars+order+by+pl_name&format=csv"

// ways are the catalogue's names for how planets are found that the charts give
// a colour of their own; every other is told together.
var ways = map[string]exoplanets.Way{
	"Transit": exoplanets.Transit, "Radial Velocity": exoplanets.RadialVelocity,
	"Microlensing": exoplanets.Microlensing, "Imaging": exoplanets.Imaging,
}

// bases are what the catalogue says a mass is.
var bases = map[string]exoplanets.Basis{
	"": exoplanets.Measured, "Mass": exoplanets.Measured, "Msin(i)/sin(i)": exoplanets.Measured,
	"Msini": exoplanets.Least, "M-R relationship": exoplanets.Estimated,
}

// workedOut marks a width the catalogue worked out itself.
const workedOut = "CALCULATED_VALUE"

// row is a line of the table by its columns' names; the first fault stays.
type row struct {
	at     map[string]int
	fields []string
	err    error
}

func (r *row) text(name string) string {
	i, ok := r.at[name]
	if !ok {
		r.fault(name, "no such column")
		return ""
	}
	return strings.TrimSpace(r.fields[i])
}

func (r *row) fault(name, what string) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: %s of %q: %s", ErrSource, name, r.fields[0], what)
	}
}

// number is a figure of the table; 0 for one left empty.
func (r *row) number(name string) float64 {
	s := r.text(name)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		r.fault(name, s)
	}
	return v
}

// measure is a figure with its range of error and its limit, if the table has
// a column for that.
func (r *row) measure(name string, limited bool) exoplanets.Measure {
	if r.text(name) == "" {
		return exoplanets.Measure{}
	}
	m := exoplanets.Measure{Known: true, Value: r.number(name), Up: r.number(name + "err1"), Down: math.Abs(r.number(name + "err2"))}
	if m.Value <= 0 || m.Up < 0 {
		r.fault(name, "a figure below 0")
	}
	if !limited {
		return m
	}
	switch lim := r.number(name + "lim"); lim {
	case 0:
	case 1:
		m.Bound = exoplanets.AtMost
	case -1:
		m.Bound = exoplanets.AtLeast
	default:
		r.fault(name+"lim", "no limit the atlas knows")
	}
	return m
}

// rows are the lines of a table under its first, which names the columns.
func rows(file []byte) ([]*row, error) {
	lines, err := csv.NewReader(bytes.NewReader(file)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("%w: nothing in the table", ErrSource)
	}
	at := map[string]int{}
	for i, name := range lines[0] {
		at[name] = i
	}
	var out []*row
	for _, l := range lines[1:] {
		out = append(out, &row{at: at, fields: l})
	}
	return out, nil
}

// ReadTable reads the archive's table.
func ReadTable(file []byte) ([]exoplanets.Planet, error) {
	lines, err := rows(file)
	if err != nil {
		return nil, err
	}
	out := make([]exoplanets.Planet, 0, len(lines))
	for _, r := range lines {
		p, err := planet(r)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func planet(r *row) (exoplanets.Planet, error) {
	p := exoplanets.Planet{
		Name: r.text("pl_name"), Star: r.text("hostname"), Year: int(r.number("disc_year")), Method: r.text("discoverymethod"),
		Disputed: r.number("pl_controv_flag") != 0, Orbit: r.number("pl_orbsmax"),
		Width: r.measure("pl_rade", true), Mass: r.measure("pl_bmasse", true),
		Period: r.measure("pl_orbper", true), Distance: r.measure("sy_dist", false),
	}
	if p.Name == "" || p.Star == "" || p.Year == 0 || p.Method == "" {
		r.fault("name, star, year or method", "missing")
	}
	way, ok := ways[p.Method]
	if !ok {
		way = exoplanets.Other
	}
	p.Way = way
	if p.MassFrom, ok = bases[r.text("pl_bmassprov")]; !ok {
		r.fault("pl_bmassprov", "a kind of mass the atlas does not know")
	}
	if strings.Contains(r.text("pl_rade_reflink"), workedOut) {
		p.WidthFrom = exoplanets.Estimated
	}
	return p, r.err
}
