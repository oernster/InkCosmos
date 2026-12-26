package layout

import (
	"image"
	"testing"

	"inkcosmos/internal/domain/stars"
)

// Nothing on the pages of the kinds of star lies on anything else.
func TestThePartsOfTheKindsStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name, k := string(g.Layout), g.Kinds
		page := image.Rect(Margin, HeadRule, g.Right(), g.Foot())
		apart(t, name+" chart", page, join([]image.Rectangle{k.All.Chart}, k.All.Classes, k.All.Groups)...)
		apart(t, name+" class", page, k.Class.Strip, k.Class.Arrows[0], k.Class.Arrows[1])
		apart(t, name+" kind", page, k.Kind.Box, k.Kind.Arrows[0], k.Kind.Arrows[1])
		apart(t, name+" kind lit up", page, k.Kind.Chart, k.Kind.Lit.Arrows[0], k.Kind.Lit.Arrows[1])
		apart(t, name+" white dwarf", page, k.Kind.Dwarfs, k.Kind.Beside, k.Kind.Lit.Arrows[0], k.Kind.Lit.Arrows[1])
		apart(t, name+" black hole", page, join([]image.Rectangle{k.Hole.Box, k.Hole.Read, k.Hole.Arrows[0], k.Hole.Arrows[1]}, k.Hole.Parts)...)
		for what, tiles := range map[string][]Tile{"group": k.Cells, "life": k.Story.Stages} {
			var all []image.Rectangle
			for _, c := range tiles {
				all = append(all, c.Box)
				if !c.Art.In(c.Box) || !c.Name.In(c.Box) {
					t.Errorf("%s: a tile's parts of the %s leave it", name, what)
				}
			}
			apart(t, name+" "+what, page, all...)
		}
		if len(k.All.Classes) != int(stars.Classes) || len(k.All.Groups) != Groups+1 || len(k.Story.Stages)%stars.Across != 0 {
			t.Errorf("%s: the wrong number of places", name)
		}
	}
}

// FR-046: the dates on two maps held upright are clear of each map's buttons.
func TestTheDatesOfTwoMapsAreClear(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		if g.Wide() {
			continue
		}
		room, button, line := MapRoom(g.Pair.Maps[1]), MapButton(g.Pair.Maps[1], 0), g.Pair.Lines[1]
		if line.X <= room.Max.X || line.X+line.Room >= button.Min.X {
			t.Errorf("the second date at %v with %d to be in lies on the map to %d or its button from %d", line, line.Room, room.Max.X, button.Min.X)
		}
	}
}
