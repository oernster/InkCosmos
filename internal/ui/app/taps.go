package app

import (
	"context"
	"image"
	"slices"

	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

// tap answers a tap; gone reports that the run is over. A tap on nothing is
// ignored. The controls along the foot and the menu answer a little beyond
// their edges too.
func (a *App) tap(ctx context.Context, at image.Point) (gone bool) {
	s, ok := spots.Hit(a.spots, at, func(act paint.Act) bool { return act == paint.Go || act == paint.Menu })
	if !ok {
		return false
	}
	if s.Act == paint.Menu {
		gone = a.menu(ctx)
	} else {
		faulted := true
		a.guard(func() { a.answer(ctx, s, at); faulted = false })
		if faulted {
			return false // the screen that says so stays
		}
	}
	if !gone {
		a.draw(ctx)
	}
	return gone
}

// whileRunning are what a tap may ask for without stopping the date (FR-051).
var whileRunning = []paint.Act{paint.Run, paint.View, paint.Body, paint.Stride}

// answer does what a tap asks.
func (a *App) answer(ctx context.Context, s paint.Spot, at image.Point) {
	desk, v := a.d.Desk, &a.view
	if !slices.Contains(whileRunning, s.Act) {
		desk.Halt()
	}
	if s.Act == paint.Read {
		a.read(ctx)
		return
	}
	// Whatever was being fetched or said of an article is let go.
	a.fetcher.Forget()
	v.note = ""
	along := float64(at.X-s.Box.Min.X) / float64(s.Box.Dx())
	switch s.Act {
	case paint.Go:
		a.navigate(s.At)
	case paint.Back:
		if a.placing() && desk.NeedsPlace() {
			desk.Show(application.Front)
		}
		a.view = view{}
	case paint.Turn:
		v.page = s.At
	case paint.Open:
		desk.Show(application.Subjects[s.At])
	case paint.Move:
		desk.Move(s.At)
	case paint.Alone:
		desk.Alone()
	case paint.Chart:
		desk.Along(along, layout.Snap/float64(s.Box.Dx()))
	case paint.Year:
		desk.ToYear(along)
	case paint.Body:
		desk.Choose(planets.Body(s.At))
	case paint.Orb:
		desk.LookAt(sky.Body(s.At))
	case paint.Place:
		a.view = view{kind: onPlace}
	case paint.City:
		a.settled(desk.Settle(v.typed, s.At))
	case paint.Position:
		a.view = view{kind: onPad, pad: application.AskPosition()}
	case paint.Forget:
		a.view = view{kind: onPlace, note: desk.Forget()}
	case paint.View:
		desk.View(s.At)
	case paint.Run:
		desk.Run()
	case paint.Stride:
		desk.Stride(s.At)
	case paint.Found:
		c := desk.Catalogue
		desk.Year(c.First + int(along*float64(c.Last-c.First+1)))
	case paint.BySize:
		desk.BySize(s.At == 1)
	case paint.From:
		desk.From(s.At)
	case paint.Sort:
		desk.Sort(s.At)
	case paint.Fill:
		a.view = view{kind: onPicture}
	case paint.Look:
		desk.Look(s.At)
		a.view = view{}
	case paint.ToList:
		desk.Leave()
	case paint.Class:
		desk.Class(stars.Class(s.At))
	case paint.Group:
		desk.Group(s.At)
	case paint.Tale:
		desk.Story()
	case paint.Part:
		desk.Part(s.At)
	case paint.Stage:
		desk.Stage(s.At)
	case paint.Follow:
		desk.Follow()
	case paint.Age:
		desk.Age(along, layout.Snap/float64(s.Box.Dx()))
	case paint.Reach:
		desk.Reach(s.At)
	case paint.Zoom:
		desk.Zoom(s.At == 1)
	case paint.Touch:
		a.touch(at)
	case paint.Eclipsed:
		desk.Of(s.At)
	case paint.Weigh:
		desk.Mass(paint.Weighed(s.At))
	case paint.Pick:
		question, answer := paint.Picked(s.At)
		v.only = application.Answer(v.only, question, answer)
	case paint.Apply:
		desk.Only(v.only)
		a.view = view{}
	case paint.Key:
		a.key(s.At)
	case paint.Field:
		v.pad = v.pad.In(s.At)
	case paint.Keep:
		v.note = desk.Keep()
	case paint.Bookmark:
		desk.Return(s.At)
		a.view = view{}
	case paint.Remove:
		v.note = desk.Drop(s.At)
	}
}

// settled shows the sky over the place chosen; the place's screen stays to say so
// when it could not be kept.
func (a *App) settled(note string) {
	a.view = view{}
	if note != "" {
		a.view = view{kind: onPlace, note: note}
	}
}

// navigate answers a control along the foot of a subject's page.
func (a *App) navigate(control int) {
	desk := a.d.Desk
	switch control {
	case layout.NavContents:
		desk.Show(application.Front)
	case layout.NavBookmarks:
		a.view = view{kind: onBookmarks}
	case layout.NavAll:
		desk.Leave()
	default:
		second := control == layout.NavSecond
		switch desk.Subject() {
		case application.History, application.Solar, application.Eclipses, application.Sky:
			a.view = view{kind: onPad, pad: desk.Ask(second)}
		case application.Exoplanets:
			a.view = view{kind: onFind}
			if second {
				a.view = view{kind: onFilter, only: desk.Filter()}
			}
		case application.Nebulae, application.Galaxies, application.Nearby:
			a.view = view{kind: onFind}
		case application.Lives:
			desk.Compare()
		}
	}
}

// touch tells of the star or the place tapped on a map; of several stars it asks
// which (FR-102, FR-121).
func (a *App) touch(at image.Point) {
	g := a.painter().Geometry()
	if a.d.Desk.Subject() == application.Galaxies {
		a.d.Desk.Tap(g.Galaxies.Map.Tapped(at))
		return
	}
	touched := a.d.Desk.Touched(g.Nearby.Touched(at))
	switch len(touched) {
	case 0:
	case 1:
		a.d.Desk.Look(touched[0])
	default:
		a.view = view{kind: onTouched, stars: touched}
	}
}

// key answers a key of the board showing.
func (a *App) key(at int) {
	v := &a.view
	g := a.painter().Geometry()
	board := g.Lists.Keys
	if a.placing() {
		board = g.Place.Keys
	}
	if v.kind == onFind || a.placing() {
		k := board[at]
		types := k.Types
		if k.Does == keys.Space {
			types = " "
		}
		v.typed, v.page = application.Entered(v.typed, types, k.Does == keys.Delete), 0
		return
	}
	k, done := a.painter().PadOf(v.pad).Keys[at], false
	switch {
	case k.Does == keys.Typing:
		v.pad = v.pad.Typed(k.Types)
	case k.Does == keys.Delete:
		v.pad = v.pad.Deleted()
	case k.Does == layout.Enter && v.pad.Position:
		v.pad, done = a.d.Desk.EnterPosition(v.pad)
	case k.Does == layout.Enter:
		v.pad, done = a.d.Desk.EnterDate(v.pad)
	case k.Does == layout.Today:
		v.pad, done = a.d.Desk.EnterToday(v.pad)
	case k.Does >= layout.Swap:
		v.pad = v.pad.Turned(int(k.Does - layout.Swap))
	default:
		v.pad, done = a.d.Desk.EnterTime(v.pad, int(k.Does-layout.Unit))
	}
	if done {
		a.view = view{}
	}
}

// menu shows the corner menu and does what was chosen (FR-010): the figures'
// sources go back to it as About and the licence do.
func (a *App) menu(ctx context.Context) (gone bool) {
	for {
		c, _ := a.session().MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
		if c == layout.MenuFigures {
			if c, _ = a.session().Licence(ctx, a.d.Desk.Figures(), nil, nil); c == screens.Back {
				continue
			}
		} else if c == layout.MenuClose {
			a.d.Log.Printf("closed from the menu")
			return true
		}
		return c == screens.Gone
	}
}
