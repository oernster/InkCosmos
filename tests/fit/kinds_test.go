package fit

import (
	"testing"

	"remarkablepro-common/ui/reader"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
)

// longest are nothing and the longest an article's page may add.
var longest = []string{"", reader.SaysRefused}

// FR-130 to FR-137: the chart, every class, every group, every kind, every part
// of the black hole and every stage of a star's life.
func TestTheKindsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Kinds)
		r.fits("the chart", r.p.Kinds(r.Kinds(), r.Credit()))
		for _, c := range stars.AllClasses() {
			r.Class(c)
			for _, say := range longest {
				r.fits(c.String(), r.p.Class(r.ClassShown(), r.Credit(), say))
			}
		}
		r.Story()
		for i, s := range r.Guide.Story {
			r.Stage(i)
			for _, say := range longest {
				r.fits(s.Name, r.p.Life(r.StoryShown(), r.Credit(), say))
			}
		}
		one := func(what string) {
			for _, say := range longest {
				r.fits(what, r.p.Kind(r.KindShown(), r.Credit(), say))
			}
		}
		for i, g := range r.Guide.Groups {
			r.Group(i)
			r.fits(g.Name, r.p.Group(r.GroupShown(), r.Credit()))
			for j, k := range g.Kinds {
				r.Group(i)
				r.Look(j)
				one(k.Name)
				if k.Key == stars.BlackHole {
					for at, part := range r.Guide.Hole {
						r.Part(at)
						one(part.Name)
					}
				}
			}
		}
	})
}
