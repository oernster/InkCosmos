// Package sources turns the published files into what the atlas holds: the
// planets' positions and the table of exoplanets. Only cmd/packcosmos uses it.
package sources

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"inkcosmos/internal/domain/planets"
)

// ErrSource is a source that does not hold what is looked for.
var ErrSource = errors.New("the source does not hold what the atlas needs")

// The parts of an SPK file, as NAIF's SPK and DAF required reading describe
// them.
const (
	recordSize   = 1024 // bytes
	wordSize     = 8
	firstPointer = 76 // where the header names the first summary record
	summaryHead  = 24 // bytes before a record's first summary
	summarySize  = 40
	spans        = 2 // the first and last moment before a summary's numbers
	chebyshev    = 2 // the type of segment holding positions alone
	tailWords    = 4 // start, length, size and count of the pieces
	pieceHead    = 2 // middle and half length, before the terms
)

// The bodies as SPK files number them.
const (
	sunAndAll     = 0
	earthAndMoon  = 3
	sun           = 10
	moon          = 301
	earth         = 399
	secondsPerDay = 86400
	// start is the first midnight held, in days from noon on 1 January 2000.
	start = -36524.5
)

// segment is one body's place about another in pieces of Chebyshev series.
type segment struct {
	first, length float64 // seconds
	size          int     // words a piece takes
	words         []float64
}

// Ephemeris is a JPL ephemeris read from its SPK file.
type Ephemeris struct{ segments map[[2]int]segment }

// ReadEphemeris reads an SPK file.
func ReadEphemeris(file []byte) (e Ephemeris, err error) {
	defer func() {
		// Every place read is worked out from the file itself.
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", ErrSource, r)
		}
	}()
	e.segments = map[[2]int]segment{}
	whole := func(at int) int { return int(int32(binary.LittleEndian.Uint32(file[at:]))) }
	word := func(at int) float64 { return math.Float64frombits(binary.LittleEndian.Uint64(file[at:])) }
	for record := whole(firstPointer); record > 0; {
		at := (record - 1) * recordSize
		for i := range int(word(at + 2*wordSize)) {
			numbers := at + summaryHead + i*summarySize + spans*wordSize
			var n [6]int // target, centre, frame, type, first word, last word
			for j := range n {
				n[j] = whole(numbers + j*4)
			}
			if n[3] != chebyshev {
				return e, fmt.Errorf("%w: a segment of type %d", ErrSource, n[3])
			}
			words := make([]float64, n[5]-n[4]+1)
			for j := range words {
				words[j] = word((n[4] - 1 + j) * wordSize)
			}
			tail := words[len(words)-tailWords:]
			e.segments[[2]int{n[0], n[1]}] = segment{tail[0], tail[1], int(tail[2]), words[:len(words)-tailWords]}
		}
		record = int(word(at))
	}
	return e, nil
}

type place [planets.Axes]float64

func (p place) plus(o place, times float64) place {
	for i := range p {
		p[i] += times * o[i]
	}
	return p
}

// about is a body's place about another at a moment, in kilometres.
func (e Ephemeris) about(body, centre int, seconds float64) (p place, err error) {
	s, ok := e.segments[[2]int{body, centre}]
	i := 0
	if ok {
		i = int((seconds - s.first) / s.length)
	}
	if !ok || i < 0 || (i+1)*s.size > len(s.words) {
		return p, fmt.Errorf("%w: body %d about %d at %v", ErrSource, body, centre, seconds)
	}
	piece := s.words[i*s.size:][:s.size]
	x := (seconds - piece[0]) / piece[1]
	terms := (s.size - pieceHead) / planets.Axes
	for axis := range p {
		p[axis] = sum(piece[pieceHead+axis*terms:][:terms], x)
	}
	return p, nil
}

// sum is a Chebyshev series at x.
func sum(terms []float64, x float64) float64 {
	var a, b float64
	for i := len(terms) - 1; i > 0; i-- {
		a, b = terms[i]+2*x*a-b, a
	}
	return terms[0] + x*a - b
}

// seconds are those the file counts by, so many days after the first midnight
// held.
func seconds(days float64) float64 { return (start + days) * secondsPerDay }

func (p place) vec() planets.Vec { return planets.Vec{X: p[0], Y: p[1], Z: p[2]} }

// Moon is where the Moon is about the Earth so many days after the first
// midnight held.
func (e Ephemeris) Moon(days float64) (planets.Vec, error) {
	at := seconds(days)
	p, err := e.about(moon, earthAndMoon, at)
	if err != nil {
		return planets.Vec{}, err
	}
	own, err := e.about(earth, earthAndMoon, at)
	return p.plus(own, -1).vec(), err
}

// Place is where a planet is about the Sun so many days after the first
// midnight held.
func (e Ephemeris) Place(b planets.Body, days float64) (planets.Vec, error) {
	at := seconds(days)
	p, err := e.about(int(b)+1, sunAndAll, at)
	if err != nil {
		return planets.Vec{}, err
	}
	if b == planets.Earth {
		own, err := e.about(earth, earthAndMoon, at)
		if err != nil {
			return planets.Vec{}, err
		}
		p = p.plus(own, 1)
	}
	middle, err := e.about(sun, sunAndAll, at)
	if err != nil {
		return planets.Vec{}, err
	}
	return p.plus(middle, -1).vec(), nil
}

// How each planet's place is kept: in pieces of so many days, each a series of
// so many terms in steps of so many kilometres. Shorter pieces follow the
// planets that turn faster.
const (
	kept  = 13
	steps = 20
)

var lengths = [planets.Bodies]float64{
	planets.Mercury: 32, planets.Venus: 80, planets.Earth: 32, planets.Mars: 160,
	planets.Jupiter: 320, planets.Saturn: 320, planets.Uranus: 320, planets.Neptune: 320,
	planets.Pluto: 320,
}

// moonly is how the Moon's place is kept, whose way is the most uneven.
var moonly = planets.Series{Days: 27, Step: 10, Terms: 15}

// Days is how many days the positions are kept for: every year held, with
// enough over for the clocks' difference.
var Days = planets.Date{Year: planets.LastYear, Month: 12, Day: 31}.Days() + 2

// Series fits a planet's place through the years held.
func (e Ephemeris) Series(b planets.Body) (planets.Series, error) {
	return planets.Fit(Days, planets.Series{Days: lengths[b], Step: steps, Terms: kept}, func(day float64) (planets.Vec, error) { return e.Place(b, day) })
}

// Worst is the furthest a series strays from its source, in kilometres, over
// moments no piece was fitted at.
func (e Ephemeris) Worst(b planets.Body, s planets.Series) (float64, error) {
	return strays(s, func(day float64) (planets.Vec, error) { return e.Place(b, day) })
}

func strays(s planets.Series, place func(day float64) (planets.Vec, error)) (float64, error) {
	const apart = 1.37 // days, in step with no piece
	worst := 0.0
	for day := 0.0; day < Days; day += apart {
		v, err := place(day)
		if err != nil {
			return 0, err
		}
		worst = max(worst, v.To(s.Equatorial(day)))
	}
	return worst, nil
}
