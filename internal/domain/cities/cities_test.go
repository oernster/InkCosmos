package cities

import (
	"slices"
	"testing"
)

func some() *Atlas {
	return New([]City{
		{Name: "São Alto", Plain: "sao alto", Zone: "A", Lat: -23, Long: -46, People: 900},
		{Name: "Port Alto", Plain: "port alto", Zone: "B", Lat: 51, Long: 179.9, People: 800},
		{Name: "Alton", Plain: "alton", Zone: "B", Lat: 10, Long: 10, People: 50},
		{Name: "Altona", Plain: "altona", Zone: "C", Lat: 0, Long: 0, People: 40},
	})
}

func names(of []City) (out []string) {
	for _, c := range of {
		out = append(out, c.Name)
	}
	return out
}

// FR-160: a name that starts with the letters comes before one with another word
// that does, however many people live there.
func TestCitiesAreFound(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string][]string{
		"alt": {"Alton", "Altona", "São Alto", "Port Alto"}, "ALTONA": {"Altona"}, " sao  a": {"São Alto"}, "zz": nil, " ": nil, "lto": nil,
	} {
		if got := names(some().Find(typed, 10)); !slices.Equal(got, want) {
			t.Errorf("%q finds %v, not %v", typed, got, want)
		}
	}
	for most, want := range map[int][]string{1: {"Alton"}, 2: {"Alton", "Altona"}, 3: {"Alton", "Altona", "São Alto"}} {
		if got := names(some().Find("alt", most)); !slices.Equal(got, want) {
			t.Errorf("at most %d are %v", most, got)
		}
	}
}

// FR-161: the nearest is found over the line where east meets west.
func TestTheNearestCity(t *testing.T) {
	t.Parallel()
	a := some()
	if got := a.Nearest(51, -179.9).Name; got != "Port Alto" {
		t.Errorf("nearest is %s", got)
	}
	if got := a.Nearest(4, 3).Name; got != "Altona" {
		t.Errorf("nearest is %s", got)
	}
	if a.Len() != 4 || len(a.All()) != 4 || len(a.Zones()) != 3 {
		t.Errorf("%d cities in %v", a.Len(), a.Zones())
	}
}
