// Package app is the atlas's run loop: it draws what is showing in the layout
// the tablet is held in, answers taps from the places the frame was drawn with
// and has the articles asked for fetched beside it.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

// InternalFault titles the screen that says the app itself failed.
const InternalFault = "InkCosmos hit a problem"

// Painter draws the atlas's frames in one layout.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Message(title, detail string) paint.Drawn

	Front() paint.Drawn
	History(h application.HistoryPage, c application.Charts, credit, says string) paint.Drawn
	Solar(of application.SolarPage, credit, says string) paint.Drawn
	Exoplanets(of application.ExoplanetsPage, credit string) paint.Drawn
	Card(c application.Card, credit string) paint.Drawn
	Gallery(of application.GalleryPage, credit string) paint.Drawn
	Photograph(n application.PhotographPage, credit, says string) paint.Drawn
	Filled(n application.PhotographPage) paint.Drawn
	GalaxyMap(of application.MapPage, credit, says string) paint.Drawn
	Quasar(of application.QuasarPage, credit, says string) paint.Drawn
	Holes(of application.HolesPage, credit, says string) paint.Drawn
	Kinds(of application.KindsPage, credit string) paint.Drawn
	Class(of application.ClassPage, credit, says string) paint.Drawn
	Group(of application.GroupPage, credit string) paint.Drawn
	Kind(of application.KindPage, credit, says string) paint.Drawn
	Life(v application.StoryPage, credit, says string) paint.Drawn
	Lives(of application.LivesPage, credit, says string) paint.Drawn
	Nearby(of application.NearbyPage, credit, says string) paint.Drawn
	Future(of application.FuturePage, credit, says string) paint.Drawn
	Eclipses(of application.EclipsesPage, credit string) paint.Drawn
	Eclipse(of application.EclipsePage, credit, says string) paint.Drawn
	Sky(of application.SkyPage, credit, says string) paint.Drawn
	Place(of application.PlacePage, says string) paint.Drawn

	Bookmarks(rows []application.Row, keeps bool, note string, page int) paint.Drawn
	Find(of application.Search, page int) paint.Drawn
	Listed(of application.Search, page int) paint.Drawn
	Filter(of application.Choices) paint.Drawn
	Pad(pad application.Pad) paint.Drawn
	// PadOf is where the parts of a pad sit.
	PadOf(pad application.Pad) layout.Pad

	Lay(v story.View) screens.StoryLayout
	Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn
}

// Painters are the painters for both layouts (FR-008).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Desk  *application.Desk
	Stock reading.Stock
	// Has reports whether the font has a letter.
	Has      func(rune) bool
	Log      application.Logger
	Painters Painters
	Screen   screens.Screen
	// After waits; time.After in production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	Info  screens.Info
}

// kind is what is showing.
type kind int

const (
	// onPage is the desk's own page; the others open over it and Back goes
	// back to it.
	onPage kind = iota
	onBookmarks
	onFind
	onFilter
	onPad
	onArticle
	onPicture // a photograph, filling the screen
	onTouched // the stars a tap was on
	onPlace   // the screen that asks for a place
)

// view is what is showing with all it needs to be drawn again as it was left.
type view struct {
	kind  kind
	page  int
	note  string // said until the next tap
	typed string
	pad   application.Pad
	only  exoplanets.Filter // the answers, until they are applied
	stars []int             // the places of those touched
}

// App runs one session. Only the run loop's goroutine touches it; the work
// beside the loop answers through channels.
type App struct {
	d     Deps
	view  view
	spots []paint.Spot

	pictures *reader.Loader
	article  reader.Article
	fetcher  *reader.Fetcher
	// tick is when the Solar System's date next moves by itself; nil while it
	// does not.
	tick <-chan time.Time
}

// pace is how long a date stays before the next: the panel takes about half a
// second to draw one in colour.
const pace = 600 * time.Millisecond

// New builds the run loop, opening on the front page (FR-009).
func New(d Deps) *App {
	read := func(ctx context.Context, w reader.Want) (image.Image, error) {
		return d.Stock.Pictures.Picture(ctx, w.Link)
	}
	return &App{d: d, pictures: reader.NewLoader(read, d.Awake, d.Log), fetcher: reader.NewFetcher(d.Stock, d.Awake, d.Log)}
}

// Run shows the atlas until ctx ends, the window closes or the menu closes it.
func (a *App) Run(ctx context.Context) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	a.draw(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw(ctx)
		case f := <-a.fetcher.Fetched():
			a.guard(func() { a.tookArticle(ctx, f) })
		case b := <-a.pictures.Loaded():
			a.guard(func() { a.tookPictures(ctx, b) })
		case <-a.tick:
			a.ticked(ctx)
		case p := <-a.d.Screen.Taps():
			if a.tap(ctx, p) {
				return
			}
		}
	}
}

// draw shows what is showing in the layout the screen is in.
func (a *App) draw(ctx context.Context) {
	a.tick = nil
	a.guard(func() {
		a.show(a.frame(ctx))
		if a.d.Desk.Running() {
			a.tick = a.d.After(pace)
		}
	})
}

// ticked moves the date one step on (FR-051).
func (a *App) ticked(ctx context.Context) {
	a.d.Desk.Tick()
	a.draw(ctx)
}

func (a *App) show(d paint.Drawn) {
	a.spots = d.Spots
	a.session().Show(d.Frame)
}

// frame is what is showing, drawn.
func (a *App) frame(ctx context.Context) paint.Drawn {
	p, desk, v := a.painter(), a.d.Desk, &a.view
	switch v.kind {
	case onBookmarks:
		rows, keeps := desk.Bookmarks()
		return p.Bookmarks(rows, keeps, v.note, v.page)
	case onFind:
		return p.Find(desk.Find(v.typed), v.page)
	case onFilter:
		return p.Filter(desk.Choices(v.only))
	case onPad:
		return p.Pad(v.pad)
	case onTouched:
		return p.Listed(desk.Which(v.stars), v.page)
	case onArticle:
		v.page = a.article.Turn(ctx, a.pictures, nil, a.d.Screen.Layout(), p.Lay, v.page)
		return p.Article(a.article.Reading, a.article.Laid, v.page)
	}
	if a.placing() {
		return p.Place(desk.Places(v.typed, len(p.Geometry().Place.Rows)), v.note)
	}
	credit := desk.Credit()
	switch desk.Subject() {
	case application.History:
		return p.History(desk.History(), desk.Charts(), credit, a.fetcher.Says(desk.Article()))
	case application.Solar:
		return p.Solar(desk.Solar(), credit, a.fetcher.Says(desk.Article()))
	case application.Exoplanets:
		if c, ok := desk.Looking(); ok {
			return p.Card(c, credit)
		}
		return p.Exoplanets(desk.Exoplanets(), credit)
	case application.Nebulae, application.Galaxies:
		return a.photographs(p, credit)
	case application.Kinds:
		return a.kinds(p, credit)
	case application.Lives:
		return p.Lives(desk.Lives(), credit, a.fetcher.Says(desk.Article()))
	case application.Nearby:
		return p.Nearby(desk.Nearby(), credit, a.fetcher.Says(desk.Article()))
	case application.Future:
		return p.Future(desk.Future(), credit, a.fetcher.Says(desk.Article()))
	case application.Eclipses:
		if e, ok := desk.EclipseShown(); ok {
			return p.Eclipse(e, credit, a.fetcher.Says(desk.Article()))
		}
		return p.Eclipses(desk.Eclipses(), credit)
	case application.Sky:
		return p.Sky(desk.Sky(), credit, a.fetcher.Says(desk.Article()))
	}
	return p.Front()
}

// placing reports whether the screen that asks for a place is showing, as it is in
// place of the sky while there is none (FR-166).
func (a *App) placing() bool {
	return a.view.kind == onPlace || a.view.kind == onPage && a.d.Desk.NeedsPlace()
}

// photographs is the page of the nebulae or of the galaxies that is showing.
func (a *App) photographs(p Painter, credit string) paint.Drawn {
	desk, says := a.d.Desk, a.fetcher.Says(a.d.Desk.Article())
	if n, ok := desk.Photograph(); ok {
		if a.view.kind == onPicture {
			return p.Filled(n)
		}
		return p.Photograph(n, credit, says)
	}
	if desk.Subject() == application.Galaxies {
		switch desk.GalaxiesView() {
		case application.GalaxyMap:
			return p.GalaxyMap(desk.GalaxyMap(), credit, says)
		case application.QuasarParts:
			return p.Quasar(desk.Quasar(), credit, says)
		case application.GreatHoles:
			return p.Holes(desk.Holes(), credit, says)
		}
	}
	return p.Gallery(desk.Gallery(), credit)
}

// kinds is the page of the kinds of star that is showing.
func (a *App) kinds(p Painter, credit string) paint.Drawn {
	desk, says := a.d.Desk, a.fetcher.Says(a.d.Desk.Article())
	switch desk.KindsView() {
	case application.OneClass:
		return p.Class(desk.ClassShown(), credit, says)
	case application.OneGroup:
		return p.Group(desk.GroupShown(), credit)
	case application.OneKind:
		return p.Kind(desk.KindShown(), credit, says)
	case application.Story:
		return p.Life(desk.StoryShown(), credit, says)
	}
	return p.Kinds(desk.Kinds(), credit)
}

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a screen that says so.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	a.show(a.painter().Message(InternalFault, detail))
}
