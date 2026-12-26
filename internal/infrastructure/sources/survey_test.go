package sources

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"

	"inkcosmos/internal/domain/galaxies"
)

// lines are a header of a FITS file.
func lines(of ...string) []byte {
	var out strings.Builder
	for _, l := range append(of, "END") {
		fmt.Fprintf(&out, "%-80s", l)
	}
	if past := out.Len() % fitsBlock; past > 0 {
		out.WriteString(strings.Repeat(" ", fitsBlock-past))
	}
	return []byte(out.String())
}

// measuredTable is a made-up table of the survey with a column before those read
// and one between them.
func measuredTable(rows ...Measured) []byte {
	const each = 3 + 8 + 2*4 + 8 + 8
	out := bytes.NewBuffer(lines("SIMPLE  =                    T"))
	out.Write(lines(
		fmt.Sprintf("NAXIS1  = %20d / bytes in a row", each), fmt.Sprintf("NAXIS2  = %20d", len(rows)), "TFIELDS =                    5",
		"TTYPE1  = 'NAME    '", "TFORM1  = '3A      '", "TTYPE2  = 'RA      '", "TFORM2  = 'D       '", "TTYPE3  = 'WEIGHTS '", "TFORM3  = '2E      '",
		"TTYPE4  = 'DEC     '", "TFORM4  = '1D      '", "TTYPE5  = 'Z       '", "TFORM5  = 'D       '",
	))
	for _, r := range rows {
		out.WriteString("abc")
		for _, v := range []any{r.Right, [2]float32{}, r.North, r.Redshift} {
			_ = binary.Write(out, binary.BigEndian, v)
		}
	}
	return out.Bytes()
}

// FR-120: the survey's tables are read as they are published.
func TestReadingTheSurvey(t *testing.T) {
	t.Parallel()
	want := []Measured{{10, 0.5, 0.1}, {350, -1, 1.5}}
	got, err := ReadMeasured(measuredTable(want...))
	if err != nil || len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("read %v: %v", got, err)
	}
}

func TestATableThatIsNotTheSurveys(t *testing.T) {
	t.Parallel()
	whole := string(measuredTable(Measured{10, 0.5, 0.1}))
	changed := func(old, now string) string { return strings.Replace(whole, old, now, 1) }
	for name, file := range map[string]string{
		"nothing": "", "one header": string(lines("SIMPLE  = T")), "cut short": whole[:len(whole)-1],
		"no rows told": changed("NAXIS2", "NAXIS3"), "less than none": changed("NAXIS2  =                    1", "NAXIS2  =                   -1"),
		"another column": changed("'DEC     '", "'DECL    '"), "a strange letter": changed("'2E      '", "'2Q      '"), "no form": changed("TFORM3", "TFORMS"),
		"a strange count": changed("'2E      '", "'xE      '"), "another width": changed("'2E      '", "'3E      '"),
	} {
		if _, err := ReadMeasured([]byte(file)); !errors.Is(err, ErrTable) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-120: a galaxy is on the map of each strip it lies in and near enough for;
// every one measured is counted.
func TestWhatIsInEachStrip(t *testing.T) {
	t.Parallel()
	all := make([][]Measured, galaxies.Sorts)
	all[galaxies.Galaxy] = []Measured{
		{0, 0.1, 0.1},   // in both
		{0, 1, 0.1},     // in the thicker alone
		{0, -0.1, 0.1},  // south of both
		{180, 0.1, 0.1}, // on the other side of the sky
		{0, 0.1, 0},     // no distance at all
	}
	all[galaxies.Quasar] = []Measured{{0, 0.1, 1}, {0, 0.1, 9}} // too far for the near one, too far for both
	s := SurveyOf(all, "Thanks")
	if s.Measured != 7 || s.Thanks != "Thanks" || len(s.Strips[0]) != 2 || len(s.Strips[1]) != 2 || s.Strips[1][1].Sort != galaxies.Quasar {
		t.Errorf("the survey is %+v", s)
	}
}
