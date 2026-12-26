package packed

import (
	"errors"
	"math"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/lives"
)

// TracksFile holds the lives of stars.
const (
	TracksFile  = "tracks.bin"
	tracksMagic = "InkCosmos tracks 1\n"
)

// How finely the figures of a track are kept: ages to a hundredth of a year,
// masses to a hundred-thousandth of a Sun and the rest to a ten-thousandth of a
// power of ten, which is closer than any is shown.
const (
	perYear  = 100
	perSun   = 100000
	perPower = 10000
)

func power(v float64) int       { return int(math.Round(math.Log10(v) * perPower)) }
func ofPower(n int) float64     { return math.Pow(10, float64(n)/perPower) }
func fine(v, per float64) int   { return int(math.Round(v * per)) }
func coarse(n, per int) float64 { return float64(n) / float64(per) }

// EncodeTracks packs the lives of stars. A stage is written as the place of its
// point.
func EncodeTracks(all []lives.Track) ([]byte, error) {
	var w packing.Writer
	w.Count(len(all))
	for _, t := range all {
		w.Count(fine(t.Mass, perSun))
		w.Count(int(t.Kind))
		w.Count(len(t.Points))
		var last [5]int
		for _, p := range t.Points {
			now := [5]int{fine(p.Age, perYear), fine(p.Mass, perSun), power(p.Light), power(p.Surface), power(p.Width)}
			for i, n := range now {
				w.Signed(n - last[i])
			}
			last = now
		}
		w.Count(len(t.Stages))
		for _, s := range t.Stages {
			at := 0
			for t.Points[at].Age != s.Age {
				at++
			}
			w.Count(int(s.Mark))
			w.Count(at)
		}
	}
	return w.Packed(tracksMagic)
}

// DecodeTracks reads a file EncodeTracks wrote.
func DecodeTracks(file []byte) (*lives.Tracks, error) {
	r, err := packing.Open(file, tracksMagic)
	if err != nil {
		return nil, err
	}
	const heaviest = 1000 * perSun
	all := make([]lives.Track, r.Count(r.Left()))
	for i := range all {
		t := lives.Track{Mass: coarse(r.Count(heaviest), perSun), Kind: lives.Kind(r.Count(int(lives.Kinds) - 1)), Points: make([]lives.Point, r.Count(r.Left()))}
		var v [5]int
		for at := range t.Points {
			before := v[0]
			for c := range v {
				v[c] += r.Signed()
			}
			if at > 0 && v[0] <= before {
				r.Fail(errors.New("a star that grows no older"))
				return nil, r.Done()
			}
			t.Points[at] = lives.Point{Age: coarse(v[0], perYear), Mass: coarse(v[1], perSun), Light: ofPower(v[2]), Surface: ofPower(v[3]), Width: ofPower(v[4])}
		}
		t.Stages = make([]lives.Stage, r.Count(int(lives.Marks)))
		if len(t.Points) == 0 || len(t.Stages) == 0 || t.Mass == 0 {
			r.Fail(errors.New("a star with no life"))
			return nil, r.Done()
		}
		for at := range t.Stages {
			t.Stages[at] = lives.Stage{Mark: lives.Mark(r.Count(int(lives.Marks) - 1)), Age: t.Points[r.Count(len(t.Points)-1)].Age}
		}
		all[i] = t
	}
	if len(all) == 0 {
		r.Fail(errors.New("no star"))
	}
	if err := r.Done(); err != nil {
		return nil, err
	}
	return lives.New(all), nil
}
