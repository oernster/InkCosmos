package app

import (
	"context"
	"fmt"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

// places are those the last frame drawn answers taps in.
type places struct {
	mu  sync.Mutex
	now []paint.Spot
}

func (p *places) set(spots []paint.Spot) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = spots
}

func (p *places) find(act paint.Act, at int) (image.Rectangle, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.now {
		if s.Act == act && s.At == at {
			return s.Box, true
		}
	}
	return image.Rectangle{}, false
}

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing.
type drawn struct {
	*paint.Painter
	places *places
	// boom makes the filter's page panic.
	boom bool
}

func (p drawn) frame(format string, args ...any) *image.RGBA {
	return commonkit.Frame(p.Geometry().Width, p.Geometry().Height, format, args...)
}

func (p drawn) said(d paint.Drawn, format string, args ...any) paint.Drawn {
	p.places.set(d.Spots)
	d.Frame = p.frame(format, args...)
	return d
}

func namesOf(rows []application.Row) string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return strings.Join(out, ", ")
}

func (p drawn) Message(title, detail string) paint.Drawn {
	return p.said(p.Painter.Message(title, detail), "message %s: %s", title, detail)
}

func (p drawn) Front() paint.Drawn { return p.said(p.Painter.Front(), "front") }

func (p drawn) History(h application.HistoryPage, c application.Charts, credit, says string) paint.Drawn {
	var both []string
	for _, m := range h.Both {
		both = append(both, m.When)
	}
	return p.said(p.Painter.History(h, c, credit, says), "history %s, %s, beside %s: %s", h.Heading.Big, h.Title, strings.Join(both, " and "), says)
}

func (p drawn) Solar(of application.SolarPage, credit, says string) paint.Drawn {
	var dates []string
	for _, m := range of.Maps {
		dates = append(dates, fmt.Sprintf("%s with %d", m.Date, len(m.Planets)))
	}
	moves := map[bool]string{true: "running", false: "still"}[of.Running]
	return p.said(p.Painter.Solar(of, credit, says), "solar %s, %s, by the %d, %s, %s: %s", of.Heading.Big, of.Title, of.Step, moves, strings.Join(dates, " and "), says)
}

func (p drawn) Exoplanets(of application.ExoplanetsPage, credit string) paint.Drawn {
	return p.said(p.Painter.Exoplanets(of, credit), "exoplanets %s, sizes %v, from %d: %s", of.Heading.Big, of.BySize, of.From, namesOf(of.Rows))
}

func (p drawn) Card(c application.Card, credit string) paint.Drawn {
	return p.said(p.Painter.Card(c, credit), "card %s", c.Name)
}

func (p drawn) Bookmarks(rows []application.Row, keeps bool, note string, page int) paint.Drawn {
	return p.said(p.Painter.Bookmarks(rows, keeps, note, page), "bookmarks %d, page %d, keeps %v: %s", len(rows), page, keeps, note)
}

func (p drawn) Gallery(of application.GalleryPage, credit string) paint.Drawn {
	on := slices.IndexFunc(of.Kinds, func(c application.Choice) bool { return c.On })
	return p.said(p.Painter.Gallery(of, credit), "%v %d of kind %d, from %d", of.Subject, len(of.Cells), on, of.From)
}

func (p drawn) Photograph(n application.PhotographPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Photograph(n, credit, says), "photograph %s, %s: %s", n.Name, n.Place, says)
}

func (p drawn) Filled(n application.PhotographPage) paint.Drawn {
	return p.said(p.Painter.Filled(n), "filled with %s", n.Name)
}

func (p drawn) Find(of application.Search, page int) paint.Drawn {
	return p.said(p.Painter.Find(of, page), "find %q, page %d: %s%s", of.Typed, page, namesOf(of.Rows), of.None)
}

func (p drawn) Filter(of application.Choices) paint.Drawn {
	if p.boom {
		panic("paint bug")
	}
	var on []int
	for _, g := range of.Groups {
		on = append(on, g.On)
	}
	return p.said(p.Painter.Filter(of), "filter %v", on)
}

func (p drawn) Pad(pad application.Pad) paint.Drawn {
	var digits []string
	for _, f := range pad.Fields {
		digits = append(digits, f.Digits)
	}
	return p.said(p.Painter.Pad(pad), "pad %s [%s] in %d: %s", pad.Title, strings.Join(digits, "/"), pad.At, pad.Note)
}

func (p drawn) Article(r reading.Reading, l screens.StoryLayout, page int) paint.Drawn {
	return p.said(p.Painter.Article(r, l, page), "article %s %d/%d", r.Topic.Title, page, l.Pages())
}

func (p drawn) Menu() *image.RGBA                       { return p.frame("menu") }
func (p drawn) About(screens.About) *image.RGBA         { return p.frame("about") }
func (p drawn) Licence(v story.View, _ int) *image.RGBA { return p.frame("licence %s", v.Title) }

// rig is the app over the made-up universe and the tablet it runs on. Its store
// may be changed only between a frame seen and the next tap.
type rig struct {
	t      *testing.T
	screen *commonkit.Screen
	places *places
	lib    *commonkit.Library
	web    *commonkit.Web
	asked  *heard
	store  *testkit.Kept
	boom   bool
	holds  commonkit.Holds
	log    *commonkit.Log
	done   chan struct{}
}

func newRig(t *testing.T) *rig {
	web := commonkit.NewWeb()
	return &rig{t: t, screen: commonkit.NewScreen(surface.Portrait), places: &places{}, lib: commonkit.NewLibrary(), web: web, asked: &heard{Web: web},
		store: &testkit.Kept{}, log: &commonkit.Log{}, done: make(chan struct{})}
}

// start runs the app until the test ends.
func (r *rig) start() {
	r.t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		r.t.Fatal(err)
	}
	painter := func(g layout.Geometry) Painter {
		return drawn{paint.New(g, fonts, screens.About{}, paint.Pictures{Read: testkit.Picture, Log: r.log}), r.places, r.boom}
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := New(Deps{
		Desk:  application.Open(testkit.Sources(), application.Ports{Store: r.store, Log: r.log, Now: testkit.Now, Zone: time.LoadLocation}),
		Stock: reading.Stock{Source: r.asked, Library: r.lib, Pictures: r.asked, Log: r.log},
		Has:   paint.Has(fonts), Log: r.log,
		Painters: Painters{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
		Screen:   r.screen, After: time.After, Awake: r.holds.Hold,
	})
	go func() {
		defer close(r.done)
		a.Run(ctx)
	}()
	r.t.Cleanup(func() { cancel(); commonkit.Stopped(r.t, r.done) })
}

// opened is the app running, showing a subject.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.sees("front")
	if s != application.Front {
		r.does(paint.Open, r.tile(s))
		r.sees(map[application.Subject]string{application.History: "history", application.Solar: "solar", application.Exoplanets: "exoplanets", application.Nearby: "nearby", application.Kinds: "kinds", application.Lives: "star of", application.Nebulae: "Nebulae", application.Galaxies: "strip", application.Future: "future", application.Eclipses: "eclipses", application.Sky: "place"}[s])
	}
	return r
}

func (r *rig) tile(s application.Subject) int {
	for i, o := range application.Subjects {
		if o == s {
			return i
		}
	}
	r.t.Fatalf("no tile opens %v", s)
	return 0
}

// planet is the place of the planet called name in the catalogue.
func (r *rig) planet(name string) int {
	r.t.Helper()
	i := slices.IndexFunc(testkit.Sources().Catalogue.Planets, func(p exoplanets.Planet) bool { return p.Name == name })
	if i < 0 {
		r.t.Fatalf("no planet is called %s", name)
	}
	return i
}

func (r *rig) sees(parts ...string) commonkit.Shown {
	r.t.Helper()
	return r.screen.Sees(r.t, parts...)
}

func (r *rig) box(act paint.Act, at int) image.Rectangle {
	r.t.Helper()
	box, ok := r.places.find(act, at)
	if !ok {
		r.t.Fatalf("nothing showing does %d at %d", act, at)
	}
	return box
}

// does taps the place that does act on the frame showing.
func (r *rig) does(act paint.Act, at int) {
	r.t.Helper()
	r.screen.TapIn(r.box(act, at))
}

// along taps so far across the place that does act.
func (r *rig) along(act paint.Act, part float64) {
	r.t.Helper()
	box := r.box(act, 0)
	r.screen.Tap(image.Pt(box.Min.X+int(part*float64(box.Dx())), box.Min.Y+box.Dy()/2))
}

// menu opens the corner menu and taps a button of it.
func (r *rig) menu(button int) {
	r.t.Helper()
	r.does(paint.Menu, 0)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[button])
}

// key taps the key of a board that types or does something.
func (r *rig) key(board []keys.Key, types string, does keys.Doing) {
	r.t.Helper()
	for i, k := range board {
		if k.Types == types && k.Does == does {
			r.does(paint.Key, i)
			return
		}
	}
	r.t.Fatalf("no key types %q", types)
}

// types taps a key for each letter or digit, seeing it drawn before the next.
func (r *rig) types(board []keys.Key, word string) {
	r.t.Helper()
	for _, l := range word {
		r.key(board, string(l), keys.Typing)
		r.sees()
	}
}

const day = "25 Dec 2026"
