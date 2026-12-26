package fit

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/eclipses"
)

// FR-140 and FR-141: everything that lies ahead.
func TestTheFarFutureFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Future)
		for i, e := range cosmos.Comings() {
			r.Look(i)
			for _, say := range longest {
				r.fits(e.Name, r.p.Future(r.Future(), r.Credit(), say))
			}
		}
	})
}

// FR-180 and FR-181: pages from all along the list, then of each kind the
// eclipses with the most to say and those that pass furthest from the middle.
func TestTheEclipsesFit(t *testing.T) {
	over(t, func(r rig) {
		const pages, most, furthest = 6, 12, 3
		r.Show(application.Eclipses)
		for only := range len(r.Eclipses().Choices) {
			r.Of(only)
			count := len(r.Eclipses().Rows)
			for i := range pages {
				r.From(i * count / (pages - 1))
				r.fits("the list", r.p.Eclipses(r.Eclipses(), r.Credit()))
			}
		}
		r.Of(0)
		all := r.Shadows.All
		words := func(e eclipses.Eclipse) float64 { return float64(len(e.Seen) + len(e.Best)) }
		aside := func(e eclipses.Eclipse) float64 { return math.Abs(e.Gamma) }
		for b := range eclipses.Bodies {
			for k := range eclipses.Kinds {
				of := slices.DeleteFunc(r.Shadows.Of(b), func(i int) bool { return all[i].Kind != k })
				top := func(by func(eclipses.Eclipse) float64, count int) {
					slices.SortFunc(of, func(i, j int) int { return cmp.Compare(by(all[j]), by(all[i])) })
					for _, i := range of[:min(count, len(of))] {
						r.Look(i)
						p, _ := r.EclipseShown()
						r.fits(p.Date+", "+p.Kind, r.p.Eclipse(p, r.Credit(), longest[i%len(longest)]))
					}
				}
				top(words, most)
				top(aside, furthest)
			}
		}
	})
}
