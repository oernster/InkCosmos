// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"image"
	"slices"
	"time"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// nowhere keeps no state.
type nowhere struct{}

func (nowhere) Read() (application.State, error) { return application.State{}, nil }
func (nowhere) Write(application.State) error    { return nil }

// landing is the day the pictures of the Solar System show.
var landing = planets.Date{Year: 1969, Month: 7, Day: 20}

// What else the pictures show.
const (
	firstLight  = 380000 // years after the Big Bang
	foundIn     = 2017
	sought      = "trap"
	firstStars  = "180"      // million years after the Big Bang
	comet       = "09021986" // Halley's last time nearest the Sun
	sevenWorlds = "TRAPPIST-1 e"
	horse       = "Horsehead Nebula"
	pattern     = "but"
)

// typed is p with digits typed in it.
func typed(p application.Pad, digits string) application.Pad {
	for _, r := range digits {
		p = p.Typed(string(r))
	}
	return p
}

// Draw draws the screens over from with the photographs.
func Draw(from application.Sources, about screens.About, pictures paint.Pictures) ([]Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := paint.New(g, fonts, about, pictures)
		d := application.Open(from, application.Ports{Store: nowhere{}, Log: pictures.Log, Zone: time.LoadLocation, Now: func() time.Time {
			return time.Date(landing.Year, time.Month(landing.Month), landing.Day, 0, 0, 0, 0, time.UTC)
		}})
		add := func(name string, img *image.RGBA) {
			out = append(out, Shot{"inkcosmos-" + name + "-" + string(g.Layout) + ".png", img})
		}
		add("front", p.Front().Frame)

		d.Show(application.History)
		history := func(name string) { add(name, p.History(d.History(), d.Charts(), d.Credit(), "").Frame) }
		history("history")
		d.Along(d.Model.Along(firstLight), 0)
		d.Keep()
		history("history-light")
		pad := d.Ask(true)
		add("time", p.Pad(typed(pad, firstStars)).Frame)
		const millions = 2
		if _, ok := d.EnterTime(typed(pad, firstStars), millions); ok {
			history("history-two")
		}

		d.Show(application.Solar)
		solar := func(name string) { add(name, p.Solar(d.Solar(), d.Credit(), "").Frame) }
		solar("solar")
		d.Keep()
		for i, v := range planets.AllViews {
			if i > 0 {
				d.View(i)
				solar("solar-" + map[planets.View]string{planets.Outer: "outer", planets.Pair: "pluto", planets.Orrery: "orrery"}[v])
			}
		}
		d.View(0)
		d.Choose(planets.Mars)
		ask := d.Ask(true)
		add("date", p.Pad(typed(ask, comet)).Frame)
		if _, ok := d.EnterDate(typed(ask, comet)); ok {
			solar("solar-two")
		}

		d.Show(application.Exoplanets)
		planet := func(name string) { add(name, p.Exoplanets(d.Exoplanets(), d.Credit()).Frame) }
		d.Year(foundIn)
		planet("exoplanets")
		d.BySize(true)
		planet("exoplanets-size")
		if i, ok := d.Catalogue.Named(sevenWorlds); ok {
			d.Look(i)
			d.Keep()
			c, _ := d.Looking()
			add("planet", p.Card(c, d.Credit()).Frame)
			d.Leave()
		}
		add("find", p.Find(d.Find(sought), 0).Frame)
		const width, small = 1, 1
		only := application.Answer(d.Filter(), width, small)
		add("filter", p.Filter(d.Choices(only)).Frame)
		d.Only(only)
		d.BySize(false)
		planet("exoplanets-small")

		for _, s := range slices.Concat(nearby(d, p), kinds(d, p), lives(d, p), future(d, p), eclipses(d, p), galaxies(d, p), overhead(d, p)) {
			add(s.Name, s.Image)
		}

		d.Show(application.Nebulae)
		add("nebulae", p.Gallery(d.Gallery(), d.Credit()).Frame)
		if i, ok := d.Nebulae.Named(horse); ok {
			d.Look(i)
			d.Keep()
			n, _ := d.Photograph()
			add("nebula", p.Photograph(n, d.Credit(), "").Frame)
			add("nebula-filled", p.Filled(n).Frame)
		}
		add("find-nebula", p.Find(d.Find(pattern), 0).Frame)
		marks, keeps := d.Bookmarks()
		add("bookmarks", p.Bookmarks(marks, keeps, application.NoteKept, 0).Frame)
	}
	return out, nil
}
