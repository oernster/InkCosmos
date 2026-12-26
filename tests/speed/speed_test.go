// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"
	"time"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	data, err := packed.Load()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(data.Sources(), application.Ports{Store: &testkit.Kept{}, Now: testkit.Now, Zone: time.LoadLocation, Log: log.Default()})
	pages := []struct {
		name string
		to   func()
		draw func(*paint.Painter) paint.Drawn
	}{
		{"front", func() {}, func(p *paint.Painter) paint.Drawn { return p.Front() }},
		{"history", func() { d.Show(application.History) }, func(p *paint.Painter) paint.Drawn {
			return p.History(d.History(), d.Charts(), d.Credit(), "")
		}},
		{"solar", func() { d.Show(application.Solar); d.View(0) }, func(p *paint.Painter) paint.Drawn { return p.Solar(d.Solar(), d.Credit(), "") }},
		{"years", func() { d.Show(application.Exoplanets) }, func(p *paint.Painter) paint.Drawn {
			return p.Exoplanets(d.Exoplanets(), d.Credit())
		}},
		{"sizes", func() { d.BySize(true) }, func(p *paint.Painter) paint.Drawn { return p.Exoplanets(d.Exoplanets(), d.Credit()) }},
		{"nearby", func() { d.Show(application.Nearby) }, func(p *paint.Painter) paint.Drawn { return p.Nearby(d.Nearby(), d.Credit(), "") }},
		{"nearby larger", func() { // one of the most crowded
			d.Reach(1)
			d.Zoom(true)
			if i, ok := d.Stars.Named("Gliese 54.1"); ok {
				d.Look(i)
			}
		}, func(p *paint.Painter) paint.Drawn { return p.Nearby(d.Nearby(), d.Credit(), "") }},
		{"nearby far", func() { d.Reach(len(d.Nearby().Reaches) - 1) }, func(p *paint.Painter) paint.Drawn { return p.Nearby(d.Nearby(), d.Credit(), "") }},
		{"kinds", func() { d.Show(application.Kinds) }, func(p *paint.Painter) paint.Drawn { return p.Kinds(d.Kinds(), d.Credit()) }},
		{"life", func() { d.Show(application.Lives) }, func(p *paint.Painter) paint.Drawn { return p.Lives(d.Lives(), d.Credit(), "") }},
		{"galaxies near", func() { d.Show(application.Galaxies) }, func(p *paint.Painter) paint.Drawn { return p.GalaxyMap(d.GalaxyMap(), d.Credit(), "") }},
		{"galaxies far", func() { d.Reach(1) }, func(p *paint.Painter) paint.Drawn { return p.GalaxyMap(d.GalaxyMap(), d.Credit(), "") }},
		{"black holes", func() { d.View(int(application.GreatHoles)) }, func(p *paint.Painter) paint.Drawn { return p.Holes(d.Holes(), d.Credit(), "") }},
		{"sky", func() { d.Show(application.Sky); d.Settle("paris", 0) }, func(p *paint.Painter) paint.Drawn { return p.Sky(d.Sky(), d.Credit(), "") }},
		{"rising", func() { d.View(1) }, func(p *paint.Painter) paint.Drawn { return p.Sky(d.Sky(), d.Credit(), "") }},
		{"place", func() {}, func(p *paint.Painter) paint.Drawn { return p.Place(d.Places("sa", len(p.Geometry().Place.Rows)), "") }},
		{"nebulae", func() { d.Show(application.Nebulae) }, func(p *paint.Painter) paint.Drawn { return p.Gallery(d.Gallery(), d.Credit()) }},
		{"nebula", func() { d.Look(0) }, func(p *paint.Painter) paint.Drawn {
			n, _ := d.Photograph()
			return p.Photograph(n, d.Credit(), "")
		}},
		{"filled", func() {}, func(p *paint.Painter) paint.Drawn {
			n, _ := d.Photograph()
			return p.Filled(n)
		}},
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					// A new painter holds no picture ready, as on a first visit.
					b.StopTimer()
					p := paint.New(g, fonts, screens.About{}, paint.Pictures{Read: packed.Picture, Log: log.Default()})
					b.StartTimer()
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// NFR-START-001: what is read before the first page.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		if _, err := packed.Load(); err != nil {
			b.Fatal(err)
		}
	}
}
