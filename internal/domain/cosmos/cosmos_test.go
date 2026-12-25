package cosmos

import (
	"math"
	"testing"
)

func near(t *testing.T, what string, got, want, within float64) {
	t.Helper()
	if math.Abs(got-want) > within {
		t.Errorf("%s is %v, not %v to within %v", what, got, want, within)
	}
}

// NFR-ACCURATE-002: the age Planck 2018 gives, shares that add to 1 and a size
// that never falls.
func TestTheModelAgreesWithItsSource(t *testing.T) {
	t.Parallel()
	m := New()
	near(t, "the age of the universe", m.Now(), 13.79e9, 0.02e9)
	last := 0.0
	const samples = 2000
	for i := range samples {
		at := m.At(m.TimeAlong(float64(i) / (samples - 1)))
		near(t, "the sum of the shares", at.Radiation+at.Matter+at.Dark, 1, 1e-9)
		if at.Size <= last {
			t.Fatalf("the size falls to %v at %v years", at.Size, at.Years)
		}
		last = at.Size
	}
}

// FR-020 and FR-026: the figures at recombination and today, checked against a
// separate working of the model with 400,000 steps.
func TestFiguresAtATime(t *testing.T) {
	t.Parallel()
	m := New()
	r := m.At(380e3)
	near(t, "1/size at 380,000 years", 1/r.Size, 1076, 0.5)
	near(t, "the redshift", r.Redshift, 1075, 0.5)
	near(t, "the temperature", r.Temperature, 2932, 1)
	near(t, "matter's share", r.Matter, 0.76, 0.005)
	now := m.At(m.Now() * 2) // nothing after today is worked out
	if now.Size != 1 || now.Redshift != 0 || now.Temperature != Today || now.Years != m.Now() {
		t.Errorf("today is %+v", now)
	}
	// The exact formula for a universe of matter and radiation gives 50,466 years.
	near(t, "matter takes over", m.MatterRules(), 50466, 20)
	near(t, "dark energy takes over", m.DarkRules(), 10.3e9, 0.1e9)
	near(t, "the size today", m.YearsAt(1), m.Now(), 1)
}

// Doubling the steps changes no figure a reader sees.
func TestTheStepsAreFineEnough(t *testing.T) {
	t.Parallel()
	m := New()
	// The first hour, where matter and dark energy hardly count, has an exact
	// answer: the size grows with the square root of the age.
	a, b := m.At(Hour), m.At(4*Hour)
	near(t, "the growth over four hours", b.Size/a.Size, 2, 1e-4)
}

// FR-023: the events come in order; each finds itself and its neighbours.
func TestEventsAreInOrder(t *testing.T) {
	t.Parallel()
	m := New()
	events := m.Events()
	for i, e := range events {
		at, before, after := Around(events, e.Years)
		next := i + 1
		if next == len(events) {
			next = -1
		}
		if at != i || before != i-1 || after != next {
			t.Errorf("%s is %d with %d before and %d after", e.Name, at, before, after)
		}
	}
	at, before, after := Around(events, 1e6)
	if events[at].Key != "recombination" || before != at || events[after].Key != "dark-ages" {
		t.Errorf("a million years is after %d, between %d and %d", at, before, after)
	}
	if at, _, after := Around(events, events[0].Years/2); at != -1 || after != 0 {
		t.Errorf("before everything is %d, %d", at, after)
	}
}

// FR-021: the epochs follow one another from the first hour to today; the Dark
// Ages' end is not known closely.
func TestEpochsFollowOneAnother(t *testing.T) {
	t.Parallel()
	m := New()
	last := Hour
	for _, e := range m.Epochs() {
		if e.From != last || e.To <= e.From {
			t.Errorf("%s runs from %v to %v", e.Name, e.From, e.To)
		}
		last = e.To
	}
	if last != m.Now() || !m.Epochs()[1].About {
		t.Errorf("the epochs end at %v", last)
	}
}

// FR-022: a place on the line and its time are each other's.
func TestTheLineOfTime(t *testing.T) {
	t.Parallel()
	m := New()
	for _, along := range []float64{0, 0.25, 1} {
		near(t, "the place", m.Along(m.TimeAlong(along)), along, 1e-9)
	}
	if got := m.TimeAlong(-1); got != Hour {
		t.Errorf("left of the line is %v", got)
	}
	if m.Holds(Hour/2) || m.Holds(m.Now()*2) || !m.Holds(Hour) || !m.Holds(m.Now()) {
		t.Error("the charts hold the wrong times")
	}
}
