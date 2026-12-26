package sources

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/galaxies"
)

// ErrTable is a file that is no table of galaxies.
var ErrTable = errors.New("not a table of galaxies")

// A FITS file is made of blocks, each part of it starting on a new one. A header
// is lines of one width, with a keyword in the first letters of each and what it
// is from a place further on.
const (
	fitsBlock = 2880
	fitsLine  = 80
	fitsKey   = 8
	fitsValue = 10
	fitsEnd   = "END"
	fitsNote  = "/"
)

// wide is how many bytes a value of each letter of a FITS table takes.
var wide = map[byte]int{'D': 8, 'E': 4, 'K': 8, 'J': 4, 'I': 2, 'B': 1, 'L': 1, 'A': 1}

// header reads a header of a FITS file, answering what follows its last block.
func header(file []byte) (of map[string]string, rest []byte, err error) {
	of = map[string]string{}
	for len(file) >= fitsBlock {
		block := string(file[:fitsBlock])
		file = file[fitsBlock:]
		for at := 0; at < fitsBlock; at += fitsLine {
			line := block[at : at+fitsLine]
			key := strings.TrimSpace(line[:fitsKey])
			if key == fitsEnd {
				return of, file, nil
			}
			value, _, _ := strings.Cut(line[fitsValue:], fitsNote)
			of[key] = strings.TrimSpace(strings.Trim(strings.TrimSpace(value), "'"))
		}
	}
	return nil, nil, fmt.Errorf("%w: its header has no end", ErrTable)
}

// Measured is a galaxy as the survey has it, its place in degrees.
type Measured struct{ Right, North, Redshift float64 }

// ReadMeasured reads one of the survey's tables: a FITS file whose second part is
// a table with the columns RA, DEC and Z.
func ReadMeasured(file []byte) ([]Measured, error) {
	_, rest, err := header(file)
	if err != nil {
		return nil, err
	}
	of, rest, err := header(rest)
	if err != nil {
		return nil, err
	}
	number := func(key string) int {
		n, fault := strconv.Atoi(of[key])
		if fault != nil || n < 0 {
			err = fmt.Errorf("%w: its %s is %q", ErrTable, key, of[key])
			return 0
		}
		return n
	}
	each, rows, columns := number("NAXIS1"), number("NAXIS2"), number("TFIELDS")
	at, starts := map[string]int{}, 0
	for i := 1; i <= columns && err == nil; i++ {
		n := strconv.Itoa(i)
		form := of["TFORM"+n]
		if form == "" || wide[form[len(form)-1]] == 0 {
			return nil, fmt.Errorf("%w: column %d is %q", ErrTable, i, form)
		}
		if form == "D" || form == "1D" {
			at[of["TTYPE"+n]] = starts
		}
		many := 1
		if form = form[:len(form)-1]; form != "" {
			if many, err = strconv.Atoi(form); err != nil {
				return nil, fmt.Errorf("%w: column %d: %w", ErrTable, i, err)
			}
		}
		starts += many * wide[of["TFORM"+n][len(of["TFORM"+n])-1]]
	}
	if err != nil {
		return nil, err
	}
	right, hasRight := at["RA"]
	north, hasNorth := at["DEC"]
	shift, hasShift := at["Z"]
	if !hasRight || !hasNorth || !hasShift || starts != each || each == 0 || rows > len(rest)/each {
		return nil, fmt.Errorf("%w: %d rows of %d bytes, columns of %d", ErrTable, rows, each, starts)
	}
	out := make([]Measured, rows)
	for i := range out {
		row := rest[i*each:]
		value := func(at int) float64 { return math.Float64frombits(binary.BigEndian.Uint64(row[at:])) }
		out[i] = Measured{value(right), value(north), value(shift)}
	}
	return out, nil
}

// SurveyOf puts together what the survey measured, a table to each sort in order: how many in all
// and those in each strip near enough to be on its map (FR-120).
func SurveyOf(all [][]Measured, thanks string) galaxies.Survey {
	model := cosmos.New()
	s := galaxies.Survey{Strips: make([][]galaxies.Dot, len(galaxies.Strips)), Thanks: thanks}
	for sort, of := range all {
		s.Measured += len(of)
		for _, m := range of {
			turn, in := galaxies.Turned(m.Right)
			if !in || m.North < 0 || m.Redshift <= 0 {
				continue
			}
			away := math.NaN()
			for i, strip := range galaxies.Strips {
				if m.North >= strip.Thick {
					continue
				}
				if math.IsNaN(away) {
					away = model.Away(m.Redshift)
				}
				if away < strip.Out {
					s.Strips[i] = append(s.Strips[i], galaxies.Dot{Turn: turn, Redshift: m.Redshift, Sort: galaxies.Sort(sort)})
				}
			}
		}
	}
	return s
}
