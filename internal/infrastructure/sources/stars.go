package sources

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"fmt"
	"io"
	"math"
	"slices"

	"inkcosmos/internal/domain/stars"
)

const (
	// lightYears are in a parsec.
	lightYears = 3.26156
	// unknownFar is what the catalogue gives, in parsecs, for a distance nobody
	// knows.
	unknownFar = 100000
	// theSun is the Sun's own number in it.
	theSun = "0"
	// largestTable is more than it holds once unpacked.
	largestTable = 1 << 28
)

// hygRows are the lines of the HYG catalogue, packed with gzip.
func hygRows(file []byte) ([]*row, error) {
	packed, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	table, err := io.ReadAll(io.LimitReader(packed, largestTable))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	return rows(table)
}

// ReadStars reads the HYG catalogue for the stars the atlas holds with what the
// list beside it gives, those that seem brightest first and those whose light to
// the eye is not listed last.
func ReadStars(file []byte, beside Neighbours) ([]stars.Star, error) {
	lines, err := hygRows(file)
	if err != nil {
		return nil, err
	}
	names, motions := map[string]called{}, map[string]stars.Motion{}
	for _, r := range lines {
		names[r.text("id")], motions[r.text("id")] = callings(r), r.motion()
	}
	var out []stars.Star
	called, mains := map[string]string{}, map[string]string{} // by number the name, by name the main star's number
	for _, r := range lines {
		if beside.leaves(r.text("hip")) {
			continue
		}
		far := r.number("dist")
		s := stars.Star{Type: r.text("spect"), Away: far * lightYears, Light: r.number("lum"), Seen: r.number("mag")}
		s.Name, s.Also = starNames(r, names)
		if s.Away <= stars.Near {
			s.Motion = together(motions[r.text("id")], motions[r.text("comp_primary")])
			called[r.text("id")] = s.Name
			if r.text("comp_primary") != r.text("id") {
				mains[s.Name] = r.text("comp_primary")
			}
		}
		if r.text("id") != theSun && far < unknownFar && (s.Away <= stars.Near || s.Seen <= stars.Eye) {
			out = append(out, s)
		}
		if r.err != nil {
			return nil, r.err
		}
	}
	for i := range out {
		out[i].Main = called[mains[out[i].Name]]
	}
	if out, err = beside.given(out); err != nil {
		return nil, err
	}
	seen := func(s stars.Star) float64 {
		if s.Lit() {
			return s.Seen
		}
		return math.Inf(1)
	}
	slices.SortStableFunc(out, func(a, b stars.Star) int { return cmp.Compare(seen(a), seen(b)) })
	return out, nil
}

// toGalaxy turns the catalogue's axes, those of the Earth's equator in 2000, to
// those of a stars.Vec.
var toGalaxy = [3][3]float64{
	{-0.0548755604, -0.8734370902, -0.4838350155},
	{0.4941094279, -0.4448296300, 0.7469822445},
	{-0.8676661490, -0.1980763734, 0.4559837762},
}

// vec is three columns of parsecs in light years on the Galaxy's axes.
func (r *row) vec(x, y, z string) (v stars.Vec) {
	v = turned([3]float64{r.number(x), r.number(y), r.number(z)})
	for i := range v {
		v[i] *= lightYears
	}
	return v
}

// turned is a place on the axes of the Earth's equator on the Galaxy's.
func turned(from [3]float64) (v stars.Vec) {
	for i, axis := range toGalaxy {
		for j, part := range axis {
			v[i] += part * from[j]
		}
	}
	return v
}

// motion is a star's own; its speed towards or away from the Sun is 0 where
// nobody has listed one.
func (r *row) motion() stars.Motion {
	return stars.Motion{At: r.vec("x", "y", "z"), Way: r.vec("vx", "vy", "vz"), Known: r.number("rv") != 0}
}

// together is a star's motion, else its main star's where its own is not known
// (FR-103).
func together(own, main stars.Motion) stars.Motion {
	if !own.Known {
		own.Way, own.Known = main.Way, main.Known
	}
	return own
}
