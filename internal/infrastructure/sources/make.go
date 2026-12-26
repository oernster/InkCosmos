package sources

import (
	"errors"
	"fmt"

	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/infrastructure/packed"
)

// ErrFar is a planet kept too far from where its source has it.
var ErrFar = errors.New("a planet is kept too far from its source")

const (
	// furthest is how far a planet may be kept from where its source has it
	// (NFR-ACCURATE-001), in kilometres.
	furthest = 100
	// each is how many places of each planet the test of the packed positions
	// has to go by.
	each = 200
)

// Positions are the planets' places and the Moon's fitted from an ephemeris with
// how far each strays from it at worst, in kilometres, the Moon's last.
type Positions struct {
	Series [planets.Bodies]planets.Series
	Moon   planets.Series
	Worst  [planets.Bodies + 1]float64
}

// Fit fits every planet's place, refusing one that strays too far.
func (e Ephemeris) Fit() (Positions, error) {
	var out Positions
	for b := range planets.Bodies {
		var err error
		if out.Series[b], err = e.Series(b); err != nil {
			return out, err
		}
		if out.Worst[b], err = e.Worst(b, out.Series[b]); err != nil {
			return out, err
		}
		if out.Worst[b] > furthest {
			return out, fmt.Errorf("%w: %s by %.0f km, more than %d", ErrFar, b, out.Worst[b], furthest)
		}
	}
	var err error
	if out.Moon, err = planets.Fit(Days, moonly, e.Moon); err != nil {
		return out, err
	}
	worst, err := strays(out.Moon, e.Moon)
	if err == nil && worst > furthest {
		err = fmt.Errorf("%w: the Moon by %.0f km, more than %d", ErrFar, worst, furthest)
	}
	out.Worst[packed.TheMoon] = worst
	return out, err
}

// References are where the source has each planet and the Moon at moments spread
// over the years held.
func (e Ephemeris) References() ([]packed.Reference, error) {
	var out []packed.Reference
	for b := range planets.Bodies + 1 {
		for i := range each {
			day := Days * float64(i) / each
			at, err := e.Moon(day)
			if b != packed.TheMoon {
				at, err = e.Place(b, day)
			}
			if err != nil {
				return nil, err
			}
			out = append(out, packed.Reference{Body: b, Day: day, At: at})
		}
	}
	return out, nil
}
