package packed

import (
	"encoding/json"
	"errors"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/stars"
)

// The catalogue of stars and the guide to their kinds.
const (
	StarsFile = "stars.bin"
	KindsFile = "kinds.json"

	starsMagic = "InkCosmos stars 1\n"
)

// EncodeStars packs the stars in the order given.
func EncodeStars(all []stars.Star) ([]byte, error) {
	var w packing.Writer
	w.Count(len(all))
	for _, s := range all {
		w.Text(s.Name)
		w.Text(s.Type)
		number(&w, s.Away)
		number(&w, s.Light)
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
		all[i] = stars.Star{Name: r.Text(), Type: r.Text(), Away: readNumber(r), Light: readNumber(r)}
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
