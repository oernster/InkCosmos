// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	*testing.T
	*application.Desk
	p *paint.Painter
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) {
	t.Parallel()
	data, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		t.Run(string(g.Layout), func(t *testing.T) {
			t.Parallel()
			fonts, err := canvas.NewFonts()
			if err != nil {
				t.Fatal(err)
			}
			d := application.Open(data.Sources(), application.Ports{Store: &testkit.Kept{}, Now: testkit.Now, Log: &commonkit.Log{}})
			test(rig{t, d, paint.New(g, fonts, screens.About{Title: "InkCosmos"}, paint.Pictures{Read: testkit.Picture, Log: &commonkit.Log{}})})
		})
	}
}

// fits holds a page to saying all of its words with every place to tap on it
// and none over another.
func (r rig) fits(what string, d paint.Drawn) {
	r.Helper()
	for _, words := range d.Cut {
		r.Errorf("%s cuts %q", what, words)
	}
	for i, s := range d.Spots {
		if s.Box.Empty() || !s.Box.In(d.Frame.Bounds()) {
			r.Errorf("%s: %v of %d leaves the frame", what, s.Box, s.Act)
		}
		for _, o := range d.Spots[:i] {
			if s.Box.Overlaps(o.Box) {
				r.Errorf("%s: %d at %v and %d at %v overlap", what, s.Act, s.Box, o.Act, o.Box)
			}
		}
	}
}

// FR-011: the font has every letter of what is said.
func TestTheFontHasEveryLetter(t *testing.T) {
	t.Parallel()
	data, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := paint.Has(fonts)
	for _, about := range []map[string]passage.Passage{data.Book.Events, data.Book.Planets, data.Guide.Passages(), data.Book.Lives, data.Book.Stars, data.Book.Ahead} {
		for key, p := range about {
			for _, r := range p.Text() {
				if !has(r) {
					t.Errorf("%s: the font has no %q", key, r)
				}
			}
		}
	}
	for _, s := range data.Stars.All {
		for _, r := range s.Name + s.Also {
			if !has(r) {
				t.Errorf("%s: the font has no %q", s.Name, r)
			}
		}
	}
	for _, e := range data.Shadows.All {
		for _, r := range e.Seen + e.Best {
			if !has(r) {
				t.Errorf("%v: the font has no %q", e.Date, r)
			}
		}
	}
	for _, n := range data.Atlas.All {
		for _, r := range n.Name + n.Article + n.Text() + n.Maker + n.Licence {
			if !has(r) {
				t.Errorf("%s: the font has no %q", n.Name, r)
			}
		}
	}
	for _, p := range data.Catalogue.Planets {
		for _, r := range p.Name + p.Star + p.Method {
			if !has(r) {
				t.Errorf("%s: the font has no %q", p.Name, r)
			}
		}
	}
}

// says are the words an article's page may add.
var says = []string{"", reader.SaysFetching, reader.SaysOffline, reader.SaysRefused, reader.SaysNone}

// FR-020 to FR-029: every event, the times between them and pairs of times.
func TestTheHistoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.History)
		page := func(what, say string) { r.fits(what, r.p.History(r.History(), r.Charts(), r.Credit(), say)) }
		for r.History().Heading.Earlier {
			r.Move(-1)
		}
		for {
			for _, say := range says {
				page(r.History().Title, say)
			}
			if !r.History().Heading.Later {
				break
			}
			r.Move(1)
		}
		const steps = 12
		for i := range steps {
			r.Along((float64(i)+0.5)/steps, 0)
			page(fmt.Sprint("time ", i), "")
			for _, second := range []string{"1", "987.654"} {
				p := application.AskTime(true)
				for _, digit := range second {
					p = p.Typed(string(digit))
				}
				r.EnterTime(p, 2)
				page(fmt.Sprint("times ", i), "")
			}
			r.Alone()
		}
		for range len(r.Model.Events()) { // one before the model beside one in it
			r.Move(-1)
		}
		p := application.AskTime(true).Typed("1")
		r.EnterTime(p, 0)
		page("the first moment beside a year", "")
	})
}

// FR-040 to FR-047: every planet in every view, near and far from the Earth,
// alone and on two dates.
func TestTheSolarSystemFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Solar)
		for _, year := range []float64{0, 0.31, 0.62, 1} {
			r.ToYear(year)
			for i, view := range planets.AllViews {
				r.View(i)
				for _, b := range view.Bodies() {
					r.Choose(b)
					say := says[int(b)%len(says)]
					r.fits(fmt.Sprint(b, " in view ", view), r.p.Solar(r.Solar(), r.Credit(), say))
					if b%3 == 0 {
						p := application.AskDate(true)
						for _, digit := range "28091997" {
							p = p.Typed(string(digit))
						}
						r.EnterDate(p)
						r.fits(fmt.Sprint(b, " twice in view ", view), r.p.Solar(r.Solar(), r.Credit(), ""))
						r.Alone()
					}
				}
			}
		}
	})
}

// FR-060 to FR-063 and FR-067: every year on both charts; every answer of the
// filter.
func TestTheExoplanetsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Exoplanets)
		page := func(what any) { r.fits(fmt.Sprint(what), r.p.Exoplanets(r.Exoplanets(), r.Credit())) }
		for year := r.Catalogue.First; year <= r.Catalogue.Last; year++ {
			r.Year(year)
			r.BySize(year%2 == 0)
			page(year)
		}
		all := exoplanets.Filter{}
		for q, group := range r.Choices(all).Groups {
			for i := range group.Labels {
				only := application.Answer(all, q, i)
				r.fits("filter", r.p.Filter(r.Choices(only)))
				r.Only(only)
				page(group.Labels[i])
			}
		}
		none := application.Choices{Groups: r.Choices(all).Groups, None: application.NoneLikeThat}
		r.fits("a filter nothing passes", r.p.Filter(none))
		// Every question answered at once is named in full.
		r.Only(exoplanets.Filter{Way: 2, Width: 2, Distance: 2})
		page("three answers")
	})
}

// FR-064 and FR-065: the cards with the most to say.
func TestTheCardsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Exoplanets)
		const most = 40
		length := map[int]int{}
		var all []int
		for i, p := range r.Catalogue.Planets {
			r.Look(i)
			c, _ := r.Looking()
			n := 3*len(p.Name) + len(c.Disputed) + len(c.Note)
			for _, f := range c.Facts {
				n += 3*len(f.Value) + len(f.Under)
			}
			length[i] = n
			all = append(all, i)
		}
		slices.SortFunc(all, func(i, j int) int { return cmp.Compare(length[j], length[i]) })
		for _, i := range all[:most] {
			r.Look(i)
			c, _ := r.Looking()
			r.fits(c.Name, r.p.Card(c, r.Credit()))
		}
	})
}

// FR-110 to FR-112: every nebula with whatever may be said of its article; every
// page of the gallery.
func TestTheNebulaeFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Nebulae)
		for kind := range r.Nebulae().Kinds {
			r.Sort(kind)
			count := len(r.Nebulae().Cells)
			for from := 0; from < count; from += len(r.p.Geometry().Nebulae.Cells) {
				r.From(from)
				r.fits(fmt.Sprint("kind ", kind, " from ", from), r.p.Nebulae(r.Nebulae(), r.Credit()))
			}
		}
		r.Sort(0)
		r.Look(0)
		first, _ := r.Nebula()
		r.fits("filled", r.p.Filled(first))
		for i := range r.Atlas.All {
			r.Look(i)
			n, _ := r.Nebula()
			for _, say := range longest {
				r.fits(n.Name, r.p.Nebula(n, r.Credit(), say))
			}
		}
	})
}

// FR-006, FR-027, FR-045 and FR-066: the lists and the pads.
func TestTheListsFit(t *testing.T) {
	over(t, func(r rig) {
		for _, second := range []bool{false, true} {
			r.Show(application.History)
			r.fits("time", r.p.Pad(r.Ask(second)))
			p, _ := r.EnterTime(r.Ask(second), 0)
			r.fits("a time refused", r.p.Pad(p))
			r.Show(application.Solar)
			r.fits("date", r.p.Pad(r.Ask(second)))
			q, _ := r.EnterDate(r.Ask(second))
			r.fits("a date refused", r.p.Pad(q))
			r.Show(application.Eclipses)
			r.fits("a day of eclipses", r.p.Pad(r.Ask(second)))
			e, _ := r.EnterDate(r.Ask(second).Typed("9"))
			r.fits("a day refused", r.p.Pad(e))
		}
		r.fits("front", r.p.Front())
		r.fits("no bookmarks", r.p.Bookmarks(nil, false, "", 0))
		for _, s := range application.Subjects {
			r.Show(s)
			r.Keep()
		}
		rows, keeps := r.Bookmarks()
		r.fits("bookmarks", r.p.Bookmarks(rows, keeps, application.NoteNotKept, 0))
		for _, typed := range []string{"", "k", "ogle", "zzzzzzzzzzzzzzzzzzzzzz"} {
			for _, s := range []application.Subject{application.Exoplanets, application.Nebulae, application.Nearby} {
				r.Show(s)
				found := r.Find(typed)
				for page := range min(3, 1+len(found.Rows)) {
					r.fits("find "+typed, r.p.Find(found, page))
				}
			}
		}
	})
}
