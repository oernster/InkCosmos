package planets

import "math"

// Body is a planet, in order from the Sun.
type Body int

const (
	Mercury Body = iota
	Venus
	Earth
	Mars
	Jupiter
	Saturn
	Uranus
	Neptune
	Bodies
)

// names are the planets'; circling is how many days each takes to go round the
// Sun, near enough to draw one turn of its orbit.
var (
	names    = [Bodies]string{"Mercury", "Venus", "Earth", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune"}
	circling = [Bodies]float64{87.97, 224.7, 365.26, 686.98, 4332.6, 10759.2, 30688.5, 60182}
)

func (b Body) String() string { return names[b] }

// Real reports whether b is one of the planets.
func (b Body) Real() bool { return b >= 0 && b < Bodies }

const (
	// AU is the mean distance of the Earth from the Sun and Light the speed of
	// light, in kilometres and kilometres a second; both are exact.
	AU    = 149597870.7
	Light = 299792.458

	secondsPerDay = 86400
	// ahead is how far the clock the positions are kept in runs ahead of
	// universal time today. Over the years held the true figure differs by a few
	// minutes at most, in which no planet moves as far as a figure shown can
	// tell.
	ahead = 69.184
	// leaning is the tilt of the Earth's axis to its orbit at noon on 1 January
	// 2000: positions are kept beside the Earth's equator then and drawn beside
	// its orbit.
	leaning = 23.439291 * math.Pi / 180
)

// Vec is a place beside the Sun in kilometres: X towards the March equinox, Z
// to the north of the Earth's orbit.
type Vec struct{ X, Y, Z float64 }

// To is the distance from v to o.
func (v Vec) To(o Vec) float64 { return math.Hypot(math.Hypot(v.X-o.X, v.Y-o.Y), v.Z-o.Z) }

// Axes are those a series is kept along.
const Axes = 3

// Series is a body's place as pieces of curve one after another, from the first
// day held: Curve holds, for each piece and axis, the Terms of a Chebyshev
// series in whole Steps of kilometres.
type Series struct {
	Days  float64
	Step  float64
	Terms int
	Curve []int32
}

// at is the place so many days on, beside the Earth's equator of 2000.
func (s Series) at(days float64) Vec {
	each := s.Terms * Axes
	piece := min(max(0, int(days/s.Days)), len(s.Curve)/each-1)
	x := 2*(days/s.Days-float64(piece)) - 1
	var v [Axes]float64
	for axis := range v {
		terms := s.Curve[piece*each+axis*s.Terms:][:s.Terms]
		// Clenshaw's sum.
		var a, b float64
		for i := len(terms) - 1; i > 0; i-- {
			a, b = float64(terms[i])+2*x*a-b, a
		}
		v[axis] = (float64(terms[0]) + x*a - b) * s.Step
	}
	return Vec{v[0], v[1], v[2]}
}

// Equatorial is a series' place at a moment in the clock it is kept in, for
// comparing with its source.
func (s Series) Equatorial(days float64) Vec { return s.at(days) }

// Fit is of's shape filled with a curve through place, for so many days from the
// first held.
func Fit(days float64, of Series, place func(day float64) (Vec, error)) (Series, error) {
	n := of.Terms
	// angle is that of the k-th point a piece is sampled at: the zeros of its
	// next term, where a fit through as many points as terms errs least.
	angle := func(k int) float64 { return math.Pi * (2*float64(k) + 1) / float64(2*n) }
	for from := 0.0; from < days; from += of.Days {
		at := make([][Axes]float64, n)
		for k := range at {
			v, err := place(from + (math.Cos(angle(k))+1)/2*of.Days)
			if err != nil {
				return of, err
			}
			at[k] = [Axes]float64{v.X, v.Y, v.Z}
		}
		for axis := range Axes {
			for j := range n {
				var c float64
				for k := range at {
					c += at[k][axis] * math.Cos(float64(j)*angle(k))
				}
				c *= 2 / float64(n)
				if j == 0 {
					c /= 2
				}
				of.Curve = append(of.Curve, int32(math.Round(c/of.Step)))
			}
		}
	}
	return of, nil
}

// System is the planets' positions.
type System struct{ series [Bodies]Series }

// NewSystem is a system of a series for each planet.
func NewSystem(series [Bodies]Series) *System { return &System{series} }

// at is where b is so many days after the first day held began, beside the
// Earth's orbit.
func (s *System) at(b Body, days float64) Vec {
	v := s.series[b].at(days + ahead/secondsPerDay)
	sin, cos := math.Sincos(leaning)
	return Vec{v.X, v.Y*cos + v.Z*sin, v.Z*cos - v.Y*sin}
}

// At is where b is at midnight universal time on d (FR-040).
func (s *System) At(b Body, d Date) Vec { return s.at(b, d.Days()) }

// Points is how many points an orbit is drawn through.
const Points = 180

// Orbit is one turn of b round the Sun about d, within the years held. The
// planet's place on d is on it.
func (s *System) Orbit(b Body, d Date) []Vec {
	from := min(max(0, d.Days()-circling[b]/2), lastDay()-circling[b])
	out := make([]Vec, Points)
	for i := range out {
		out[i] = s.at(b, from+circling[b]*float64(i)/Points)
	}
	return out
}

// Known is what is said of a planet on a date (FR-043): its distances in
// kilometres and how many seconds its light takes to the Earth; for the Earth
// itself, how long the Sun's takes.
type Known struct {
	Sun, Earth float64
	Light      float64
}

// Known is what is said of b on d.
func (s *System) Known(b Body, d Date) Known {
	at := s.At(b, d)
	k := Known{Sun: at.To(Vec{}), Earth: at.To(s.At(Earth, d))}
	k.Light = k.Earth / Light
	if b == Earth {
		k.Light = k.Sun / Light
	}
	return k
}

// View is how far out the drawing reaches (FR-042).
type View int

const (
	ToMars View = iota
	ToSaturn
	ToNeptune
	Views
)

// reaches are the furthest any planet of a view gets from the Sun, with a
// little over, in AU.
var reaches = [Views]float64{1.70, 10.4, 31}

// Reach is how far out v is drawn, in kilometres.
func (v View) Reach() float64 { return reaches[v] * AU }

// Furthest is the outermost planet of v.
func (v View) Furthest() Body { return [Views]Body{Mars, Saturn, Neptune}[v] }
