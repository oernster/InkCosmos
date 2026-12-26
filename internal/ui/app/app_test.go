package app

import (
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

var (
	letters = layout.Portrait.Lists.Keys
	digits  = layout.Portrait.Time.Keys
	dates   = layout.Portrait.Date.Keys
)

// FR-020 to FR-029: the arrows, a tap on a chart, a time entered and two side
// by side.
func TestTheHistory(t *testing.T) {
	t.Parallel()
	r := opened(t, application.History)
	r.does(paint.Move, -1)
	r.sees("history", "10.29 billion, Dark energy")
	r.along(paint.Chart, 0.999)
	r.sees("history Today")
	r.along(paint.Chart, 0)
	r.sees("history 1 hour")
	r.screen.Tap(r.box(paint.Chart, 0).Min.Sub(layout.Portrait.History.Size.Min).Div(2)) // nothing there
	r.does(paint.Go, layout.NavFirst)
	r.sees("pad", "[] in 0")
	r.key(digits, "", layout.Unit)
	r.sees("pad", "The atlas runs from")
	r.types(digits, "38")
	r.key(digits, "", keys.Delete)
	r.sees("[3]")
	r.types(digits, "80000")
	r.key(digits, "", layout.Unit)
	r.sees("history 380,000 years")
	r.does(paint.Go, layout.NavSecond)
	r.sees("pad Compare")
	r.types(digits, "1")
	r.key(digits, "", layout.Unit+3)
	r.sees("beside 380,000 years and About 1 billion years")
	r.does(paint.Alone, 0)
	r.sees("beside :")
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
}

// FR-040 to FR-047: dates, planets, views, steps and two dates.
func TestTheSolarSystem(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	r.does(paint.Move, 1)
	r.sees("solar 25 Jan 2027", "by the 1")
	r.does(paint.Stride, int(planets.Year))
	r.sees("by the 2")
	r.does(paint.Move, -1)
	r.sees("solar 25 Jan 2026")
	r.does(paint.View, 1)
	r.sees("with 5", "Neptune")
	r.does(paint.Body, int(planets.Pluto))
	r.sees("Pluto")
	r.does(paint.View, 2)
	r.sees("with 2", application.PairName, "by the 0")
	r.does(paint.View, 3)
	r.sees("with 9", "Pluto", "by the 1")
	r.along(paint.Year, 0)
	r.sees("1900")
	r.does(paint.Go, layout.NavFirst)
	r.sees("pad Go to a date")
	r.types(dates, "2071969")
	r.does(paint.Field, 1)
	r.sees("in 1")
	r.key(dates, "", layout.Enter)
	r.sees("There is no such day")
	r.key(dates, "", layout.Today)
	r.sees("solar " + day)
	r.does(paint.Go, layout.NavSecond)
	r.sees("pad Compare")
	r.types(dates, "20071969")
	r.key(dates, "", layout.Enter)
	r.sees("20 July 1969", " and ")
}

// FR-051: the date moves by itself, through what is chosen meanwhile, until it is
// stopped or something else is asked for.
func TestRunning(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	r.does(paint.Run, 0)
	r.sees("solar "+day, "running")
	r.sees("solar 25 Jan 2027", "running")
	r.does(paint.Stride, int(planets.Year))
	r.sees("by the 2", "running")
	r.sees("2028", "running")
	r.does(paint.Run, 0)
	r.sees("still")
	r.does(paint.Run, 0)
	r.sees("running")
	r.does(paint.Move, -1)
	r.sees("still")
}

// FR-060 to FR-068: the years, the sizes, a card, a search and the filter.
func TestTheExoplanets(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Exoplanets)
	r.along(paint.Found, 0.1)
	r.sees("exoplanets 2001, sizes false, from 0", testkit.Near)
	r.does(paint.BySize, 1)
	r.sees("sizes true")
	r.does(paint.Look, r.planet(testkit.Near))
	r.sees("card " + testkit.Near)
	r.does(paint.ToList, 0)
	r.sees("exoplanets 2001, sizes true")
	r.does(paint.Go, layout.NavFirst)
	r.sees(`find ""`)
	r.types(letters, "ce")
	r.key(letters, "", keys.Space)
	r.sees(`find "ce "`)
	r.key(letters, "", keys.Delete)
	r.sees(`find "ce"`, testkit.Disputed)
	r.does(paint.Look, r.planet(testkit.Disputed))
	r.sees("card " + testkit.Disputed)
	r.does(paint.Go, layout.NavSecond)
	r.sees("filter [0 0 0]")
	r.does(paint.Pick, 1)
	r.sees("filter [1 0 0]")
	// Back leaves everything as it was; only the button applies the answers.
	r.does(paint.Back, 0)
	r.sees("card " + testkit.Disputed)
	r.does(paint.Go, layout.NavSecond)
	r.sees("filter [0 0 0]")
	r.does(paint.Pick, 1)
	r.sees("filter [1 0 0]")
	r.does(paint.Apply, 0)
	r.sees("exoplanets 2004")
	r.does(paint.Go, layout.NavSecond)
	r.sees("filter [1 0 0]")
}

// FR-110 to FR-113: the kinds, the gallery's pages, one nebula with its picture
// filling the screen, its article and a search.
func TestTheNebulae(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nebulae)
	r.does(paint.From, 12)
	r.sees("from 12")
	r.does(paint.Sort, 3)
	r.sees("Nebulae 2 of kind 3, from 0")
	r.does(paint.Look, 2)
	r.sees("photograph "+testkit.Lantern, "2 of 2")
	r.does(paint.Move, -1)
	r.sees("photograph "+testkit.Kettle, "1 of 2")
	r.does(paint.Fill, 0)
	r.sees("filled with " + testkit.Kettle)
	r.does(paint.Back, 0)
	r.sees("photograph " + testkit.Kettle)
	r.does(paint.Read, 0)
	r.sees("article " + testkit.Kettle)
	r.does(paint.Back, 0)
	r.sees("photograph " + testkit.Kettle)
	r.does(paint.Go, layout.NavAll)
	r.sees("Nebulae 2 of kind 3")
	r.does(paint.Go, layout.NavFirst)
	r.sees(`find ""`)
	r.types(letters, "teapot")
	r.does(paint.Look, 1)
	r.sees("photograph Teapot", "2 of 17")
}

// FR-006 and FR-007: a page kept is there after a restart; one that cannot be
// is said not to be.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	r.does(paint.Body, int(planets.Mars))
	r.sees("Mars")
	r.does(paint.Go, layout.NavBookmarks)
	r.sees("bookmarks 0, page 0, keeps true")
	r.does(paint.Keep, 0)
	r.sees("bookmarks 1", application.NoteKept)
	r.does(paint.Back, 0)
	r.sees("solar")
	r.menu(layout.MenuClose)
	commonkit.Stopped(t, r.done)
	if !r.log.Says("closed from the menu") {
		t.Error("the log does not say why it closed")
	}

	again := newRig(t)
	again.store = r.store
	again.start()
	again.sees("front") // FR-009
	again.does(paint.Open, again.tile(application.Solar))
	again.sees("solar "+day, "Earth")
	again.does(paint.Move, 1)
	again.sees("solar 25 Jan")
	again.does(paint.Go, layout.NavBookmarks)
	again.sees("bookmarks 1")
	again.does(paint.Bookmark, 0)
	again.sees("solar "+day, "Mars")
	again.does(paint.Go, layout.NavBookmarks)
	again.sees("bookmarks 1")
	again.store.Err = commonkit.ErrDown
	again.does(paint.Remove, 0)
	again.sees("bookmarks 1", application.NoteNotKept)
	again.store.Err = nil
	again.does(paint.Remove, 0)
	again.sees("bookmarks 0")
}

// FR-008: every screen is drawn for the way the tablet is turned, keeps what it
// showed and answers taps there.
func TestTurning(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		on    application.Subject
		get   func(*rig)
		shows string
		act   paint.Act
		at    int
		then  string
	}{
		"front":      {application.Front, func(*rig) {}, "front", paint.Open, 0, "history"},
		"history":    {application.History, func(r *rig) { r.does(paint.Move, -1) }, "Dark energy", paint.Move, 1, "history Today"},
		"solar":      {application.Solar, func(r *rig) { r.does(paint.Body, int(planets.Venus)) }, "Venus", paint.View, 3, "Venus, by the 1, still, 25 December 2026 with 9"},
		"exoplanets": {application.Exoplanets, func(r *rig) { r.does(paint.Move, -1) }, "exoplanets 2004", paint.BySize, 1, "exoplanets 2004, sizes true"},
		"card":       {application.Exoplanets, func(r *rig) { r.does(paint.Look, r.planet(testkit.Long)) }, "card " + testkit.Long, paint.ToList, 0, "exoplanets 2005"},
		"nebulae":    {application.Nebulae, func(r *rig) { r.does(paint.From, 12) }, "Nebulae 17 of kind 0, from 12", paint.Sort, 1, "Nebulae 1 of kind 1"},
		"nebula":     {application.Nebulae, func(r *rig) { r.does(paint.Look, 1) }, "photograph Teapot", paint.Move, 1, "photograph " + testkit.Lantern},
		"kinds": {application.Kinds, func(r *rig) {
			r.does(paint.Class, 0)
			r.sees("class")
			r.does(paint.Go, layout.NavAll)
		}, "kinds", paint.Class, 0, "class O stars"},
		"class": {application.Kinds, func(r *rig) { r.does(paint.Class, 0) }, "class O", paint.Move, 1, "class B"},
		"group": {application.Kinds, func(r *rig) { r.does(paint.Group, 0) }, "group Large", paint.Look, 0, "kind Red giant"},
		"life":  {application.Kinds, func(r *rig) { r.does(paint.Tale, 0) }, "life at Cloud", paint.Stage, 1, "life at Protostar"},
		"filled": {application.Nebulae, func(r *rig) {
			r.does(paint.Look, 1)
			r.sees("photograph")
			r.does(paint.Fill, 0)
		}, "filled with Teapot", paint.Back, 0, "photograph Teapot"},
		"find": {application.Exoplanets, func(r *rig) {
			r.does(paint.Go, layout.NavFirst)
			r.sees("find")
			r.key(letters, "b", keys.Typing)
		}, `find "b"`, paint.Back, 0, "exoplanets 2005"},
		"filter":    {application.Exoplanets, func(r *rig) { r.does(paint.Go, layout.NavSecond) }, "filter", paint.Pick, 1, "filter [1 0 0]"},
		"time":      {application.History, func(r *rig) { r.does(paint.Go, layout.NavFirst) }, "pad Go to a time", paint.Back, 0, "history"},
		"date":      {application.Solar, func(r *rig) { r.does(paint.Go, layout.NavFirst) }, "pad Go to a date", paint.Field, 2, "in 2"},
		"bookmarks": {application.Solar, func(r *rig) { r.does(paint.Go, layout.NavBookmarks) }, "bookmarks 0", paint.Keep, 0, "bookmarks 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := opened(t, c.on)
			c.get(r)
			if name != "front" {
				r.sees(c.shows)
			}
			r.screen.Turn(t, surface.Landscape)
			if f := r.sees(c.shows); f.Layout != surface.Landscape {
				t.Error("it was not drawn turned")
			}
			r.does(c.act, c.at)
			r.sees(c.then)
		})
	}
}

// FR-010: the corner menu with the figures' sources, which go back to it.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Solar)
	r.menu(layout.MenuFigures)
	r.sees("licence " + application.FiguresName)
	r.screen.TapIn(layout.Portrait.StoryBack)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuAbout])
	r.sees("about")
	r.screen.TapIn(layout.Portrait.AboutBack)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees("solar")
	r.menu(layout.MenuFigures)
	r.sees("licence")
	r.screen.Close()
	commonkit.Stopped(t, r.done)
}

// A page that cannot be drawn says so; the log has the reason.
func TestAFault(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.boom = true
	r.start()
	r.sees("front")
	r.does(paint.Open, r.tile(application.Exoplanets))
	r.sees("exoplanets")
	r.does(paint.Go, layout.NavSecond)
	r.sees("message " + InternalFault + ": paint bug")
	if !r.log.Says("panic: paint bug") {
		t.Error("the log does not say what failed")
	}
	r.does(paint.Menu, 0) // the way out stays
	r.sees("menu")
}
