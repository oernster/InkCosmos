package sources

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"inkcosmos/internal/domain/lives"
)

// written is a made-up track file of so many rows a million years apart, the age
// of each changed by aged.
func written(kind string, stages string, rows int, aged func(row int, age float64) float64) string {
	var out strings.Builder
	for range kindLine {
		out.WriteString("# words\n")
	}
	fmt.Fprintf(&out, "# 1.5E+00 %d 8 7 NO %s\n# EEPs: %s\n# ----\n# 1 2 3 4 5 6\n# star_age star_mass other log_L log_Teff log_R\n", rows, kind, stages)
	for i := range rows {
		fmt.Fprintf(&out, "  %g 1.4 7 2.0 3.0 -1.0\n", aged(i+1, float64(i+1)*1e6))
	}
	return out.String()
}

func steady(_ int, age float64) float64 { return age }

func zipped(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

const oneTrack = "sample/Hydrogen/H/a_history.data.eep"

func read(t *testing.T, body string) lives.Track {
	t.Helper()
	all, err := ReadTracks(zipped(t, map[string]string{oneTrack: body, "sample/Helium/b.eep": "x", "__MACOSX/sample/Hydrogen/H/._a.eep": "x", "sample/Hydrogen/H/notes.txt": "x"}))
	if err != nil || len(all) != 1 {
		t.Fatalf("%d tracks: %v", len(all), err)
	}
	return all[0]
}

// FR-080: a track starts where the star settles to burning hydrogen and has the
// stages its file names.
func TestReadingATrack(t *testing.T) {
	t.Parallel()
	got := read(t, written("low-mass", "1 202 353 454 605 631 808", 808, steady))
	if got.Mass != 1.5 || got.Kind != lives.Middling || len(got.Points) != 808-202+1 || len(got.Stages) != 6 {
		t.Fatalf("%v Suns of kind %d with %d points and %v", got.Mass, got.Kind, len(got.Points), got.Stages)
	}
	if p := got.Points[0]; p.Age != 202e6 || p.Mass != 1.4 || p.Light != 100 || p.Surface != 1000 || math.Abs(p.Width-0.1) > 1e-12 {
		t.Errorf("it starts at %+v", p)
	}
	if s := got.Stages[3]; s != (lives.Stage{Mark: lives.Brightest, Age: 605e6}) {
		t.Errorf("the fourth stage is %+v", s)
	}
	for kind, want := range map[string]lives.Kind{"low-mass": lives.Small, "high-mass": lives.Great} {
		if got := read(t, written(kind, "1 202 631", 631, steady)); got.Kind != want {
			t.Errorf("%s: kind %d", kind, got.Kind)
		}
	}
}

// Rows older than one that follows them are left out; a stage that falls on one
// comes at the first kept after it, else not at all when it would be the last
// stage again.
func TestATrackWhoseAgesStepBack(t *testing.T) {
	t.Parallel()
	back := func(row int, age float64) float64 {
		if row >= 340 && row < 360 {
			return age + 100e6
		}
		return age
	}
	got := read(t, written("low-mass", "202 353 454 808", 808, back))
	for i, p := range got.Points[1:] {
		if p.Age <= got.Points[i].Age {
			t.Fatalf("point %d is %v after %v", i+1, p.Age, got.Points[i].Age)
		}
	}
	if len(got.Points) != 808-202+1-20 || got.Stages[1] != (lives.Stage{Mark: lives.Halfway, Age: 360e6}) {
		t.Errorf("%d points with %v", len(got.Points), got.Stages)
	}
	got = read(t, written("low-mass", "202 353 454 808", 808, func(row int, age float64) float64 {
		if row >= 340 && row < 455 {
			return age + 200e6
		}
		return age
	}))
	if len(got.Stages) != 3 || got.Stages[2].Mark != lives.Shells {
		t.Errorf("the stages are %v", got.Stages)
	}
}

func TestTracksThatCannotBeRead(t *testing.T) {
	t.Parallel()
	whole := written("low-mass", "202 353", 400, steady)
	for name, body := range map[string]string{
		"nothing": "", "no mass": strings.Replace(whole, "1.5E+00", "heavy", 1), "a column gone": strings.Replace(whole, "log_R", "log_X", 1),
		"a row cut short": whole[:len(whole)-6], "a word for a figure": strings.Replace(whole, "2.0", "dim", 1),
		"a stage past the end": strings.Replace(whole, "353", "900", 1), "a stage of words": strings.Replace(whole, "353", "last", 1),
	} {
		if _, err := ReadTracks(zipped(t, map[string]string{oneTrack: body})); !errors.Is(err, ErrSource) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := ReadTracks([]byte("not a zip")); !errors.Is(err, ErrSource) {
		t.Errorf("no archive: %v", err)
	}
}
