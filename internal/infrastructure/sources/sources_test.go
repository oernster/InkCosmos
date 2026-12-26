package sources

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"inkcosmos/internal/domain/planets"
)

// made is a segment of the made-up ephemeris: body stays at a place about
// centre, drifting along X.
type made struct {
	body, centre int
	at           [planets.Axes]float64
	drift        float64
}

// covered is how many days the made-up ephemeris holds: the last piece fitted
// runs on past the years held.
var covered = Days + 1000

// spk writes an SPK file of segments that each hold two pieces over the years
// held; kind is their type.
func spk(kind int, all ...made) []byte {
	const firstData = 2 * recordSize // after the header and the summaries
	file := make([]byte, firstData)
	put := binary.LittleEndian
	put.PutUint32(file[firstPointer:], 2)
	word := func(v float64) { file = put.AppendUint64(file, math.Float64bits(v)) }
	put.PutUint64(file[recordSize+2*wordSize:], math.Float64bits(float64(len(all))))
	first := start * secondsPerDay
	length := covered * secondsPerDay / 2
	for i, m := range all {
		from := len(file)/wordSize + 1
		for piece := range 2 {
			word(first + (float64(piece)+0.5)*length)
			word(length / 2)
			for axis := range planets.Axes {
				word(m.at[axis])
				slope := 0.0
				if axis == 0 {
					slope = m.drift
				}
				word(slope)
			}
		}
		for _, v := range []float64{first, length, pieceHead + 2*planets.Axes, 2} {
			word(v)
		}
		numbers := recordSize + summaryHead + i*summarySize + spans*wordSize
		for j, n := range []int{m.body, m.centre, 1, kind, from, len(file) / wordSize} {
			put.PutUint32(file[numbers+j*4:], uint32(n))
		}
	}
	return file
}

func whole() []made {
	out := []made{{body: sun, at: [3]float64{1000, 0, 0}}, {body: earth, centre: earthAndMoon, at: [3]float64{0, 50, 0}}, {body: moon, centre: earthAndMoon, at: [3]float64{0, 50, 384000}}}
	for b := range planets.Bodies {
		out = append(out, made{body: int(b) + 1, at: [3]float64{float64(b+1) * 1e8, 2e7, 3e7}, drift: 500})
	}
	return out
}

// A planet's place is worked out from the Sun, the Earth's by way of the middle
// of itself and the Moon; the series fitted to it stay close.
func TestAnEphemerisIsRead(t *testing.T) {
	t.Parallel()
	e, err := ReadEphemeris(spk(chebyshev, whole()...))
	if err != nil {
		t.Fatal(err)
	}
	quarter := covered / 4 // the middle of the first piece, where nothing has drifted
	for b, want := range map[planets.Body]planets.Vec{
		planets.Mars: {X: 4e8 - 1000, Y: 2e7, Z: 3e7}, planets.Earth: {X: 3e8 - 1000, Y: 2e7 + 50, Z: 3e7},
	} {
		if got, err := e.Place(b, quarter); err != nil || got.To(want) > 1e-3 {
			t.Errorf("%s is at %v, not %v: %v", b, got, want, err)
		}
	}
	if got, err := e.Moon(quarter); err != nil || got != (planets.Vec{Z: 384000}) {
		t.Errorf("the Moon is at %v from the Earth: %v", got, err)
	}
	s, err := e.Series(planets.Neptune)
	if err != nil {
		t.Fatal(err)
	}
	// The drift jumps back by 1,000 km where the two pieces meet, which no
	// smooth curve follows; it is as far out as that and no further.
	if worst, err := e.Worst(planets.Neptune, s); err != nil || worst < 100 || worst > 1100 {
		t.Errorf("at most %v km out: %v", worst, err)
	}
}

// A file without what is needed, of another type or cut short is refused.
func TestAnEphemerisThatWillNotDo(t *testing.T) {
	t.Parallel()
	if _, err := ReadEphemeris(spk(3, whole()...)); !errors.Is(err, ErrSource) {
		t.Errorf("another type: %v", err)
	}
	if _, err := ReadEphemeris(spk(chebyshev, whole()...)[:3000]); !errors.Is(err, ErrSource) {
		t.Errorf("cut short: %v", err)
	}
	for _, without := range []int{0, 1, 5} { // the Sun, the Earth's own place, the Earth and Moon
		all := whole()
		e, err := ReadEphemeris(spk(chebyshev, append(all[:without:without], all[without+1:]...)...))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Series(planets.Earth); !errors.Is(err, ErrSource) {
			t.Errorf("without segment %d: %v", without, err)
		}
		if _, err := e.Worst(planets.Earth, planets.Series{}); !errors.Is(err, ErrSource) {
			t.Errorf("without segment %d: %v", without, err)
		}
	}
	e, err := ReadEphemeris(spk(chebyshev, whole()...))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Place(planets.Mars, Days*2); !errors.Is(err, ErrSource) {
		t.Errorf("after its end: %v", err)
	}
}
