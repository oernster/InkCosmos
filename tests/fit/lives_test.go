package fit

import (
	"testing"

	"inkcosmos/internal/application"
)

// FR-080 to FR-085: every stage of every mass built in; the star before and
// after each compared over the ages of both.
func TestTheLivesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Lives)
		page := func(what, say string) { r.fits(what, r.p.Lives(r.Lives(), r.Credit(), say)) }
		name := func() string {
			p := r.Lives()
			out := p.Heading.Big + ", " + p.Heading.Small
			for _, m := range p.Masses {
				out = m.Name + " " + out
			}
			return out
		}
		for r.Lives().Masses[0].Less {
			r.Mass(0, -1)
		}
		for {
			r.Age(0, 0)
			for _, say := range longest {
				page(name(), say)
			}
			for r.Lives().Heading.Later {
				r.Move(1)
				page(name(), "")
			}
			if !r.Lives().Masses[0].More {
				break
			}
			r.Mass(0, 1)
		}
		const every, ages = 8, 5
		for r.Lives().Masses[0].Less {
			r.Compare()
			for i := range ages {
				r.Age(float64(i)/(ages-1), 0)
				page(name(), "")
			}
			r.Alone()
			for range every {
				r.Mass(0, -1)
			}
		}
	})
}
