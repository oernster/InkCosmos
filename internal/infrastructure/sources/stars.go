package sources

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"fmt"
	"io"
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

// ReadStars reads the HYG catalogue, packed with gzip, for the stars the atlas
// holds, those that seem brightest first.
func ReadStars(file []byte) ([]stars.Star, error) {
	packed, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	table, err := io.ReadAll(io.LimitReader(packed, largestTable))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	lines, err := rows(table)
	if err != nil {
		return nil, err
	}
	proper := map[string]string{}
	for _, r := range lines {
		proper[r.text("id")] = r.text("proper")
	}
	type seen struct {
		stars.Star
		magnitude float64 // the less, the brighter
	}
	var all []seen
	for _, r := range lines {
		far := r.number("dist")
		s := seen{stars.Star{Type: r.text("spect"), Away: far * lightYears, Light: r.number("lum")}, r.number("mag")}
		if r.text("id") != theSun && far < unknownFar && (s.Away <= stars.Near || s.magnitude <= stars.Eye) {
			s.Name = starName(r, proper)
			all = append(all, s)
		}
		if r.err != nil {
			return nil, r.err
		}
	}
	slices.SortStableFunc(all, func(a, b seen) int { return cmp.Compare(a.magnitude, b.magnitude) })
	out := make([]stars.Star, len(all))
	for i, s := range all {
		out[i] = s.Star
	}
	return out, nil
}

// starName is what a star is called: its own name, else its bright companion's
// with a letter, else its number in a list.
func starName(r *row, proper map[string]string) string {
	if own := r.text("proper"); own != "" {
		return own
	}
	const main, first = 1, 'A'
	if place := int(r.number("comp")); place > main && proper[r.text("comp_primary")] != "" {
		return proper[r.text("comp_primary")] + " " + string(rune(first+place-main))
	}
	if near := r.text("gl"); near != "" {
		return near
	}
	return "HIP " + r.text("hip")
}
