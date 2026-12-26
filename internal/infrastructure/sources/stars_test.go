package sources

import (
	"bytes"
	"compress/gzip"
	"errors"
	"math"
	"strings"
	"testing"
)

// listed packs lines of a made-up star catalogue as the real one is.
func listed(t *testing.T, lines ...string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := w.Write([]byte("id,hip,proper,gl,comp,comp_primary,spect,dist,mag,lum\n" + strings.Join(lines, "\n"))); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// FR-130: the stars within reach or bright enough are kept, the brightest first,
// each by the best name it has.
func TestReadingTheStars(t *testing.T) {
	t.Parallel()
	got, err := ReadStars(listed(t,
		"0,,Sol,,1,0,G2V,0,-26.7,1",
		"1,11,,,1,1,K2III,100,6.4,50", // far but seen by eye
		"2,12,Ash,,1,2,A1V,2,-1.4,25",
		"3,,,Gl 1B,2,2,DA2,2,8.4,0.002",
		"4,,,Gl 9,1,4,M5V,5,11,0.001",
		"5,15,,,1,5,G5V,100,7,1",        // far and faint
		"6,16,,,1,6,B0Ia,100000,5,9999", // nobody knows how far
		"7,17,,,2,1,F0V,10,6,4",         // its companion has no name of its own
	))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Name)
	}
	if want := "Ash|HIP 17|HIP 11|Ash B|Gl 9"; strings.Join(names, "|") != want {
		t.Errorf("the stars are %q", names)
	}
	if ash := got[0]; ash.Type != "A1V" || ash.Light != 25 || math.Abs(ash.Away-2*lightYears) > 1e-9 {
		t.Errorf("the brightest is %+v", ash)
	}
}

func TestStarsThatCannotBeRead(t *testing.T) {
	t.Parallel()
	whole := listed(t, "1,11,,,1,1,K2III,100,6.4,50")
	for name, file := range map[string][]byte{
		"not packed":      []byte("id,hip"),
		"cut short":       whole[:len(whole)-9],
		"nothing in it":   listed(t),
		"no such figure":  listed(t, "1,11,,,1,1,K2III,far,6.4,50"),
		"a broken number": listed(t, "1,11,,,B,1,K2III,1,6.4,50"),
	} {
		if _, err := ReadStars(file); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
