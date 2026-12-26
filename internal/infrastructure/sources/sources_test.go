package sources

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"

	"inkcosmos/internal/domain/exoplanets"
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

const columns = "pl_name,hostname,disc_year,discoverymethod,pl_controv_flag,pl_orbper,pl_orbpererr1,pl_orbpererr2,pl_orbperlim,pl_orbsmax," +
	"pl_rade,pl_radeerr1,pl_radeerr2,pl_radelim,pl_rade_reflink,pl_bmasse,pl_bmasseerr1,pl_bmasseerr2,pl_bmasselim,pl_bmassprov,sy_dist,sy_disterr1,sy_disterr2\n"

// The table's figures come with their ranges, limits and what they rest on; an
// empty one is not known.
func TestTheTableIsRead(t *testing.T) {
	t.Parallel()
	got, err := ReadTable([]byte(columns +
		"Ash b,Ash,2001,Transit,0,12.5,0.1,-0.2,0,0.1,1.2,,,0,<a refstr=CALCULATED_VALUE>,3,0.5,-0.4,1,Msini,4,,\n" +
		"Birch b,Birch,2002,Pulsar Timing,1,,,,,,2,,,-1,<a>,5,,,0,M-R relationship,,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []exoplanets.Planet{
		{
			Name: "Ash b", Star: "Ash", Year: 2001, Method: "Transit", Orbit: 0.1,
			Period: exoplanets.Measure{Known: true, Value: 12.5, Up: 0.1, Down: 0.2}, Width: exoplanets.Measure{Known: true, Value: 1.2},
			Mass:     exoplanets.Measure{Known: true, Value: 3, Up: 0.5, Down: 0.4, Bound: exoplanets.AtMost},
			Distance: exoplanets.Measure{Known: true, Value: 4}, WidthFrom: exoplanets.Estimated, MassFrom: exoplanets.Least,
		},
		{
			Name: "Birch b", Star: "Birch", Year: 2002, Way: exoplanets.Other, Method: "Pulsar Timing", Disputed: true,
			Width: exoplanets.Measure{Known: true, Value: 2, Bound: exoplanets.AtLeast}, Mass: exoplanets.Measure{Known: true, Value: 5}, MassFrom: exoplanets.Estimated,
		},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("read as %+v", got[i])
		}
	}
}

// A table that has changed its shape or its words is refused by the column.
func TestATableThatWillNotDo(t *testing.T) {
	t.Parallel()
	const row = "Ash b,Ash,2001,Transit,0,12.5,0.1,-0.2,0,0.1,1.2,,,0,,3,0.5,-0.4,1,Msini,4,,\n"
	for name, file := range map[string]string{
		"no such column":       strings.Replace(columns, "pl_rade,", "width,", 1) + row,
		"nothing in the table": columns,
		"wrong number of":      columns + "Ash b,Ash\n",
		"pl_bmassprov":         columns + strings.Replace(row, "Msini", "Guess", 1),
		"pl_bmasselim":         columns + strings.Replace(row, ",1,Msini", ",7,Msini", 1),
		"below 0":              columns + strings.Replace(row, "12.5", "-12.5", 1),
		"far":                  columns + strings.Replace(row, "12.5", "far", 1),
		"missing":              columns + strings.Replace(row, "2001", "", 1),
	} {
		if _, err := ReadTable([]byte(file)); !errors.Is(err, ErrSource) || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
