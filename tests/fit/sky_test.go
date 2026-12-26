package fit

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/ui/paint"
)

// settle makes the city called name the place, whichever that is of those found.
func (r rig) settle(typed, name string) {
	r.Helper()
	const most = 400
	for i, row := range r.Places(typed, most).Rows {
		if row.Name == name {
			r.Settle(typed, i)
			return
		}
	}
	r.Fatalf("no city is called %s", name)
}

// enter goes to a day of the sky's, with the hour where the page has one.
func (r rig) enter(digits string) {
	r.Helper()
	p := r.Ask(false)
	for _, digit := range digits {
		p = p.Typed(string(digit))
	}
	if p, ok := r.EnterDate(p); !ok {
		r.Fatal(p.Note)
	}
}

// FR-164 and FR-165: every body over places from far north to far south, on the
// days the Sun stands highest and lowest there and one between.
func TestTheSkyFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Sky)
		for _, place := range []string{"Longyearbyen", "Paris", "Quito", "Ushuaia"} {
			r.settle(strings.ToLower(place), place)
			for _, day := range []string{"21032027", "21062027", "21122027"} {
				r.View(1)
				r.enter(day)
				r.fits(place+" rising", r.p.Sky(r.Sky(), r.Credit(), ""))
				r.View(0)
				for hour := 0; hour < 24; hour += 6 {
					r.enter(fmt.Sprintf("%s%02d00", day, hour))
					for b := range sky.Bodies {
						r.LookAt(b)
						r.fits(fmt.Sprintf("%s, %s, %d:00, %v", place, day, hour, b), r.p.Sky(r.Sky(), r.Credit(), longest[int(b)%len(longest)]))
					}
				}
			}
		}
		// Over a year something rises twice on a day.
		r.View(1)
		for range 366 {
			r.Move(1)
			if of := r.Sky(); slices.ContainsFunc(of.Rows, func(row application.SkyRow) bool { return strings.Contains(row.Rises+row.Sets, application.Twice) }) {
				r.fits("a day with two risings", r.p.Sky(of, r.Credit(), ""))
				return
			}
		}
		r.Error("nothing rises twice")
	})
}

// FR-160 to FR-163 and FR-166: the screen that asks for a place with the longest
// names there are, which the sky's pages and the eclipses' hold too.
func TestThePlacesFit(t *testing.T) {
	data, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	all := data.Cities.All()
	const most = 6
	longestBy := func(size func(i int) int) (out []int) {
		order := make([]int, len(all))
		for i := range order {
			order[i] = i
		}
		slices.SortFunc(order, func(i, j int) int { return cmp.Compare(size(j), size(i)) })
		return order[:most]
	}
	worst := slices.Concat(
		longestBy(func(i int) int { return len(all[i].Name) }),
		longestBy(func(i int) int { return len(all[i].Region) + len(all[i].Country) }),
		longestBy(func(i int) int { return len(all[i].Name) + len(all[i].Country) }),
		longestBy(func(i int) int { return len(all[i].Name) + len(all[i].Region) + len(all[i].Country) }),
	)
	t.Run("eclipses from a long name", func(t *testing.T) {
		over(t, func(r rig) {
			c := all[worst[0]]
			r.Show(application.Sky)
			r.settle(c.Plain, c.Name)
			r.Show(application.Eclipses)
			for i := range r.Shadows.All {
				r.Look(i)
				of, _ := r.EclipseShown()
				r.fits(of.Date+" from "+c.Name, r.p.Eclipse(of, r.Credit(), ""))
			}
		})
	})
	over(t, func(r rig) {
		rows := len(r.p.Geometry().Place.Rows)
		r.Show(application.Sky)
		for _, typed := range []string{"", "zzzzzzzzzzzzzzzzzzzzzzzz", "san"} {
			r.fits("place "+typed, r.p.Place(r.Places(typed, rows), ""))
		}
		for _, i := range worst {
			c := all[i]
			r.Show(application.Sky)
			of := r.Places(c.Plain, rows)
			r.fits(c.Name, r.p.Place(of, ""))
			r.settle(c.Plain, c.Name)
			for view := range 2 {
				r.View(view)
				r.fits(fmt.Sprintf("the sky over %s, %d", c.Name, view), r.p.Sky(r.Sky(), r.Credit(), ""))
			}
			r.fits("the place set, "+c.Name, r.p.Place(r.Places("", rows), ""))
		}
		r.Show(application.Sky)
		for _, note := range []string{r.Forget(), "The place could not be saved: it is forgotten when InkCosmos closes.", "The place could not be removed from the tablet. Try again."} {
			r.fits("a note", r.p.Place(r.Places("", rows), note))
		}
		p := application.AskPosition()
		for i := range p.Fields {
			p = p.In(i)
			for _, digit := range "179.9999" {
				p = p.Typed(string(digit))
			}
		}
		r.fits("a position", r.p.Pad(p))
		r.fits("a moment", r.p.Pad(application.AskMoment()))
	})
}

// FR-160: the font has every letter of a place's name; every city's clock is one
// the atlas knows.
func TestEveryCityCanBeShown(t *testing.T) {
	t.Parallel()
	data, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has, known := paint.Has(fonts), map[rune]bool{}
	for _, c := range data.Cities.All() {
		for _, letter := range c.Name + c.Region + c.Country {
			ok, seen := known[letter]
			if !seen {
				ok = has(letter)
				known[letter] = ok
			}
			if !ok {
				t.Errorf("%s: the font has no %q", c.Name, letter)
			}
		}
	}
	for zone := range data.Cities.Zones() {
		if _, err := time.LoadLocation(zone); err != nil {
			t.Error(err)
		}
	}
}
