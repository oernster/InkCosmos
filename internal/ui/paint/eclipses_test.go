package paint

import (
	"image"
	"math"
	"testing"

	"inkcosmos/internal/application"
)

// FR-181: the Moon and both of the Earth's shadows are whole, as large as the box
// is tall, however far north or south of the shadow's middle the Moon passes.
func TestTheShadowIsWhole(t *testing.T) {
	t.Parallel()
	const furthest, step, least = 5.8, 0.1, 1e-9
	for _, box := range []image.Rectangle{image.Rect(0, 100, 192, 215), image.Rect(66, 176, 1534, 1024)} {
		for up := -furthest; up <= furthest; up += step {
			of := application.Shadowed{Moon: true, Up: up, Full: 2.7, Part: 4.7}
			at := wholeShadow(box, of)
			top := math.Min(at.middle-of.Part*at.r, at.moon-at.r)
			bottom := math.Max(at.middle+of.Part*at.r, at.moon+at.r)
			if math.Abs(top-float64(box.Min.Y)) > least || math.Abs(bottom-float64(box.Max.Y)) > least {
				t.Errorf("%.1f to the north it reaches from %v to %v in %v", up, top, bottom, box)
			}
			if math.Abs(at.middle-at.moon-up*at.r) > least {
				t.Errorf("%.1f to the north the Moon is at %v, the shadow at %v", up, at.moon, at.middle)
			}
			if wide := 2 * of.Part * at.r; wide > float64(box.Dx()) {
				t.Errorf("%.1f to the north it is %v wide in %v", up, wide, box)
			}
		}
	}
}
