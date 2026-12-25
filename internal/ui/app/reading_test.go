package app

import (
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/reader"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

const (
	earth = "Earth (made up)"
	mars  = "Mars (made up)"
)

// whole waits until an article with both its pictures is kept.
func (r *rig) whole(title string) {
	r.t.Helper()
	commonkit.Eventually(r.t, "the pictures are kept", func() bool {
		return r.web.Has(commonkit.PictureLink(title+".jpg")) && r.web.Has(commonkit.PictureLink(title+commonkit.LastPicture))
	})
	commonkit.Eventually(r.t, "the tablet may sleep", func() bool { return r.holds.Held() == 0 })
}

// FR-012, NFR-NET-001: an article is asked for by a tap only, opens, turns with
// the tablet, goes back to its page and opens again with the network off.
func TestReading(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	if n := r.web.Requests(); n != 0 {
		t.Errorf("%d requests before anything was asked for", n)
	}
	r.does(paint.Read, 0)
	r.sees("article " + earth + " 0/")
	r.whole(earth)
	r.does(paint.Turn, 1)
	r.sees("article " + earth + " 1/")
	r.screen.Turn(t, surface.Landscape)
	r.sees("article " + earth)
	r.does(paint.Back, 0)
	r.sees("solar "+day, "Earth")

	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	asked := r.web.Requests()
	r.does(paint.Read, 0)
	r.sees("article " + earth)
	if n := r.web.Requests(); n != asked {
		t.Errorf("%d requests for an article that is kept", n-asked)
	}
}

// FR-013: why an article cannot be had is said on its page until the next tap.
func TestAnArticleThatCannotBeHad(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	for _, c := range []struct {
		err  error
		says string
	}{{commonkit.ErrDown, reader.SaysOffline}, {reading.ErrRefused, reader.SaysRefused}, {reading.ErrNoArticle, reader.SaysNone}} {
		r.web.Set(func(w *commonkit.Web) { w.Err = c.err })
		r.does(paint.Read, 0)
		r.sees("history", c.says)
	}
	r.does(paint.Move, -1)
	if f := r.sees("history", "Dark energy"); strings.Contains(f.Kind, reader.SaysNone) {
		t.Error("the next page still says it")
	}
}

// An article that comes once the reader has gone elsewhere does not open.
func TestAnArticleThatComesLate(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	held := make(chan struct{})
	r.web.Set(func(w *commonkit.Web) { w.Held = held })
	r.does(paint.Read, 0)
	r.sees(reader.SaysFetching)
	r.does(paint.Body, int(planets.Mars))
	r.sees("Mars")
	r.does(paint.Read, 0)
	r.sees("Mars", reader.SaysFetching)
	close(held)
	r.sees("article " + mars)
	r.does(paint.Back, 0)
	r.sees("solar", "Mars")
}

// A panic beside the run loop is said on the screen; a kept article that cannot
// be read is fetched again.
func TestReadingFaults(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	r.web.Set(func(w *commonkit.Web) { w.Boom = true })
	r.does(paint.Read, 0)
	r.sees("message "+InternalFault, "web bug")
	r.web.Set(func(w *commonkit.Web) { w.Boom = false })
	r.does(paint.Menu, 0)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees("solar")
	r.lib.Boom(earth)
	r.does(paint.Read, 0)
	r.sees("message " + InternalFault)
}
