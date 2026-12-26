package packed

import (
	"encoding/json"
	"errors"
	"math"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/stars"
)

// The catalogue of stars and the guide to their kinds.
const (
	StarsFile = "stars.bin"
	KindsFile = "kinds.json"

	starsMagic = "InkCosmos stars 3\n"
)

// Magnitudes, places and speeds are written as whole numbers of these parts.
const (
	magnitudeParts = 1e2
	placeParts     = 1e3
	speedParts     = 1e8
)

func parts(w *packing.Writer, v, of float64) { w.Signed(int(math.Round(v * of))) }

func readParts(r *packing.Reader, of float64) float64 { return float64(r.Signed()) / of }

// moves writes where a star is and how it moves; one that is not a neighbour has
// no place.
func moves(w *packing.Writer, m stars.Motion) {
	has := 0
	if m.At != (stars.Vec{}) {
		has = placed
		if m.Known {
			has += known
		}
	}
	w.Count(has)
	if has == 0 {
		return
	}
	for i := range m.At {
		parts(w, m.At[i], placeParts)
		parts(w, m.Way[i], speedParts)
	}
}

// What a star may have, as bits of the number written before it: a speed that is
// known and a place.
const (
	known = 1 << iota
	placed
)

func readMoves(r *packing.Reader) (m stars.Motion) {
	has := r.Count(known + placed)
	if has&placed == 0 {
		return m
	}
	m.Known = has&known != 0
	for i := range m.At {
		m.At[i], m.Way[i] = readParts(r, placeParts), readParts(r, speedParts)
	}
	return m
}

// EncodeStars packs the stars in the order given.
func EncodeStars(all []stars.Star) ([]byte, error) {
	var w packing.Writer
	w.Count(len(all))
	for _, s := range all {
		w.Text(s.Name)
		w.Text(s.Also)
		w.Text(s.Familiar)
		w.Text(s.Main)
		w.Text(s.Type)
		number(&w, s.Away)
		number(&w, s.Light)
		parts(&w, s.Seen, magnitudeParts)
		moves(&w, s.Motion)
	}
	return w.Packed(starsMagic)
}

// DecodeStars reads a file EncodeStars wrote.
func DecodeStars(file []byte) (*stars.Catalogue, error) {
	r, err := packing.Open(file, starsMagic)
	if err != nil {
		return nil, err
	}
	all := make([]stars.Star, r.Count(r.Left()))
	for i := range all {
		all[i] = stars.Star{Name: r.Text(), Also: r.Text(), Familiar: r.Text(), Main: r.Text(), Type: r.Text(), Away: readNumber(r), Light: readNumber(r), Seen: readParts(r, magnitudeParts), Motion: readMoves(r)}
	}
	if len(all) == 0 {
		r.Fail(errors.New("no star"))
	}
	if err := r.Done(); err != nil {
		return nil, err
	}
	return stars.New(all), nil
}

func decodeKinds(raw []byte) (g stars.Guide, err error) {
	if err := json.Unmarshal(raw, &g); err != nil {
		return g, err
	}
	if len(g.Main) != int(stars.Classes) || len(g.Groups) == 0 || len(g.Hole) == 0 || len(g.Story)%stars.Across != 0 || len(g.Story) == 0 {
		return g, errors.New("a part of the guide is missing")
	}
	return g, nil
}
