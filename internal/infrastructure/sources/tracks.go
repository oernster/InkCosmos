package sources

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"inkcosmos/internal/domain/lives"
)

// What the archive of tracks holds: a file for each star, those of plain helium
// stars in another folder. The rows of a file are numbered from 1 and the numbers
// of those that mark a stage are in its head.
const (
	hydrogenStars = "/Hydrogen/"
	macCopies     = "__MACOSX" // what its maker's computer left in it
	trackFile     = ".eep"
	headLines     = 12
	kindLine      = 7 // the star's mass and kind, its last word
	marksLine     = 8
	namesLine     = 11
	largestTrack  = 1 << 24
	great         = "high-mass"
)

// The rows that mark a stage, by their numbers in every file that has them.
var marked = map[int]lives.Mark{
	settledRow: lives.Settled, 353: lives.Halfway, 454: lives.Spent, 554: lives.Climbing,
	605: lives.Brightest, heliumRow: lives.Helium, 707: lives.Burnt, 808: lives.Shells, 1409: lives.Last,
}

const (
	// settledRow is where a track is read from, as its makers say.
	settledRow = 202
	// heliumRow is the last of a star too small to light helium.
	heliumRow = 631
)

// ReadTracks reads the archive of METISSE's sample tracks for the stars that start
// with hydrogen.
func ReadTracks(file []byte) (all []lives.Track, err error) {
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	for _, f := range archive.File {
		if !strings.Contains(f.Name, hydrogenStars) || strings.Contains(f.Name, macCopies) || !strings.HasSuffix(f.Name, trackFile) {
			continue
		}
		t, err := readTrack(f)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrSource, f.Name, err)
		}
		all = append(all, t)
	}
	return all, nil
}

func readTrack(f *zip.File) (lives.Track, error) {
	in, err := f.Open()
	if err != nil {
		return lives.Track{}, err
	}
	defer in.Close()
	body, err := io.ReadAll(io.LimitReader(in, largestTrack))
	if err != nil {
		return lives.Track{}, err
	}
	return parseTrack(string(body))
}

func parseTrack(body string) (t lives.Track, err error) {
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) < headLines+settledRow {
		return t, fmt.Errorf("%d lines", len(lines))
	}
	word := func(line int) []string { return strings.Fields(strings.TrimPrefix(lines[line], "#")) }
	head := word(kindLine)
	if t.Mass, err = strconv.ParseFloat(head[0], 64); err != nil {
		return t, err
	}
	points, err := trackPoints(lines[headLines:], word(namesLine))
	if err != nil {
		return t, err
	}
	marks := word(marksLine)[1:] // after its name
	ended := 0
	kept := forward(points[settledRow-1:])
	for _, m := range marks {
		if ended, err = strconv.Atoi(m); err != nil || ended > len(points) {
			return t, fmt.Errorf("a stage at row %s of %d", m, len(points))
		}
		if mark, ok := marked[ended]; ok {
			// A row given up for a later one has its stage at the first kept.
			at := slices.IndexFunc(kept, func(p trackRow) bool { return p.number >= ended })
			if n := len(t.Stages); n == 0 || kept[at].Age > t.Stages[n-1].Age {
				t.Stages = append(t.Stages, lives.Stage{Mark: mark, Age: kept[at].Age})
			}
		}
	}
	for _, p := range kept {
		t.Points = append(t.Points, p.Point)
	}
	switch {
	case head[len(head)-1] == great:
		t.Kind = lives.Great
	case ended != heliumRow:
		t.Kind = lives.Middling
	}
	return t, nil
}

// trackRow is a point with its number in its file.
type trackRow struct {
	lives.Point
	number int
}

// trackPoints reads the rows by the names of their columns.
func trackPoints(lines, names []string) ([]trackRow, error) {
	columns := []string{"star_age", "star_mass", "log_L", "log_Teff", "log_R"}
	at := make([]int, len(columns))
	for i, c := range columns {
		if at[i] = slices.Index(names, c); at[i] < 0 {
			return nil, fmt.Errorf("no column %s", c)
		}
	}
	out := make([]trackRow, len(lines))
	for i, line := range lines {
		cells := strings.Fields(line)
		if len(cells) != len(names) {
			return nil, fmt.Errorf("row %d has %d columns", i+1, len(cells))
		}
		var v [5]float64
		for c := range columns {
			n, err := strconv.ParseFloat(cells[at[c]], 64)
			if err != nil {
				return nil, err
			}
			v[c] = n
		}
		ten := func(power float64) float64 { return math.Pow(10, power) }
		out[i] = trackRow{lives.Point{Age: v[0], Mass: v[1], Light: ten(v[2]), Surface: ten(v[3]), Width: ten(v[4])}, i + 1}
	}
	return out, nil
}

// forward is the rows in the order of their ages. The ages of some tracks step
// back where two parts of them were joined; the later rows then stand for those
// before them that are not younger.
func forward(all []trackRow) (out []trackRow) {
	for _, r := range all {
		for len(out) > 0 && out[len(out)-1].Age >= r.Age {
			out = out[:len(out)-1]
		}
		out = append(out, r)
	}
	return out
}
