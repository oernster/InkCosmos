package sources

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/stars"
)

// Neighbours is what the star catalogue is given beside its own lines (FR-106,
// FR-107): the names readers know some stars by, the main stars of companions it
// lists alone, the neighbours it lacks and the lines that are wrong, by their
// number in Hipparcos's list.
type Neighbours struct {
	From               string
	Familiar, Together map[string]string
	Added              []Neighbour
	LeftOut            []struct{ Hipparcos, Why string }
}

// Neighbour is a star the catalogue lacks. It stands by its right ascension and
// declination, each in three parts, with its light years; one With another stands
// where that does. Seen and Absolute are its magnitudes to the eye, 0 where none
// are listed.
type Neighbour struct {
	Name, Type, With     string
	Right, Up            string
	Away, Seen, Absolute float64
}

// ReadNeighbours reads the list of them.
func ReadNeighbours(raw []byte) (n Neighbours, err error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&n); err != nil {
		return n, fmt.Errorf("%w: %w", ErrSource, err)
	}
	return n, nil
}

// leaves reports whether a line of the catalogue is left out.
func (n Neighbours) leaves(hipparcos string) bool {
	return slices.ContainsFunc(n.LeftOut, func(l struct{ Hipparcos, Why string }) bool { return l.Hipparcos == hipparcos })
}

// absoluteSol is Sol's magnitude at the distance absolute ones are told for.
const absoluteSol = 4.85

// given is the stars with the neighbours they lacked and the names and main stars
// told of.
func (n Neighbours) given(all []stars.Star) ([]stars.Star, error) {
	at := map[string]int{}
	for i, s := range all {
		at[s.Name] = i
	}
	for _, a := range n.Added {
		if _, listed := at[a.Name]; listed {
			return nil, fmt.Errorf("%w: %s is listed already", ErrSource, a.Name)
		}
		s := stars.Star{Name: a.Name, Type: a.Type, Away: a.Away, Seen: a.Seen}
		if a.Absolute != 0 {
			const step = 0.4 // of a power of ten of light to a magnitude
			s.Light = math.Pow(10, step*(absoluteSol-a.Absolute))
		}
		if a.With != "" {
			i, listed := at[a.With]
			if !listed {
				return nil, fmt.Errorf("%w: no star %s for %s", ErrSource, a.With, a.Name)
			}
			s.Main, s.Away, s.Motion = a.With, all[i].Away, all[i].Motion
		} else {
			way, err := direction(a.Right, a.Up)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", a.Name, err)
			}
			for i, v := range turned(way) {
				s.At[i] = v * a.Away
			}
		}
		at[a.Name] = len(all)
		all = append(all, s)
	}
	for _, told := range []struct {
		of  map[string]string
		put func(*stars.Star, string)
	}{
		{n.Familiar, func(s *stars.Star, name string) { s.Familiar = name }},
		{n.Together, func(s *stars.Star, name string) { s.Main = name }},
	} {
		for name, value := range told.of {
			i, listed := at[name]
			if !listed {
				return nil, fmt.Errorf("%w: no star %s", ErrSource, name)
			}
			told.put(&all[i], value)
		}
	}
	return all, nil
}

// direction is the way to a right ascension and a declination on the axes of the
// Earth's equator.
func direction(right, up string) (way [3]float64, err error) {
	hours, err := inParts(right)
	if err != nil {
		return way, err
	}
	degrees, err := inParts(up)
	if err != nil {
		return way, err
	}
	const half, halfDay = 180, 12
	sinUp, cosUp := math.Sincos(degrees * math.Pi / half)
	sin, cos := math.Sincos(hours * math.Pi / halfDay)
	return [3]float64{cosUp * cos, cosUp * sin, sinUp}, nil
}

// inParts reads a figure in whole parts, sixtieths and sixtieths of those.
func inParts(of string) (v float64, err error) {
	const parts, each = 3, 60
	fields := strings.Fields(strings.TrimLeft(of, "+-"))
	if len(fields) != parts {
		return 0, fmt.Errorf("%w: %q is not in three parts", ErrSource, of)
	}
	size := 1.0
	for _, f := range fields {
		part, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %w", ErrSource, err)
		}
		v += part * size
		size /= each
	}
	if strings.HasPrefix(of, "-") {
		v = -v
	}
	return v, nil
}
