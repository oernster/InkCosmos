package application

import (
	"math"
	"slices"
)

// axis runs from one figure to another by ratio, else evenly from 0.
type axis struct {
	from, to float64
	even     bool
}

// along is a figure's place on it from 0 to 1; at is the figure in a place.
func (a axis) along(v float64) float64 {
	if a.even {
		return v / a.to
	}
	return math.Log(v/a.from) / math.Log(a.to/a.from)
}

func (a axis) at(along float64) float64 {
	if a.even {
		return along * a.to
	}
	return a.from * math.Pow(a.to/a.from, along)
}

const ten = 10

// decades is the axis of whole powers of ten that holds from and to.
func decades(from, to float64) axis {
	return axis{from: math.Pow(ten, math.Floor(math.Log10(from))), to: math.Pow(ten, math.Ceil(math.Log10(to)))}
}

// powers writes on an axis the powers of ten there is room for, at most so many
// of them.
func (a axis) powers(most int, name func(float64) string) (out []Tick) {
	const near = 1e-9 // a power of ten itself is not left out by its last digit
	first, last := int(math.Ceil(math.Log10(a.from)-near)), int(math.Floor(math.Log10(a.to)+near))
	each := (last-first)/most + 1
	for power := first; power <= last; power += each {
		v := math.Pow(ten, float64(power))
		out = append(out, Tick{name(v), a.along(v)})
	}
	return out
}

// surfaces are the heats, in kelvin, a chart's axis may start, end or be marked
// at.
var surfaces = []float64{1500, 2000, 2500, 3000, 4000, 5000, 6000, 8000, 10000, 15000, 20000, 30000, 50000, 70000, 100000, 150000, 200000, 300000}

// heats is the axis of surface temperature that holds least and most, the
// hottest first, with the figures there is room for: both ends and as many
// between as stand apart.
func heats(least, most float64) (a axis, ticks []Tick) {
	const apart = 0.13 // of the axis
	first, last := 0, len(surfaces)-1
	for first+2 < len(surfaces) && surfaces[first+1] <= least {
		first++
	}
	for last > first+1 && surfaces[last-1] >= most {
		last--
	}
	a = axis{from: surfaces[last], to: surfaces[first]}
	for _, v := range slices.Backward(surfaces[first : last+1]) {
		at := a.along(v)
		if len(ticks) == 0 || at == 1 || at-ticks[len(ticks)-1].At >= apart && 1-at >= apart {
			ticks = append(ticks, Tick{figure(v, few), at})
		}
	}
	return a, ticks
}

// lifetime is the even axis of one star's ages with whole numbers of years
// along it.
func lifetime(ends float64) (a axis, ticks []Tick) {
	const steps = 4 // at most, for the first name to stand clear of the start
	a = axis{to: ends, even: true}
	size := math.Pow(ten, math.Floor(math.Log10(ends/steps)))
	step := size
	for _, times := range []float64{2, 5, ten} {
		if ends/step > steps {
			step = times * size
		}
	}
	unit, named := million, " million years"
	if ends >= billion {
		unit, named = billion, " billion years"
	}
	ticks = []Tick{{born, 0}}
	for n := 1.0; n*step <= ends; n++ {
		name := figure(n*step/unit, few)
		if n == 1 {
			name += named
		}
		ticks = append(ticks, Tick{name, a.along(n * step)})
	}
	return a, ticks
}
