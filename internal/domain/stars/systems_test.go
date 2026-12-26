package stars

import (
	"strings"
	"testing"
)

// FR-106: stars that stand together share a line for each name they share, the
// familiar name in brackets.
func TestTheLinesOfASystem(t *testing.T) {
	t.Parallel()
	centauri := []Star{{Name: "Proxima Centauri"}, {Name: "Rigil Kentaurus", Familiar: "Alpha Centauri A"}, {Name: "Toliman", Familiar: "Alpha Centauri B"}}
	for want, c := range map[string]struct {
		of    []Star
		short bool
	}{
		"Proxima Centauri|Rigil Kentaurus (Alpha Centauri A)|Toliman (Alpha Centauri B)": {of: centauri},
		"Proxima Centauri|Alpha Centauri A, B":                                           {of: centauri, short: true},
		"Ran (Epsilon Eridani)":                                                          {of: []Star{{Name: "Ran", Familiar: "Epsilon Eridani"}}, short: true},
		"Sirius A, B":                                                                    {of: []Star{{Name: "Sirius"}, {Name: "Sirius B"}}},
		"Gliese 65A, B":                                                                  {of: []Star{{Name: "Gliese 65A"}, {Name: "Gliese 65B"}}},
		"Gliese 473A, B (Wolf 424)":                                                      {of: []Star{{Name: "Gliese 473A", Familiar: "Wolf 424 A"}, {Name: "Gliese 473B", Familiar: "Wolf 424 B"}}},
		"Epsilon Indi A, Ba, Bb":                                                         {of: []Star{{Name: "Epsilon Indi"}, {Name: "Epsilon Indi Ba"}, {Name: "Epsilon Indi Bb"}}},
		"Gliese 412B":                                                                    {of: []Star{{Name: "Gliese 412B"}}},
		"Gliese 752A|Gliese 752B (VB 10)":                                                {of: []Star{{Name: "Gliese 752A"}, {Name: "Gliese 752B", Familiar: "VB 10"}}},
	} {
		if got := strings.Join(Lines(c.of, c.short), "|"); got != want {
			t.Errorf("%q is written %q", want, got)
		}
	}
}

func TestWhatAStarIsCalled(t *testing.T) {
	t.Parallel()
	alone, beside := Star{Name: "Rigil Kentaurus", Familiar: "Alpha Centauri A", Light: 1}, Star{Name: "Proxima Centauri", Main: "Rigil Kentaurus"}
	if alone.Full() != "Rigil Kentaurus (Alpha Centauri A)" || beside.Full() != "Proxima Centauri" {
		t.Errorf("they are called %q and %q", alone.Full(), beside.Full())
	}
	if alone.System() != beside.System() || !alone.Lit() || beside.Lit() {
		t.Error("they are not together or the light of one is wrong")
	}
}
