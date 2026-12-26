package paint

import (
	"errors"
	"image"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
)

// FR-114: a photograph that cannot be read is said to be so and logged; the
// page's controls are there all the same.
func TestAPhotographThatCannotBeRead(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		log := &commonkit.Log{}
		gone := Pictures{Read: func(string, bool) (image.Image, error) { return nil, errors.New("torn") }, Log: log}
		p := New(g, fonts, screens.About{}, gone)
		one := application.PhotographPage{Key: "kettle", Name: "Kettle Nebula", Credit: "Picture: Somebody, CC0.", Turning: application.Turning{Place: "1 of 1"}}
		for name, d := range map[string]Drawn{
			"the gallery": p.Gallery(application.GalleryPage{Cells: []application.Cell{{Key: "kettle", Name: "Kettle Nebula"}}}, ""),
			"one nebula":  p.Photograph(one, "", ""),
			"filled":      p.Filled(one),
		} {
			if len(d.Spots) == 0 || len(d.Cut) != 0 {
				t.Errorf("%s: %d controls, cutting %q", name, len(d.Spots), d.Cut)
			}
		}
		if !log.Says("torn") {
			t.Error("nothing is logged")
		}
	}
}
