package sources

import (
	"errors"
	"testing"

	"inkcosmos/internal/domain/planets"
)

// still is a made-up ephemeris where every planet keeps its place except one that
// drifts so many kilometres in half the years held.
func still(t *testing.T, drift float64, without int) Ephemeris {
	t.Helper()
	all := []made{{body: sun, centre: sunAndAll}, {body: earth, centre: earthAndMoon, at: [planets.Axes]float64{100}}}
	if without != moon {
		all = append(all, made{body: moon, centre: earthAndMoon, at: [planets.Axes]float64{100, 384000}, drift: drift})
	}
	for b := range planets.Bodies {
		if int(b) != without {
			all = append(all, made{body: int(b) + 1, centre: sunAndAll, at: [planets.Axes]float64{1000 * float64(b+1)}, drift: drift})
		}
	}
	e, err := ReadEphemeris(spk(chebyshev, all...))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// NFR-ACCURATE-001: a planet that cannot be kept closely stops the atlas being
// made; so does one the source has not.
func TestFitting(t *testing.T) {
	t.Parallel()
	const none = -1
	e := still(t, 0, none)
	got, err := e.Fit()
	if err != nil || got.Worst[planets.Mars] > steps {
		t.Errorf("fitted within %v: %v", got.Worst, err)
	}
	refs, err := e.References()
	if err != nil || len(refs) != each*(int(planets.Bodies)+1) || refs[0].At.X != 1000 {
		t.Errorf("%d references: %v", len(refs), err)
	}
	broken := still(t, 0, int(planets.Venus))
	if _, err := broken.Fit(); !errors.Is(err, ErrSource) {
		t.Errorf("fits without Venus: %v", err)
	}
	if _, err := broken.References(); !errors.Is(err, ErrSource) {
		t.Errorf("refers to no Venus: %v", err)
	}
	moonless := still(t, 0, moon)
	if _, err := moonless.Fit(); !errors.Is(err, ErrSource) {
		t.Errorf("fits without the Moon: %v", err)
	}
	if _, err := moonless.References(); !errors.Is(err, ErrSource) {
		t.Errorf("refers to no Moon: %v", err)
	}
	// Half way through the years held the made-up planets jump back.
	const jump = 1e8
	if _, err := still(t, jump, none).Fit(); !errors.Is(err, ErrFar) {
		t.Errorf("a planet that jumps is kept: %v", err)
	}
}
