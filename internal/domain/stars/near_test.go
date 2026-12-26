package stars

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// FR-100: a star of the map is coloured by its class, else as a white dwarf or
// as one whose type is not listed.
func TestTheSortOfAStar(t *testing.T) {
	t.Parallel()
	for of, want := range map[string]string{
		"G2V": "G G2", "K2III": "K K2", "O9.5Ib": "O O9.5", "dM5  e": "M M5", "sdM4": "M M4", "m": "M M", "DA2": "D DA2", "DC:9": "D DC", "DA4.7": "D DA4.7", "D": "D D", "L7.5V": "LTY L7.5", "T1": "LTY T1", "Y0.5": "LTY Y0.5", "T": "? ", "": "? ", "pec": "? ",
	} {
		s, short := Star{Type: of, Light: 0.01}.Sort()
		if got := s.Letter() + " " + short; got != want {
			t.Errorf("%q is %q, not %q", of, got, want)
		}
	}
}

// FR-100, FR-105: the neighbours are the stars within reach, the nearest first,
// found by a word of either name.
func TestTheNeighbours(t *testing.T) {
	t.Parallel()
	c := New([]Star{{Name: "Bright", Type: "B1V", Away: 700}, {Name: "Far", Type: "M1V", Away: Near}, {Name: "Añil", Also: "Alpha¹ Ceti", Familiar: "Old Pal", Type: "", Away: 4}})
	if want := []int{2, 1}; !slices.Equal(c.Neighbours, want) {
		t.Errorf("the neighbours are %v", c.Neighbours)
	}
	if want := []Sort{Sort(M), Unlisted}; !slices.Equal(c.Sorts(), want) {
		t.Errorf("their sorts are %v", c.Sorts())
	}
	for typed, want := range map[string][]int{"ani": {2}, "ceti": {2}, "pal": {2}, "alpha c": {2}, "f": {1}, "bright": {}, "": {}} {
		if got := c.Find(typed); !slices.Equal(got, want) {
			t.Errorf("%q finds %v", typed, got)
		}
	}
	if i, ok := c.Named("Far"); i != 1 || !ok {
		t.Errorf("Far is in place %d", i)
	}
	if _, ok := c.Named("Bright"); ok {
		t.Error("a star out of reach is a neighbour")
	}
}

// FR-103: a star moves in a straight line at its speed, today being where it is
// listed; one of unknown speed is nowhere else.
func TestAStarMoves(t *testing.T) {
	t.Parallel()
	s := Star{Away: 5.01, Motion: Motion{At: Vec{3, 4, 0}, Way: Vec{0, 0, -0.012}, Known: true}}
	if at, away, ok := s.After(0); at != s.At || away != s.Away || !ok {
		t.Errorf("today it is at %v, %v away", at, away)
	}
	if at, away, ok := s.After(-1000); at != (Vec{3, 4, 12}) || away != 13 || !ok {
		t.Errorf("a thousand years ago it is at %v, %v away", at, away)
	}
	s.Known = false
	if _, _, ok := s.After(1000); ok {
		t.Error("a star of unknown speed is said to be somewhere")
	}
	if _, _, ok := s.After(0); !ok {
		t.Error("it is not there today")
	}
}

// FR-101: ten times as far is five magnitudes dimmer.
func TestAStarDims(t *testing.T) {
	t.Parallel()
	if m := (Star{Away: 4, Seen: -1.5}).Dimmed(40); math.Abs(m-3.5) > 1e-9 {
		t.Errorf("its magnitude is %v", m)
	}
}

func TestLandmarksAreNamedOnce(t *testing.T) {
	t.Parallel()
	if all := slices.Sorted(slices.Values(Landmarks)); len(slices.Compact(all)) != len(Landmarks) || strings.Contains(strings.Join(all, ""), "Gliese") {
		t.Errorf("the landmarks are %q", Landmarks)
	}
}
