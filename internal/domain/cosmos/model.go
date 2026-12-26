// Package cosmos is the universe's history as the model has it: how large it
// was at a time, how hot and what it was made of; the named events along it.
package cosmos

import (
	"math"
	"sort"
)

// The Planck 2018 base figures (arXiv:1807.06209, table 2, the last column but
// one) and the temperature of the cosmic microwave background today.
const (
	hubble       = 67.4   // km/s for each megaparsec
	matterToday  = 0.315  // of everything today
	Today        = 2.7255 // kelvin
	neutrinoKind = 3.046  // the effective number of kinds of neutrino

	// photons is the share of everything that light has today for a hubble of
	// 100, at the temperature Today.
	photons = 2.4728e-5

	kmPerMegaparsec = 3.0856775814913673e19
	secondsPerYear  = 31557600.0
)

// Hour is one hour in years, the earliest time the charts show (FR-020).
const Hour = 3600 / secondsPerYear

// The model is worked out in steps of the size's logarithm, from long before
// the first hour until after today.
const (
	steps    = 1 << 13
	smallest = 1e-12
	largest  = 2.0
)

// Model is the flat universe of matter, radiation and a constant dark energy.
// Radiation takes in the neutrinos, counted as weightless throughout.
type Model struct {
	radiation, dark float64
	// logSizes and logYears are the size beside today and the age at each step.
	logSizes, logYears []float64
	// crossed is how far light has come by then: see travel.
	crossed []float64
	now     float64
}

// Moment is the universe at a time.
type Moment struct {
	Years float64
	// Size is beside today, 1 today.
	Size        float64
	Redshift    float64
	Temperature float64 // kelvin
	// Radiation, Matter and Dark are the shares of everything; they add to 1.
	Radiation, Matter, Dark float64
}

// New works the model out.
func New() *Model {
	h := hubble / 100
	// Each kind of neutrino adds this much beside light.
	const beside = 7.0 / 8
	cooler := math.Pow(4.0/11, 4.0/3)
	m := &Model{radiation: photons / (h * h) * (1 + beside*cooler*neutrinoKind)}
	m.dark = 1 - matterToday - m.radiation

	step := math.Log(largest/smallest) / (steps - 1)
	m.logSizes, m.logYears = make([]float64, steps), make([]float64, steps)
	// While radiation rules, the age is half the time the size takes to grow by
	// e at its present rate.
	last := m.growing(smallest)
	years := last / 2
	for i := range steps {
		m.logSizes[i] = math.Log(smallest) + float64(i)*step
		if i > 0 {
			t := m.growing(math.Exp(m.logSizes[i]))
			years += (last + t) / 2 * step
			last = t
		}
		m.logYears[i] = math.Log(years)
	}
	m.now = m.YearsAt(1)
	m.travel(step)
	return m
}

// growing is how many years the universe would take to grow by e at the rate
// it has at a size.
func (m *Model) growing(size float64) float64 {
	r, d, k := m.parts(size)
	return kmPerMegaparsec / hubble / secondsPerYear / math.Sqrt(r+d+k)
}

// parts are how much radiation, matter and dark energy there is for its room
// at a size, beside everything today.
func (m *Model) parts(size float64) (radiation, matter, dark float64) {
	return m.radiation / (size * size * size * size), matterToday / (size * size * size), m.dark
}

// Now is the age of the universe in years.
func (m *Model) Now() float64 { return m.now }

// Holds reports whether the charts reach a time (FR-025, FR-028).
func (m *Model) Holds(years float64) bool { return years >= Hour && years <= m.now }

// YearsAt is the age at a size.
func (m *Model) YearsAt(size float64) float64 {
	return math.Exp(between(m.logSizes, m.logYears, math.Log(size)))
}

// At is the universe at an age the charts hold.
func (m *Model) At(years float64) Moment {
	if years >= m.now {
		years = m.now
	}
	size := 1.0
	if years < m.now {
		size = math.Exp(between(m.logYears, m.logSizes, math.Log(years)))
	}
	return m.sized(years, size)
}

// sized is the universe at an age when it has a size.
func (m *Model) sized(years, size float64) Moment {
	r, d, k := m.parts(size)
	all := r + d + k
	return Moment{
		Years: years, Size: size, Redshift: 1/size - 1, Temperature: Today / size,
		Radiation: r / all, Matter: d / all, Dark: k / all,
	}
}

// MatterRules is when matter came to outweigh radiation and DarkRules when dark
// energy came to outweigh matter.
func (m *Model) MatterRules() float64 { return m.YearsAt(m.radiation / matterToday) }

func (m *Model) DarkRules() float64 { return m.YearsAt(math.Cbrt(matterToday / m.dark)) }

// between is y at x on the line through points rising in xs, x held within
// them.
func between(xs, ys []float64, x float64) float64 {
	i := min(max(1, sort.SearchFloat64s(xs, x)), len(xs)-1)
	along := (x - xs[i-1]) / (xs[i] - xs[i-1])
	return ys[i-1] + min(max(0, along), 1)*(ys[i]-ys[i-1])
}
