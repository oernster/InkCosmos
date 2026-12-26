package cosmos

import "math"

// travel works out how far light has come since each size, in light years as they
// are today, from the first step of the model on: the room it crossed has grown
// since.
func (m *Model) travel(step float64) {
	m.crossed = make([]float64, steps)
	crossing := func(i int) float64 {
		size := math.Exp(m.logSizes[i])
		return m.growing(size) / size
	}
	last := crossing(0)
	for i := 1; i < steps; i++ {
		next := crossing(i)
		m.crossed[i] = m.crossed[i-1] + (last+next)/2*step
		last = next
	}
}

// Away is how far off something is today, in light years, that is seen at a
// redshift (FR-121).
func (m *Model) Away(redshift float64) float64 {
	return between(m.logSizes, m.crossed, 0) - between(m.logSizes, m.crossed, -math.Log1p(redshift))
}

// Seen is the redshift at which something so many light years off today is seen.
func (m *Model) Seen(away float64) float64 {
	return math.Expm1(-between(m.crossed, m.logSizes, between(m.logSizes, m.crossed, 0)-away))
}

// Ago is how many years ago light seen at a redshift left.
func (m *Model) Ago(redshift float64) float64 { return m.now - m.YearsAt(1/(1+redshift)) }
