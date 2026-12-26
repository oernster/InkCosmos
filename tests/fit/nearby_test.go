package fit

import (
	"fmt"
	"slices"
	"testing"

	"inkcosmos/internal/application"
)

// FR-100 to FR-105: every distance at the times furthest from today, every star
// told of and the most stars that one tap is on.
func TestTheNearbyStarsFit(t *testing.T) {
	over(t, func(r rig) {
		const ends, half = 20, 10 // steps of the arrows
		r.Show(application.Nearby)
		page := func(what, say string) { r.fits(what, r.p.Nearby(r.Nearby(), r.Credit(), say)) }
		told := func(i int) {
			r.Look(i)
			page(r.Nearby().Name, longest[i%len(longest)])
		}
		for far := range r.Nearby().Reaches {
			r.Move(-ends)
			for range 1 + 2*ends/half {
				r.Reach(far)
				page(fmt.Sprint(r.Nearby().Heading.Big, " to ", r.Nearby().Reach), "")
				r.Move(half)
			}
			r.Move(-ends)
			r.mostTouched()
		}
		name := func(i int) int { return len(r.Stars.All[i].Name) }
		all := slices.Clone(r.Stars.Neighbours)
		slices.SortFunc(all, func(i, j int) int { return name(j) - name(i) })
		const most = 40
		for _, i := range all[:most] {
			told(i)
			r.Move(1) // when its figures may not be known
			page(r.Nearby().Name+" later", "")
			r.Move(-1)
		}
		for _, i := range r.Stars.Neighbours {
			if _, ok := r.Book.Stars[r.Stars.All[i].Name]; ok {
				told(i)
			}
		}
	})
}

// FR-106: every star is named on the nearest map at any time. A name there is no
// room for is one the page cuts.
func TestEveryNearStarIsNamed(t *testing.T) {
	over(t, func(r rig) {
		const steps = 20 // of the arrows either way
		r.Show(application.Nearby)
		r.Move(-steps)
		for range 1 + 2*steps {
			r.fits(r.Nearby().Heading.Big, r.p.Nearby(r.Nearby(), r.Credit(), ""))
			r.Move(1)
		}
	})
}

// FR-108: every star is named on the larger map about each star.
func TestEveryStarIsNamedOnTheLargerMap(t *testing.T) {
	over(t, func(r rig) {
		const further = 1 // the place of 30 light years
		r.Show(application.Nearby)
		r.Reach(further)
		r.Zoom(true)
		for _, s := range r.Nearby().Stars {
			i, _ := r.Stars.Named(s.Name)
			r.Look(i)
			r.fits("about "+s.Name, r.p.Nearby(r.Nearby(), r.Credit(), ""))
		}
	})
}

// mostTouched holds to the frame the list of the most stars a tap on one is on.
func (r rig) mostTouched() {
	r.Helper()
	var most []int
	for _, s := range r.Nearby().Stars {
		if on := r.Touched(s.Across, s.Down, r.p.Geometry().Nearby.Near()); len(on) > len(most) {
			most = on
		}
	}
	list := r.Which(most)
	for page := range 1 + len(most)/len(r.p.Geometry().Lists.Rows) {
		r.fits(fmt.Sprint(len(most), " touched"), r.p.Listed(list, page))
	}
}
