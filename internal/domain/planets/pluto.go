package planets

import "math"

// pull is the Sun's, in cubic kilometres a second squared: its gravity as JPL's
// DE440 has it.
const pull = 1.32712440041279419e11

func (v Vec) less(o Vec) Vec       { return Vec{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec) times(by float64) Vec { return Vec{v.X * by, v.Y * by, v.Z * by} }
func (v Vec) dot(o Vec) float64    { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }
func (v Vec) long() float64        { return v.To(Vec{}) }
func (v Vec) cross(o Vec) Vec      { return Vec{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X} }
func (v Vec) turned(n Vec, by float64) Vec { // about n, one long and square to v
	sin, cos := math.Sincos(by)
	u := n.cross(v)
	return Vec{v.X*cos + u.X*sin, v.Y*cos + u.Y*sin, v.Z*cos + u.Z*sin}
}

// ellipse is the one b would keep to if from a day on only the Sun pulled it,
// from where it is that day round.
func (s *System) ellipse(b Body, day float64) []Vec {
	const moment = 1.0 // days, over which the speed is taken
	at := s.at(b, day)
	speed := s.at(b, day+moment).less(s.at(b, day-moment)).times(1 / (2 * moment * secondsPerDay))
	spin := at.cross(speed)
	// lean points at the orbit's nearest point to the Sun, as long as the orbit
	// is far from a circle.
	lean := speed.cross(spin).times(1 / pull).less(at.times(1 / at.long()))
	wide, out, up := spin.dot(spin)/pull, at.times(1/at.long()), spin.times(1/spin.long())
	all := make([]Vec, Points)
	for i := range all {
		way := out.turned(up, 2*math.Pi*float64(i)/Points)
		all[i] = way.times(wide / (1 + lean.dot(way)))
	}
	return all
}

// Pluto and its moon Charon circle a point between them that lies outside
// Pluto. Charon keeps so near to a circle about Pluto that one is used, fitted to
// JPL's PLU060 from 1900 to 2100: it is nowhere more than a fortieth of a degree
// out. Sizes and distances are in kilometres.
const (
	Apart       = 19595.764 // their middles
	CharonOut   = 17181.0   // Charon's from the point they circle
	PlutoOut    = Apart - CharonOut
	PlutoHalf   = 1188.3 // half of each one's width
	CharonHalf  = 606.0
	CharonTurns = 6.3872221058 // days it takes to go round

	// charonThen is how far round Charon was at noon on 1 January 2000, in
	// degrees from where it crosses the plane of the Earth's orbit northwards.
	charonThen = 321.25347
	// noonThen is that moment in days from the first held.
	noonThen = 36524.5
	halfTurn = 180 // degrees
)

// CharonAt is how far round Pluto Charon is on d, in radians counted from where
// it crosses the plane of the Earth's orbit northwards, as seen from the side it
// goes round anticlockwise.
func CharonAt(d Date) float64 {
	since := d.Days() + ahead/secondsPerDay - noonThen
	return math.Mod(charonThen/halfTurn*math.Pi+2*math.Pi*since/CharonTurns, 2*math.Pi)
}
