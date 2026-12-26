package sources

import (
	"bytes"
	"compress/gzip"
	"errors"
	"math"
	"strings"
	"testing"
)

// starColumns are those read; a made-up line has the first ten and is given the rest.
const starColumns = "id,hip,proper,gl,comp,comp_primary,spect,dist,mag,lum,x,y,z,vx,vy,vz,rv,bayer,flam,con\n"

// unplaced ends a line with no place, motion or place in a constellation.
const unplaced = ",0,0,0,0,0,0,0,,,"

// listed packs lines of a made-up star catalogue as the real one is.
func listed(t *testing.T, lines ...string) []byte {
	t.Helper()
	return packedAs(t, starColumns+strings.Join(lines, "\n"))
}

// packedAs is a table packed as the star catalogue is.
func packedAs(t *testing.T, table string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := w.Write([]byte(table)); err != nil {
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
	got, err := readStars(listed(t,
		"0,,Sol,,1,0,G2V,0,-26.7,1"+unplaced,
		"1,11,,,1,1,K2III,100,6.4,50"+unplaced, // far but seen by eye
		"2,12,Ash,,1,2,A1V,2,-1.4,25"+unplaced,
		"3,,,Gl 1B,2,2,DA2,2,8.4,0.002"+unplaced,
		"4,,,Gl 9,1,4,M5V,5,11,0.001"+unplaced,
		"5,15,,,1,5,G5V,100,7,1"+unplaced,        // far and faint
		"6,16,,,1,6,B0Ia,100000,5,9999"+unplaced, // nobody knows how far
		"7,17,,,2,1,F0V,10,6,4"+unplaced,         // its companion has no name of its own
	))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Name)
	}
	if want := "Ash|HIP 17|HIP 11|Ash B|Gliese 9"; strings.Join(names, "|") != want {
		t.Errorf("the stars are %q", names)
	}
	if ash := got[0]; ash.Type != "A1V" || ash.Light != 25 || math.Abs(ash.Away-2*lightYears) > 1e-9 {
		t.Errorf("the brightest is %+v", ash)
	}
}

func TestStarsThatCannotBeRead(t *testing.T) {
	t.Parallel()
	whole := listed(t, "1,11,,,1,1,K2III,100,6.4,50"+unplaced)
	for name, file := range map[string][]byte{
		"not packed":      []byte("id,hip"),
		"cut short":       whole[:len(whole)-9],
		"nothing in it":   listed(t),
		"no such column":  packedAs(t, strings.Replace(starColumns, "dist", "far", 1)+"1,11,,,1,1,K2III,100,6.4,50"+unplaced),
		"no such figure":  listed(t, "1,11,,,1,1,K2III,far,6.4,50"+unplaced),
		"a broken number": listed(t, "1,11,,,B,1,K2III,1,6.4,50"+unplaced),
	} {
		if _, err := readStars(file); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-103: a star's place is turned to the Galaxy's axes; one whose speed towards
// the Sun is not listed moves with its main star, else its motion is not known.
func TestAStarsMotion(t *testing.T) {
	t.Parallel()
	got, err := readStars(listed(t,
		"1,,Ash,,1,1,G2V,1,1,1,-0.0548755604,-0.8734370902,-0.4838350155,0.001,0,0,9,,,",
		"2,,,,2,1,M5V,1,2,1,0,0,1,0,0,0.5,0,,,",
		"3,,,Gl 9,1,3,M5V,1,3,1,0,0,1,0,0,0.5,0,,,",
	))
	if err != nil {
		t.Fatal(err)
	}
	ash, beside, alone := got[0], got[1], got[2]
	if off := ash.At[0] - lightYears; math.Abs(off) > 1e-6 || math.Abs(ash.At[1]) > 1e-6 || !ash.Known {
		t.Errorf("the star towards the middle of the Galaxy is at %v", ash.At)
	}
	if beside.Name != "Ash B" || beside.Way != ash.Way || !beside.Known || beside.At == ash.At {
		t.Errorf("the companion is %+v", beside)
	}
	if alone.Known {
		t.Error("a star with no listed speed is said to have one")
	}
}

// FR-105: the names a star goes by, the best first.
func TestStarNames(t *testing.T) {
	t.Parallel()
	const middle = ",G2V,1,1,1,0,0,0,0,0,0,0,"
	got, err := readStars(listed(t,
		"1,11,Rigil,Gl 559A,1,1"+middle+"Alp-1,,Cen",
		"2,,,Gl 71,1,2"+middle+"Tau,52,Cet",
		"3,,,Gl 820A,1,3"+middle+",61,Cyg",
		"4,,,Gl 820B,2,3"+middle+",61,Cyg",
		"5,,,Gl 71B,2,2"+middle+",,Cet",
		"6,,,GJ 1002,1,6"+middle+"q,,Cet",
		"7,17,,,1,7"+middle+"Alp,,",
	))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Name+"/"+s.Also)
	}
	if want := "Rigil/Alpha¹ Centauri|Tau Ceti/Gliese 71|61 Cygni/Gliese 820A|61 Cygni B/Gliese 820B|Tau Ceti B/Gliese 71B|GJ 1002/|HIP 17/"; strings.Join(names, "|") != want {
		t.Errorf("the names are %q", names)
	}
}
