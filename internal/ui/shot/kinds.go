package shot

import (
	"remarkablepro-common/ui/atlas/shots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/paint"
)

// pictured are the kinds of star with a picture of their page: one lit up on the
// chart, one photographed, one drawn and the one told part by part.
var pictured = map[string]string{"white-dwarf": "kind-lit", "wolf-rayet": "kind-photograph", "pulsar": "kind-drawn", stars.BlackHole: "black-hole"}

// kinds draws the pages of the kinds of star, one of each.
func kinds(d *application.Desk, p *paint.Painter) (out []shots.Shot) {
	d.Show(application.Kinds)
	out = append(out, shots.Shot{Name: "kinds", Image: p.Kinds(d.Kinds(), d.Credit()).Frame})
	d.Class(stars.M)
	out = append(out, shots.Shot{Name: "class", Image: p.Class(d.ClassShown(), d.Credit(), "").Frame})
	const red = 3
	d.Story()
	d.Stage(red)
	d.Keep()
	out = append(out, shots.Shot{Name: "story", Image: p.Life(d.StoryShown(), d.Credit(), "").Frame})
	for i, g := range d.Guide.Groups {
		for j, k := range g.Kinds {
			name, ok := pictured[k.Key]
			if !ok {
				continue
			}
			d.Group(i)
			if k.Key == stars.BlackHole {
				out = append(out, shots.Shot{Name: "group", Image: p.Group(d.GroupShown(), d.Credit()).Frame})
			}
			d.Look(j)
			if k.Key == stars.BlackHole {
				d.Part(len(d.Guide.Hole) - 1) // Hawking radiation
			}
			out = append(out, shots.Shot{Name: name, Image: p.Kind(d.KindShown(), d.Credit(), "").Frame})
		}
	}
	d.Leave()
	return out
}
