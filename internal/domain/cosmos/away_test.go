package cosmos

import "testing"

// FR-121: a redshift of 0.1 is light that left 1.35 billion years ago; the
// distances are those a plain sum over the redshift gives for the same figures.
func TestDistanceByRedshift(t *testing.T) {
	t.Parallel()
	const billion = 1e9
	m := New()
	near(t, "how long ago", m.Ago(0.1)/billion, 1.35, 5e-3)
	for redshift, away := range map[float64]float64{0.1: 1.41587, 1.5: 14.61665} {
		near(t, "how far", m.Away(redshift)/billion, away, 1e-4)
	}
	near(t, "nothing", m.Away(0), 0, 1)
	for _, redshift := range []float64{0.001, 0.05, 0.4, 2, 6} {
		near(t, "there and back", m.Seen(m.Away(redshift)), redshift, 1e-6)
	}
}
