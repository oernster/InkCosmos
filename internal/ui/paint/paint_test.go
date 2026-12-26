package paint

import (
	"image/color"
	"testing"

	common "remarkablepro-common/ui/theme"

	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// FR-041: no planet's mark touches another's, even when the two are as close as
// they are ever drawn; Neptune and Pluto cross but never meet.
func TestMarksNeverTouch(t *testing.T) {
	t.Parallel()
	// The orbits' furthest and nearest points from the Sun, in au (NASA's
	// planetary fact sheets).
	reach := [planets.Bodies]struct{ nearest, furthest float64 }{
		{0.307, 0.467}, {0.718, 0.728}, {0.983, 1.017}, {1.381, 1.666}, {4.950, 5.457}, {9.014, 10.124}, {18.267, 20.063}, {29.887, 30.474},
	}
	full := float64(layout.MapRoom(layout.Landscape.Solar.Map).Dx()) / 2
	for _, v := range []planets.View{planets.Inner, planets.Outer, planets.Orrery} {
		in := marksIn[v]
		last, out := in.sun, 0.0
		for _, b := range v.Bodies() {
			near, far := planets.Ring(b), planets.Ring(b)
			if v != planets.Orrery {
				if b == planets.Pluto {
					break
				}
				near, far = reach[b].nearest*planets.AU/v.Reach(), reach[b].furthest*planets.AU/v.Reach()
			}
			if gap := (near-out)*full - last - in.of[b]; gap <= 0 {
				t.Errorf("view %d: the mark of %s can touch the one inside it by %.1f px", v, b, -gap)
			}
			last, out = in.of[b], far
		}
	}
}

// A line cut into dashes keeps to the line and leaves gaps.
func TestDashes(t *testing.T) {
	t.Parallel()
	got := dashes(line{{0, 0}, {10, 0}, {100, 0}})
	if len(got) != 3 || got[0][0] != [2]float64{0, 0} || len(got[0]) != 3 || got[0][2] != [2]float64{16, 0} || got[1][0] != [2]float64{30, 0} {
		t.Errorf("the dashes are %v", got)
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
