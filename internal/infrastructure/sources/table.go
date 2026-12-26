package sources

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// row is a line of the table by its columns' names; the first fault stays.
type row struct {
	at     map[string]int
	fields []string
	err    error
}

func (r *row) text(name string) string {
	i, ok := r.at[name]
	if !ok {
		r.fault(name, "no such column")
		return ""
	}
	return strings.TrimSpace(r.fields[i])
}

func (r *row) fault(name, what string) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: %s of %q: %s", ErrSource, name, r.fields[0], what)
	}
}

// number is a figure of the table; 0 for one left empty.
func (r *row) number(name string) float64 {
	s := r.text(name)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		r.fault(name, s)
	}
	return v
}

// rows are the lines of a table under its first, which names the columns.
func rows(file []byte) ([]*row, error) {
	lines, err := csv.NewReader(bytes.NewReader(file)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("%w: nothing in the table", ErrSource)
	}
	at := map[string]int{}
	for i, name := range lines[0] {
		at[name] = i
	}
	var out []*row
	for _, l := range lines[1:] {
		out = append(out, &row{at: at, fields: l})
	}
	return out, nil
}
