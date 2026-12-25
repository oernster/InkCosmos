package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/planets"
)

// NFR-COLOUR-001: whatever the atlas draws is black, white, a grey or one of
// the seven pure hues; no two ways of finding planets share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	name := func(c color.RGBA) string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }
	all := []color.RGBA{White, Black, Marker, Note, Idle, Line, Orbit, Size, Radiation, Matter, Dark, Sun, Star, World}
	all = append(append(all, Epochs...), Lights...)
	for b := range planets.Bodies {
		all = append(all, Body(b))
	}
	var ways []string
	for w := range exoplanets.Ways {
		all = append(all, Way(w))
		if n := name(Way(w)); slices.Contains(ways, n) {
			t.Errorf("two ways of finding planets are %s", n)
		} else {
			ways = append(ways, n)
		}
	}
	for _, c := range all {
		if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, name(c)) {
			t.Errorf("%s is neither a grey nor a pure hue", name(c))
		}
	}
}
