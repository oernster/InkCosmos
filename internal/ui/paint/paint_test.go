package paint

import (
	"image/color"
	"math"
	"testing"

	common "remarkablepro-common/ui/theme"

	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// FR-042: in the nearest view no planet's mark touches another's, even when the
// two are as close as their orbits ever come.
func TestTheNearestMarksNeverTouch(t *testing.T) {
	t.Parallel()
	// The orbits' furthest and nearest points from the Sun, in au (NASA's
	// planetary fact sheets).
	orbits := []struct {
		body            planets.Body
		nearest, widest float64
	}{{planets.Mercury, 0.307, 0.467}, {planets.Venus, 0.718, 0.728}, {planets.Earth, 0.983, 1.017}, {planets.Mars, 1.381, 1.666}}
	sun, of := sizes(planets.Mars)
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		// The smaller of two dates' maps, with room round the widest orbit.
		const clear = 60
		box := g.Pair.Maps[0]
		scale := float64(min(box.Dy(), g.Solar.Map.Dy())-clear) / 2 / 1.7
		last, reach := sun, 0.0
		for _, o := range orbits {
			if gap := (o.nearest-reach)*scale - last - of[o.body]; gap <= 0 {
				t.Errorf("%s: the mark of %s can touch the one inside it by %.0f px", g.Layout, o.body, math.Abs(gap))
			}
			last, reach = of[o.body], o.widest
		}
	}
}

// NFR-COLOUR-002: black is the ink that stands out more on every colour that
// carries words without a white edge.
func TestWordsStandOutOnTheirColours(t *testing.T) {
	t.Parallel()
	for _, c := range append([]color.RGBA{theme.White}, theme.Epochs...) {
		if black, white := common.Contrast(theme.Black, c), common.Contrast(theme.White, c); black <= white {
			t.Errorf("black on %v has %.1f, white %.1f", c, black, white)
		}
	}
}
