package cosmos

import (
	"math"
	"testing"
)

// FR-141: the model goes on from today without a step, slowly at first and then
// by the same part of itself in each stretch of time.
func TestTheUniverseAhead(t *testing.T) {
	t.Parallel()
	m := New()
	near(t, "today's size", m.After(0).Size, 1, 1e-12)
	near(t, "today's heat", m.After(0).Temperature, Today, 1e-12)
	const little = 1e6
	past, next := m.At(m.Now()-little), m.After(little)
	near(t, "the growth either side of today", (next.Size-1)/(1-past.Size), 1, 1e-2)
	soon := m.After(1e9)
	near(t, "the size in a billion years", soon.Size, 1.0702, 1e-4)
	near(t, "its heat", soon.Temperature, 2.5467, 1e-4)
	a, b, c := m.After(60e9).Size, m.After(80e9).Size, m.After(Ahead).Size
	near(t, "steady growth", c/b, b/a, 1e-3)
	last := 0.0
	for years := 0.0; years <= Ahead; years += Ahead / 50 {
		at := m.After(years)
		if at.Size <= last || math.Abs(at.Radiation+at.Matter+at.Dark-1) > 1e-9 || at.Years != m.Now()+years {
			t.Errorf("in %g years: %+v", years, at)
		}
		last = at.Size
	}
}

// FR-140: what lies ahead is in order within the ages, which follow one another;
// what no measurement supports comes last.
func TestWhatLiesAhead(t *testing.T) {
	t.Parallel()
	ages := Ages()
	for i, a := range ages[1:] {
		if a.From != ages[i].To || a.To <= a.From {
			t.Errorf("%s runs from %g to %g", a.Name, a.From, a.To)
		}
	}
	seen, last := map[string]bool{}, Coming{}
	for _, e := range Comings() {
		if e.Years <= last.Years || e.Years > ages[len(ages)-1].To || seen[e.Key] || e.When == "" || last.Hypothetical && !e.Hypothetical {
			t.Errorf("%s at %g after %s", e.Name, e.Years, last.Name)
		}
		seen[e.Key], last = true, e
	}
	for key, want := range map[string]bool{"red-giant": false, "protons": true} {
		for _, e := range Comings() {
			if e.Key == key && e.Hypothetical != want {
				t.Errorf("%s is hypothetical: %v", e.Name, e.Hypothetical)
			}
		}
	}
}
